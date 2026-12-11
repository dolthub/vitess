/*
Copyright 2026 Dolthub, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package mysql

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dolthub/vitess/go/vt/tlstest"
	"github.com/dolthub/vitess/go/vt/vttls"
)

const secureTransportRequiredMsg = "Connections using insecure transport are prohibited while --require_secure_transport=ON."

// newSecureTransportTestListener creates a listener on |netListener| with a TLS config and
// RequireSecureTransport set to |requireSecureTransport|, and starts accepting connections.
func newSecureTransportTestListener(t *testing.T, netListener net.Listener, requireSecureTransport bool) *Listener {
	t.Helper()
	authServer := NewAuthServerStatic("", "", 0)
	authServer.entries["user1"] = []*AuthServerStaticEntry{{Password: "password1"}}
	l, err := NewListenerWithConfig(ListenerConfig{
		Listener:           netListener,
		AuthServer:         authServer,
		Handler:            &testHandler{},
		ConnReadBufferSize: DefaultConnBufferSize,
	})
	require.NoError(t, err)
	t.Cleanup(l.Close)

	root := t.TempDir()
	tlstest.CreateCA(root)
	tlstest.CreateSignedCert(root, tlstest.CA, "01", "server", "localhost")
	serverConfig, err := vttls.ServerConfig(
		filepath.Join(root, "server-cert.pem"),
		filepath.Join(root, "server-key.pem"),
		"", "", "", tls.VersionTLS12)
	require.NoError(t, err)
	l.TLSConfig = serverConfig
	l.RequireSecureTransport = requireSecureTransport
	go l.Accept()
	return l
}

func tcpParams(l *Listener) *ConnParams {
	addr := l.Addr().(*net.TCPAddr)
	return &ConnParams{
		Host:  addr.IP.String(),
		Port:  addr.Port,
		Uname: "user1",
		Pass:  "password1",
	}
}

func requireSSLStatus(t *testing.T, conn *Conn, expected string) {
	t.Helper()
	res, err := conn.ExecuteFetch("ssl echo", 10, true)
	require.NoError(t, err)
	require.Equal(t, expected, res.Rows[0][0].ToString())
}

func requireSecureTransportError(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	sqlErr, ok := err.(*SQLError)
	require.True(t, ok, "expected *SQLError, got %T: %v", err, err)
	require.Equal(t, ERSecureTransportRequired, sqlErr.Number())
	require.Equal(t, SSUnknownSQLState, sqlErr.SQLState())
	require.Equal(t, secureTransportRequiredMsg, sqlErr.Message)
}

// shortTempDir returns a short temporary directory, since Unix socket paths have a small length limit.
func shortTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "rst")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

func TestRequireSecureTransport(t *testing.T) {
	ctx := context.Background()

	t.Run("insecure TCP client is rejected", func(t *testing.T) {
		netListener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		l := newSecureTransportTestListener(t, netListener, true)

		params := tcpParams(l)
		params.SslMode = vttls.Disabled
		conn, err := Connect(ctx, params)
		if conn != nil {
			conn.Close()
		}
		requireSecureTransportError(t, err)
	})

	t.Run("insecure client that ignores the error cannot authenticate", func(t *testing.T) {
		netListener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		l := newSecureTransportTestListener(t, netListener, true)

		netConn, err := net.Dial("tcp", l.Addr().String())
		require.NoError(t, err)
		defer netConn.Close()
		require.NoError(t, netConn.SetDeadline(time.Now().Add(10*time.Second)))
		c := newConn(netConn)
		params := &ConnParams{Uname: "user1", Pass: "password1"}

		data, err := c.readPacket(ctx)
		require.NoError(t, err)
		capabilities, salt, err := c.parseInitialHandshakePacket(data)
		require.NoError(t, err)
		require.NotZero(t, capabilities&CapabilityClientSSL, "server should advertise TLS")
		c.fillFlavor(params)
		c.salt = salt
		c.Capabilities = capabilities & CapabilityClientDeprecateEOF
		charset, err := parseCharacterSet(params.Charset)
		require.NoError(t, err)
		scrambled := ScrambleMysqlNativePassword(salt, []byte(params.Pass))
		require.NoError(t, c.writeHandshakeResponse41(capabilities, scrambled, charset, params))

		resp, err := c.readPacket(ctx)
		require.NoError(t, err)
		require.Equal(t, byte(ErrPacket), resp[0])
		requireSecureTransportError(t, ParseErrorPacket(resp))

		// Ignore the error and keep reading: the server must have closed the connection
		// instead of continuing with authentication.
		_, err = c.readPacket(ctx)
		require.True(t, errors.Is(err, io.EOF), "expected the server to close the connection, got: %v", err)
	})

	t.Run("TLS client is accepted", func(t *testing.T) {
		netListener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		l := newSecureTransportTestListener(t, netListener, true)

		params := tcpParams(l)
		params.SslMode = vttls.Required
		conn, err := Connect(ctx, params)
		require.NoError(t, err)
		defer conn.Close()
		requireSSLStatus(t, conn, "ON")
	})

	t.Run("flag off allows insecure client", func(t *testing.T) {
		netListener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		l := newSecureTransportTestListener(t, netListener, false)

		params := tcpParams(l)
		params.SslMode = vttls.Disabled
		conn, err := Connect(ctx, params)
		require.NoError(t, err)
		defer conn.Close()
		requireSSLStatus(t, conn, "OFF")
	})

	t.Run("Unix socket is exempt", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("unix socket listener tests are not reliable on Windows")
		}
		socket := filepath.Join(shortTempDir(t), "s.sock")
		netListener, err := net.Listen("unix", socket)
		require.NoError(t, err)
		newSecureTransportTestListener(t, netListener, true)

		conn, err := Connect(ctx, &ConnParams{UnixSocket: socket, Uname: "user1", Pass: "password1"})
		require.NoError(t, err)
		defer conn.Close()
		requireSSLStatus(t, conn, "OFF")
	})

	t.Run("Unix socket is exempt behind a combined listener", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("unix socket listener tests are not reliable on Windows")
		}
		// Wrap the Unix listener so that it is not a *net.UnixListener, as with go-mysql-server's
		// listener that accepts both TCP and Unix socket connections.
		socket := filepath.Join(shortTempDir(t), "s.sock")
		unixListener, err := net.Listen("unix", socket)
		require.NoError(t, err)
		newSecureTransportTestListener(t, wrappedListener{unixListener}, true)

		conn, err := Connect(ctx, &ConnParams{UnixSocket: socket, Uname: "user1", Pass: "password1"})
		require.NoError(t, err)
		defer conn.Close()
		requireSSLStatus(t, conn, "OFF")
	})
}

// wrappedListener hides the concrete type of the net.Listener it wraps.
type wrappedListener struct {
	net.Listener
}

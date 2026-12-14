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
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/dolthub/vitess/go/sqltypes"
	querypb "github.com/dolthub/vitess/go/vt/proto/query"
)

// panicHandler panics in the query "panic after rows" once it has sent rows,
// and in ConnectionAuthenticated when panicOnAuth is set. It reports each
// closed connection on |closed|.
type panicHandler struct {
	*testHandler
	panicOnAuth bool
	closed      chan uint32
}

func (h *panicHandler) ConnectionAuthenticated(c *Conn) error {
	if h.panicOnAuth {
		panic("test panic in authentication")
	}
	return nil
}

func (h *panicHandler) ComQuery(ctx context.Context, c *Conn, query string, callback ResultSpoolFn) error {
	if query == "panic after rows" {
		if err := callback(selectRowsResult, false); err != nil {
			return err
		}
		panic("test panic after rows")
	}
	return h.testHandler.ComQuery(ctx, c, query, callback)
}

func (h *panicHandler) ComMultiQuery(ctx context.Context, c *Conn, query string, callback ResultSpoolFn) (string, error) {
	return "", h.ComQuery(ctx, c, query, callback)
}

func (h *panicHandler) ConnectionClosed(c *Conn) {
	h.closed <- c.ConnectionID
}

var panicErrorMessage = regexp.MustCompile(`^Internal error: unexpected server error, see the server log \(ref [0-9a-f]{16}\)$`)

// TestPanicSendsErrorAndClosesConnection checks that a panic that escapes the
// handler sends the client a generic error with a reference id, never the panic
// message, and then closes the connection after the handler's cleanup ran.
func TestPanicSendsErrorAndClosesConnection(t *testing.T) {
	for _, query := range []string{"panic", "panic after rows"} {
		t.Run(query, func(t *testing.T) {
			h := &panicHandler{testHandler: &testHandler{}, closed: make(chan uint32, 1)}
			_, params := newTestServer(t, h)
			ctx := context.Background()
			conn, err := Connect(ctx, params)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()

			_, err = conn.ExecuteFetch(query, 1000, true)
			sqlErr := mustMatchSQLError(t, err, ERInternalError)
			if !panicErrorMessage.MatchString(sqlErr.Message) {
				t.Fatalf("unexpected error message %q", sqlErr.Message)
			}
			if sqlErr.SQLState() != SSUnknownSQLState {
				t.Fatalf("unexpected SQLSTATE %q", sqlErr.SQLState())
			}

			select {
			case <-h.closed:
			case <-time.After(5 * time.Second):
				t.Fatal("ConnectionClosed was not called")
			}
			if _, err := conn.ExecuteFetch("select rows", 1000, true); err == nil {
				t.Fatal("expected the connection to be closed")
			}
		})
	}

	t.Run("during authentication", func(t *testing.T) {
		h := &panicHandler{testHandler: &testHandler{}, panicOnAuth: true, closed: make(chan uint32, 1)}
		_, params := newTestServer(t, h)
		_, err := Connect(context.Background(), params)
		sqlErr := mustMatchSQLError(t, err, ERInternalError)
		if !panicErrorMessage.MatchString(sqlErr.Message) {
			t.Fatalf("unexpected error message %q", sqlErr.Message)
		}
		select {
		case <-h.closed:
		case <-time.After(5 * time.Second):
			t.Fatal("ConnectionClosed was not called")
		}
	})
}

// panicCursorHandler sends one batch of rows from ComStmtExecute and then
// panics.
type panicCursorHandler struct {
	*testHandler
}

func (h *panicCursorHandler) ComStmtExecute(ctx context.Context, c *Conn, prepare *PrepareData, callback func(*sqltypes.Result) error) error {
	if err := callback(&sqltypes.Result{
		Fields: []*querypb.Field{{Name: "id", Type: querypb.Type_INT32}},
		Rows:   [][]sqltypes.Value{{sqltypes.MakeTrusted(querypb.Type_INT32, []byte("1"))}},
	}); err != nil {
		return err
	}
	panic("test panic in cursor")
}

// TestServerSideCursorPanic checks that a panic on a cursor's goroutine is
// raised again on the connection's goroutine when the cursor's result is
// collected, carrying the stack of the original panic.
func TestServerSideCursorPanic(t *testing.T) {
	listener, sConn, cConn := createSocketPair(t)
	defer listener.Close()
	defer sConn.Close()
	defer cConn.Close()

	handler := &panicCursorHandler{testHandler: &testHandler{}}
	const stmtID = 3
	sConn.PrepareData = map[uint32]*PrepareData{
		stmtID: {StatementID: stmtID, PrepareStmt: "select id from t"},
	}

	ctx := context.Background()
	// serve runs one command and returns what it panicked with, if anything.
	serve := func(packet []byte) (panicked any) {
		t.Helper()
		cConn.sequence = 0
		if err := cConn.writePacket(packet); err != nil {
			t.Fatalf("client write failed: %v", err)
		}
		if err := cConn.flush(ctx); err != nil {
			t.Fatalf("client flush failed: %v", err)
		}
		defer func() {
			panicked = recover()
			sConn.flush(ctx)
		}()
		if err := sConn.handleNextCommand(ctx, handler); err != nil {
			t.Fatalf("handleNextCommand failed: %v", err)
		}
		return nil
	}

	if p := serve([]byte{ComStmtExecute, stmtID, 0, 0, 0, ReadOnly, 1, 0, 0, 0}); p != nil {
		t.Fatalf("execute panicked: %v", p)
	}
	if sConn.cs == nil {
		t.Fatal("expected an open cursor")
	}

	p := serve([]byte{ComStmtFetch, stmtID, 0, 0, 0, 10, 0, 0, 0})
	cp, ok := p.(*cursorPanic)
	if !ok {
		t.Fatalf("expected the fetch to panic with a *cursorPanic, got %T: %v", p, p)
	}
	if cp.value != "test panic in cursor" {
		t.Fatalf("unexpected panic value %v", cp.value)
	}
	if !strings.Contains(string(cp.PanicStack()), "panicCursorHandler") {
		t.Fatalf("the stack does not show where the cursor panicked:\n%s", cp.PanicStack())
	}
	if sConn.cs != nil {
		t.Fatal("expected the cursor to be closed")
	}
}

// Copyright 2026 Dolthub, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package sqlparser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTransformableSQLNodeRoundTrip(t *testing.T) {
	queries := []string{
		"SELECT a + b, -a, NOT b, (a BETWEEN 1 AND 10), a IS NULL, CASE a WHEN 1 THEN b ELSE 0 END FROM t1 JOIN t2 ON t1.id = t2.id WHERE EXISTS (SELECT 1 FROM t3 WHERE t3.x = t1.x) GROUP BY a HAVING COUNT(*) > 1 ORDER BY a LIMIT 1, 5",
		"WITH cte AS (SELECT x FROM t) SELECT x FROM cte UNION SELECT y FROM t2 ORDER BY x LIMIT 2",
		"SELECT SUBSTR(a FROM 1 FOR 3), TRIM(LEADING 'x' FROM a), CAST(a AS CHAR), CONVERT(a USING utf8mb4), EXTRACT(DAY FROM d), TIMESTAMPADD(DAY, 1, d), CHAR(65), GROUP_CONCAT(a ORDER BY b), a COLLATE utf8mb4_bin, a LIKE b ESCAPE '\\\\' FROM t",
		"SELECT SUM(a) OVER (PARTITION BY b ORDER BY c ROWS BETWEEN 1 PRECEDING AND CURRENT ROW) FROM t WINDOW w AS (PARTITION BY b)",
		"SELECT MATCH(a, b) AGAINST ('foo' IN BOOLEAN MODE) FROM t",
		"INSERT INTO t (a, b) VALUES (1, 2) ON DUPLICATE KEY UPDATE a = b + 1",
		"UPDATE t SET a = b + 1 WHERE c = 2 ORDER BY a LIMIT 3",
		"DELETE FROM t WHERE c = 2 ORDER BY a LIMIT 3",
		"SET a = b + 1, @u = c",
		"CALL p(a, b + 1)",
	}

	var checkNode func(t *testing.T, n SQLNode)
	checkNode = func(t *testing.T, n SQLNode) {
		if n == nil {
			return
		}

		tn, ok := n.(TransformableSQLNode)
		if !ok {
			return
		}

		children := tn.Children()
		origStr := String(n)
		rebuilt, err := tn.WithChildren(children...)
		require.NoError(t, err, "WithChildren failed for %T", n)
		require.Equal(t, origStr, String(rebuilt), "round-trip mismatch for %T", n)

		for _, child := range children {
			checkNode(t, child)
		}
	}

	for _, q := range queries {
		stmt, err := Parse(q)
		require.NoError(t, err, q)
		checkNode(t, stmt)
	}
}

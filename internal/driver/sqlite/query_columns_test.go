package sqlite

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExecuteQueryDuplicateColumns(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	dao := NewDao(&Client{DB: db})
	rows, cols, err := dao.ExecuteQuery(t.Context(), `
		SELECT 'alice' AS label, 'active' AS label, 'reserved' AS "label (2)"
		UNION ALL SELECT 'bob', NULL, 'other'`)
	require.NoError(t, err)
	require.Len(t, cols, 3)
	require.Len(t, rows, 2)
	require.Equal(t, "label", cols[0].Name)
	require.Equal(t, "label (2)", cols[2].Name)
	require.Equal(t, "alice", rows[0][cols[0].Name])
	require.Equal(t, "active", rows[0][cols[1].Name])
	require.Equal(t, "reserved", rows[0][cols[2].Name])
	require.Equal(t, "bob", rows[1][cols[0].Name])
	require.Contains(t, rows[1], cols[1].Name)
	require.Nil(t, rows[1][cols[1].Name])
}

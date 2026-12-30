package postgres

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/kopecmaciej/vi-sql/internal/database"
	"github.com/stretchr/testify/require"
)

type textRows struct {
	pgx.Rows
	data [][][]byte
}

func (r *textRows) Next() bool { return len(r.data) > 0 }
func (r *textRows) Err() error { return nil }
func (r *textRows) RawValues() [][]byte {
	row := r.data[0]
	r.data = r.data[1:]
	return row
}

func TestScanTextRowsDuplicateColumns(t *testing.T) {
	cols := []database.ColumnInfo{{Name: "label"}, {Name: "label"}}
	input := &textRows{data: [][][]byte{
		{[]byte("alice"), []byte("active")},
		{[]byte("bob"), nil},
	}}
	rows, err := scanTextRowsByName(input, database.QueryColumnNames(cols))
	require.NoError(t, err)
	require.Equal(t, []database.Row{
		{"label": "alice", "label (2)": "active"},
		{"label": "bob", "label (2)": nil},
	}, rows)
}

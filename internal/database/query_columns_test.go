package database

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQueryColumnNames(t *testing.T) {
	cols := []ColumnInfo{
		{Name: "label", Ordinal: 1},
		{Name: "label", Ordinal: 2, DataType: "boolean"},
		{Name: "label (2)", Ordinal: 3},
		{Name: "label", Ordinal: 4},
		{Name: "Label", Ordinal: 5},
	}
	names := QueryColumnNames(cols)
	require.Equal(t, []string{"label", "label (3)", "label (2)", "label (4)", "Label"}, names)
	for i, col := range cols {
		require.Equal(t, i+1, col.Ordinal)
		require.Equal(t, names[i], col.Name)
	}
	require.Equal(t, "boolean", cols[1].DataType)
}

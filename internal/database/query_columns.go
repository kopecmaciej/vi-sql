package database

import "strconv"

// QueryColumnNames assigns distinct names to repeated labels in projection
// order and returns the keys to use when scanning each row. Reserve every
// original label first so a generated suffix never hides an explicit alias.
func QueryColumnNames(cols []ColumnInfo) []string {
	counts := make(map[string]int, len(cols))
	for _, col := range cols {
		counts[col.Name] = 0
	}
	names := make([]string, len(cols))
	for i, col := range cols {
		name := col.Name
		counts[name]++
		if counts[name] > 1 {
			for {
				candidate := name + " (" + strconv.Itoa(counts[name]) + ")"
				if _, reserved := counts[candidate]; !reserved {
					cols[i].Name = candidate
					break
				}
				counts[name]++
			}
		}
		names[i] = cols[i].Name
	}
	return names
}

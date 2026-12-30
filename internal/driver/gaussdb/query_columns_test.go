package gaussdb

import "testing"

func TestTextProjectionDuplicateColumns(t *testing.T) {
	query := "SELECT name AS label, status AS label FROM users"
	want := "SELECT t.c0::text, t.c1::text FROM (" + query + ") AS t(c0, c1)"
	if got := textProjection(query, 2); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

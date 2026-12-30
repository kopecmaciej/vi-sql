package oracle

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithProgramName(t *testing.T) {
	tests := []struct {
		name        string
		dsn         string
		wantProgram string
	}{
		{"no options", "oracle://user:pass@host:1521/service", "vi-sql"},
		{"other options kept", "oracle://user:pass@host:1521/service?TIMEOUT=10", "vi-sql"},
		{"explicit program kept", "oracle://user:pass@host:1521/service?PROGRAM=custom", "custom"},
		{"lowercase key kept", "oracle://user:pass@host:1521/service?program=custom", "custom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := withProgramName(tt.dsn)
			require.NoError(t, err)
			parsed, err := url.Parse(got)
			require.NoError(t, err)
			original, err := url.Parse(tt.dsn)
			require.NoError(t, err)
			assert.Equal(t, original.User.String(), parsed.User.String())
			assert.Equal(t, original.Host, parsed.Host)
			assert.Equal(t, original.Path, parsed.Path)
			program := ""
			for key, values := range parsed.Query() {
				if key == "PROGRAM" || key == "program" {
					program = values[0]
				}
			}
			assert.Equal(t, tt.wantProgram, program)
			if original.Query().Has("TIMEOUT") {
				assert.Equal(t, "10", parsed.Query().Get("TIMEOUT"))
			}
		})
	}
}

func TestWithProgramNameKeepsSpecialCharactersInPassword(t *testing.T) {
	dsn := "oracle://user:p%40ss%2Fw%3Ard@host:1521/service"
	got, err := withProgramName(dsn)
	require.NoError(t, err)
	parsed, err := url.Parse(got)
	require.NoError(t, err)
	password, _ := parsed.User.Password()
	assert.Equal(t, "p@ss/w:rd", password)
}

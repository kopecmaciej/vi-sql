//go:build integration

package oracle

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kopecmaciej/vi-sql/internal/config"
)

func TestSessionIsLabeled(t *testing.T) {
	ctx := context.Background()
	want := getSessionLabels()

	var program, module, clientInfo, clientIdentifier string
	err := testDao.client.DB.QueryRowContext(ctx, `
		SELECT program, NVL(module, ' '), NVL(client_info, ' '), NVL(client_identifier, ' ')
		FROM v$session
		WHERE sid = SYS_CONTEXT('USERENV', 'SID')`).Scan(&program, &module, &clientInfo, &clientIdentifier)
	require.NoError(t, err)

	assert.Equal(t, programName, program)
	assert.Equal(t, want.module, module)
	assert.Equal(t, want.clientInfo, clientInfo)
	assert.Equal(t, want.clientIdentifier, clientIdentifier)
}

func TestSessionIsLabeledWithOnlyCreateSession(t *testing.T) {
	ctx := context.Background()
	want := getSessionLabels()

	client := NewClient(&config.SQLConfig{
		Driver:  "oracle",
		DSN:     "oracle://minimal:minimal@" + oracleHostPort + "/XEPDB1",
		Timeout: 60,
	})
	require.NoError(t, client.Connect(ctx))
	t.Cleanup(client.Close)

	var module, clientInfo, clientIdentifier string
	err := client.DB.QueryRowContext(ctx, `
		SELECT NVL(SYS_CONTEXT('USERENV', 'MODULE'), ' '),
		       NVL(SYS_CONTEXT('USERENV', 'CLIENT_INFO'), ' '),
		       NVL(SYS_CONTEXT('USERENV', 'CLIENT_IDENTIFIER'), ' ')
		FROM dual`).Scan(&module, &clientInfo, &clientIdentifier)
	require.NoError(t, err)

	assert.Equal(t, want.module, module)
	assert.Equal(t, want.clientInfo, clientInfo)
	assert.Equal(t, want.clientIdentifier, clientIdentifier)
}

func TestConnectWorksWhenLabelingIsNotGranted(t *testing.T) {
	ctx := context.Background()

	sys := NewClient(&config.SQLConfig{
		Driver:  "oracle",
		DSN:     "oracle://sys:" + oraclePass + "@" + oracleHostPort + "/XEPDB1?DBA%20PRIVILEGE=SYSDBA",
		Timeout: 60,
	})
	require.NoError(t, sys.Connect(ctx))
	t.Cleanup(sys.Close)
	_, err := sys.DB.ExecContext(ctx, `REVOKE EXECUTE ON sys.dbms_application_info FROM PUBLIC`)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := sys.DB.ExecContext(context.WithoutCancel(ctx), `GRANT EXECUTE ON sys.dbms_application_info TO PUBLIC`)
		assert.NoError(t, err)
	})

	client := NewClient(&config.SQLConfig{
		Driver:  "oracle",
		DSN:     "oracle://minimal:minimal@" + oracleHostPort + "/XEPDB1",
		Timeout: 60,
	})
	require.NoError(t, client.Connect(ctx))
	t.Cleanup(client.Close)

	var user string
	require.NoError(t, client.DB.QueryRowContext(ctx, `SELECT USER FROM dual`).Scan(&user))
	assert.Equal(t, "MINIMAL", user)
}

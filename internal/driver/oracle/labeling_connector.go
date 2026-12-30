package oracle

import (
	"context"
	"database/sql/driver"
	_ "embed"
	"errors"
	"fmt"

	"github.com/rs/zerolog/log"
	go_ora "github.com/sijms/go-ora/v2"
	"github.com/sijms/go-ora/v2/network"
)

//go:embed label_session.sql
var labelSessionSQL string

// labelingConnector tags every pooled session, since database/sql opens new
// ones whenever the pool replaces an expired or idle connection.
type labelingConnector struct {
	driver.Connector
	labels sessionLabels
}

func newLabelingConnector(dsn string) (*labelingConnector, error) {
	dsn, err := withProgramName(dsn)
	if err != nil {
		return nil, err
	}
	return &labelingConnector{
		Connector: go_ora.NewConnector(dsn),
		labels:    getSessionLabels(),
	}, nil
}

func (c *labelingConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	execer, ok := conn.(driver.ExecerContext)
	if !ok {
		_ = conn.Close()
		return nil, fmt.Errorf("oracle driver connection %T cannot execute statements", conn)
	}
	_, err = execer.ExecContext(ctx, labelSessionSQL, []driver.NamedValue{
		{Name: "module", Ordinal: 1, Value: c.labels.module},
		{Name: "client_info", Ordinal: 2, Value: c.labels.clientInfo},
		{Name: "client_identifier", Ordinal: 3, Value: c.labels.clientIdentifier},
	})
	if err != nil {
		// An Oracle error, such as a revoked PUBLIC grant, leaves the session usable.
		var oracleErr *network.OracleError
		if !errors.As(err, &oracleErr) {
			_ = conn.Close()
			return nil, fmt.Errorf("failed to label Oracle session: %w", err)
		}
		log.Warn().Err(err).Msg("Could not label Oracle session, continuing without labels")
	}
	return conn, nil
}

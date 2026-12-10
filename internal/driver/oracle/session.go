package oracle

import (
	"fmt"
	"net/url"
	"os/user"
	"strings"

	"github.com/kopecmaciej/vi-sql/internal/build"
)

const programName = "vi-sql"

type sessionLabels struct {
	module           string
	clientInfo       string
	clientIdentifier string
}

func getSessionLabels() sessionLabels {
	labels := sessionLabels{
		module:     programName,
		clientInfo: programName + " " + build.Version,
	}
	if current, err := user.Current(); err == nil {
		labels.clientIdentifier = current.Username
	}
	return labels
}

// withProgramName sets go-ora's PROGRAM option, which otherwise defaults to
// the binary name and shows up as something odd under "go run" or a rename.
func withProgramName(dsn string) (string, error) {
	parsed, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("invalid Oracle DSN: %w", err)
	}
	query := parsed.Query()
	for key := range query {
		if strings.EqualFold(key, "PROGRAM") {
			return dsn, nil
		}
	}
	query.Set("PROGRAM", programName)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

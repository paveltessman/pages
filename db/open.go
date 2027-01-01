package db

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"
	"net/url"
	"path/filepath"

	"github.com/paveltessman/oneliners/internal/i18n"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Open(ctx context.Context, path string) (*sql.DB, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: absolutePath}
	params := url.Values{
		"_pragma": {"busy_timeout(5000)", "foreign_keys(ON)", "journal_mode(WAL)"},
	}
	dsn.RawQuery = params.Encode()
	conn, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)
	migrationDir, err := fs.Sub(migrations, "migrations")
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, migrationDir, goose.WithDisableGlobalRegistry(true))
	if err == nil {
		_, err = provider.Up(ctx)
	}
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	// New translations start hidden. Never overwrite the administrator's choice.
	for code := range i18n.Catalog {
		if _, err = conn.ExecContext(ctx, "INSERT INTO languages(code) VALUES (?) ON CONFLICT(code) DO NOTHING", code); err != nil {
			_ = conn.Close()
			return nil, err
		}
	}
	return conn, nil
}

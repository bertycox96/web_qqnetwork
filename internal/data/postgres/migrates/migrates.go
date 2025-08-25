package migrates

import (
	"embed"

	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"
	migrate "github.com/rubenv/sql-migrate"
)

//go:embed scripts/*.sql
var Migrations embed.FS

var migrations = &migrate.EmbedFileSystemMigrationSource{
	FileSystem: Migrations,
	Root:       "scripts",
}

func Up(db *sqlx.DB) error {
	if _, err := migrate.Exec(db.DB, "postgres", migrations, migrate.Up); err != nil {
		return errors.Wrap(err, "failed to exec migrates")
	}
	return nil
}

func Down(db *sqlx.DB) error {
	if _, err := migrate.Exec(db.DB, "postgres", migrations, migrate.Down); err != nil {
		return errors.Wrap(err, "failed to exec migrates")
	}
	return nil
}

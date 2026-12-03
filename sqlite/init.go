package sqlite

import (
	"database/sql"
	"embed"
)

//go:embed migrations
var migrations embed.FS

func MigrateSQLiteDatabase(db *sql.DB) error {
	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}

	for _, entry := range entries {
		content, err := migrations.ReadFile(
			"migrations/" + entry.Name(),
		)
		if err != nil {
			return err
		}

		_, err = db.Exec(string(content))
		if err != nil {
			return err
		}
	}

	return nil
}

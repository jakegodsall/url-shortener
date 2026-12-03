package persistence

import (
	"database/sql"
	"embed"

	"github.com/boltdb/bolt"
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

func MigrateBoltDatabase(db *bolt.DB) error {
	err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte("urls"))
		if err != nil {
			return err
		}

		return nil
	})

	return err
}

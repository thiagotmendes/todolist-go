package db

import "database/sql"

func Migrate(conn *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			done INTEGER NOT NULL DEFAULT 0
		);`

	_, err := conn.Exec(query)

	return err
}

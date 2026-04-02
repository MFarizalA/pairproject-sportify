package migration

import (
	"database/sql"
	"strings"
)

func ExecuteSQLCommands(db *sql.DB, commands string) error {
	queries := strings.Split(commands, ";")

	for _, q := range queries {
		query := strings.TrimSpace(q)
		if query == "" {
			continue
		}

		_, err := db.Exec(query)
		if err != nil {
			return err
		}
	}

	return nil
}

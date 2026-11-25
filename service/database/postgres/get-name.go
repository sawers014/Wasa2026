package postgres

import (
	"database/sql"
	"errors"

	"github.com/sawers014/Wasa2026/service/database"
)

// GetName is an example that shows you how to query data.
func (db *postgresDB) GetName() (string, error) {
	var name string
	err := db.c.QueryRow("SELECT name FROM example_table WHERE id=1").Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", database.ErrNameNotFound
	}
	if err != nil {
		return "", err
	}
	return name, nil
}

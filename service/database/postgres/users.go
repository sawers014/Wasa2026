package postgres

import (
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sawers014/Wasa2026/service/database"
)

// CreateOrGetUser logs in an existing user or creates it, then returns it.
func (db *postgresDB) CreateOrGetUser(name string) (database.User, error) {
	id := database.NewID()
	_, err := db.c.Exec(`INSERT INTO users (id, name) VALUES ($1, $2) ON CONFLICT (name) DO NOTHING`, id, name)
	if err != nil {
		return database.User{}, err
	}
	return db.getUserByName(name)
}

func (db *postgresDB) getUserByName(name string) (database.User, error) {
	var u database.User
	err := db.c.QueryRow(`SELECT id, name, photo_file_id FROM users WHERE name = $1`, name).
		Scan(&u.ID, &u.Name, &u.PhotoFileID)
	if errors.Is(err, sql.ErrNoRows) {
		return database.User{}, database.ErrUserNotFound
	}
	return u, err
}

// GetUser returns the user with the given identifier.
func (db *postgresDB) GetUser(id string) (database.User, error) {
	var u database.User
	err := db.c.QueryRow(`SELECT id, name, photo_file_id FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Name, &u.PhotoFileID)
	if errors.Is(err, sql.ErrNoRows) {
		return database.User{}, database.ErrUserNotFound
	}
	return u, err
}

// SearchUsers returns the users whose name contains filter (case-insensitive),
// ordered by name. An empty filter returns every user.
func (db *postgresDB) SearchUsers(filter string) ([]database.User, error) {
	rows, err := db.c.Query(`
		SELECT id, name, photo_file_id
		FROM users
		WHERE $1 = '' OR STRPOS(LOWER(name), LOWER($1)) > 0
		ORDER BY name
		LIMIT 1000`, filter)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	users := make([]database.User, 0)
	for rows.Next() {
		var u database.User
		if err := rows.Scan(&u.ID, &u.Name, &u.PhotoFileID); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// SetUserName changes the name of a user, rejecting names already in use.
func (db *postgresDB) SetUserName(id, name string) error {
	res, err := db.c.Exec(`UPDATE users SET name = $2 WHERE id = $1`, id, name)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return database.ErrNameTaken
		}
		return err
	}
	return requireOneRow(res, database.ErrUserNotFound)
}

// SetUserPhoto sets the profile photo of a user.
func (db *postgresDB) SetUserPhoto(id, fileID string) error {
	res, err := db.c.Exec(`UPDATE users SET photo_file_id = $2 WHERE id = $1`, id, fileID)
	if err != nil {
		return err
	}
	return requireOneRow(res, database.ErrUserNotFound)
}

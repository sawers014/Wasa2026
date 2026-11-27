package postgres

import (
	"database/sql"
	"errors"
	"time"

	"github.com/sawers014/Wasa2026/service/database"
)

// CreateUpload records a file for which an upload URL has been generated.
func (db *postgresDB) CreateUpload(u database.Upload) error {
	_, err := db.c.Exec(`
		INSERT INTO uploads (id, owner_id, file_name, content_type, size)
		VALUES ($1, $2, $3, $4, $5)`,
		u.ID, u.OwnerID, u.FileName, u.ContentType, u.Size)
	return err
}

// GetUpload returns an upload by identifier.
func (db *postgresDB) GetUpload(id string) (database.Upload, error) {
	var u database.Upload
	err := db.c.QueryRow(`
		SELECT id, owner_id, file_name, content_type, size, created_at
		FROM uploads WHERE id = $1`, id).
		Scan(&u.ID, &u.OwnerID, &u.FileName, &u.ContentType, &u.Size, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return database.Upload{}, database.ErrUploadNotFound
	}
	return u, err
}

// MarkUploadUsed records that the file has been attached to a message or used
// as a profile/group photo, so that the stale files cleanup does not delete it.
func (db *postgresDB) MarkUploadUsed(id string) error {
	res, err := db.c.Exec(`UPDATE uploads SET used_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return requireOneRow(res, database.ErrUploadNotFound)
}

// ListStaleUploads returns the uploads created before the given time and never
// used.
func (db *postgresDB) ListStaleUploads(before time.Time) ([]database.Upload, error) {
	rows, err := db.c.Query(`
		SELECT id, owner_id, file_name, content_type, size, created_at
		FROM uploads
		WHERE used_at IS NULL AND created_at < $1`, before)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	uploads := make([]database.Upload, 0)
	for rows.Next() {
		var u database.Upload
		if err := rows.Scan(&u.ID, &u.OwnerID, &u.FileName, &u.ContentType, &u.Size, &u.CreatedAt); err != nil {
			return nil, err
		}
		uploads = append(uploads, u)
	}
	return uploads, rows.Err()
}

// DeleteUpload removes the upload record.
func (db *postgresDB) DeleteUpload(id string) error {
	_, err := db.c.Exec(`DELETE FROM uploads WHERE id = $1`, id)
	return err
}

// CanAccessFile reports whether the user is allowed to download the file: the
// owner, anyone for a profile photo, group members for a group photo, and
// conversation members for a file sent in a message.
func (db *postgresDB) CanAccessFile(fileID, userID string) (bool, error) {
	var allowed bool
	err := db.c.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM uploads WHERE id = $1 AND owner_id = $2
			UNION ALL
			SELECT 1 FROM users WHERE photo_file_id = $1
			UNION ALL
			SELECT 1
			FROM conversations c
			JOIN conversation_members cm ON cm.conversation_id = c.id AND cm.user_id = $2
			WHERE c.photo_file_id = $1
			UNION ALL
			SELECT 1
			FROM messages m
			JOIN conversation_members cm ON cm.conversation_id = m.conversation_id AND cm.user_id = $2
			WHERE m.file_id = $1
		)`, fileID, userID).Scan(&allowed)
	return allowed, err
}

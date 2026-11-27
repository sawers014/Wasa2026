package postgres

import (
	"database/sql"

	"github.com/sawers014/Wasa2026/service/database"
)

// ListReactions returns all the reactions to the messages of a conversation.
func (db *postgresDB) ListReactions(conversationID string) ([]database.Reaction, error) {
	rows, err := db.c.Query(`
		SELECT r.id, r.message_id, r.emoji, u.id, u.name, u.photo_file_id
		FROM reactions r
		JOIN users u ON u.id = r.user_id
		JOIN messages m ON m.id = r.message_id
		WHERE m.conversation_id = $1
		ORDER BY r.created_at, r.id`, conversationID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	reactions := make([]database.Reaction, 0)
	for rows.Next() {
		var r database.Reaction
		if err := rows.Scan(&r.ID, &r.MessageID, &r.Emoji,
			&r.User.ID, &r.User.Name, &r.User.PhotoFileID); err != nil {
			return nil, err
		}
		reactions = append(reactions, r)
	}
	return reactions, rows.Err()
}

// AddReaction adds an emoji reaction to a message. Adding the same reaction
// twice is not an error.
func (db *postgresDB) AddReaction(messageID string, user database.User, emoji string) (database.Reaction, error) {
	r := database.Reaction{
		ID:        database.NewID(),
		MessageID: messageID,
		User:      user,
		Emoji:     emoji,
	}
	// If the user already reacted with the same emoji, keep the existing row.
	err := db.c.QueryRow(`
		INSERT INTO reactions (id, message_id, user_id, emoji)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (message_id, user_id, emoji) DO UPDATE SET emoji = EXCLUDED.emoji
		RETURNING id`, r.ID, messageID, user.ID, emoji).Scan(&r.ID)
	return r, err
}

// DeleteReaction removes a reaction of the user.
func (db *postgresDB) DeleteReaction(messageID, reactionID, userID string) error {
	res, err := db.c.Exec(`
		DELETE FROM reactions WHERE id = $1 AND message_id = $2 AND user_id = $3`,
		reactionID, messageID, userID)
	if err != nil {
		return err
	}
	return requireOneRow(res, database.ErrReactionNotFound)
}

// requireOneRow returns notFound if the statement affected no rows.
func requireOneRow(res sql.Result, notFound error) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return notFound
	}
	return nil
}

package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/sawers014/Wasa2026/service/database"
)

// messageSelect selects a message with its sender, its file (if any) and the
// receipt counters used to compute its status. Append a WHERE/ORDER BY clause.
const messageSelect = `
	SELECT m.id, m.conversation_id,
	       u.id, u.name, u.photo_file_id,
	       m.type, m.content,
	       f.id, f.file_name, f.content_type, f.size,
	       m.reply_to_message_id, m.forwarded_from_message_id, m.created_at,
	       (SELECT COUNT(*) FROM message_receipts r WHERE r.message_id = m.id),
	       (SELECT COUNT(*) FROM message_receipts r WHERE r.message_id = m.id AND r.delivered_at IS NOT NULL),
	       (SELECT COUNT(*) FROM message_receipts r WHERE r.message_id = m.id AND r.read_at IS NOT NULL)
	FROM messages m
	JOIN users u ON u.id = m.sender_id
	LEFT JOIN uploads f ON f.id = m.file_id`

// SendMessage stores a message and creates a receipt for every other member of
// the conversation.
func (db *postgresDB) SendMessage(conversationID, senderID, messageType, content, fileID,
	replyToID string) (database.Message, error) {
	return db.createMessage(conversationID, senderID, messageType, content, fileID, replyToID, "")
}

func (db *postgresDB) createMessage(conversationID, senderID, messageType, content, fileID, replyToID,
	forwardedFromID string) (database.Message, error) {
	ctx := context.Background()
	tx, err := db.c.BeginTx(ctx, nil)
	if err != nil {
		return database.Message{}, err
	}
	defer func() { _ = tx.Rollback() }()

	id := database.NewID()
	_, err = tx.Exec(`
		INSERT INTO messages (id, conversation_id, sender_id, type, content, file_id,
		                      reply_to_message_id, forwarded_from_message_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, conversationID, senderID, messageType, content, fileID, replyToID, forwardedFromID)
	if err != nil {
		return database.Message{}, err
	}

	_, err = tx.Exec(`
		INSERT INTO message_receipts (message_id, user_id)
		SELECT $1, user_id
		FROM conversation_members
		WHERE conversation_id = $2 AND user_id <> $3`,
		id, conversationID, senderID)
	if err != nil {
		return database.Message{}, err
	}

	if err := tx.Commit(); err != nil {
		return database.Message{}, err
	}
	return db.GetMessage(id)
}

// GetMessage returns a message by identifier.
func (db *postgresDB) GetMessage(messageID string) (database.Message, error) {
	return scanMessage(db.c.QueryRow(messageSelect+` WHERE m.id = $1`, messageID))
}

// ListMessages returns the messages of a conversation, newest first.
func (db *postgresDB) ListMessages(conversationID string) ([]database.Message, error) {
	rows, err := db.c.Query(messageSelect+`
		WHERE m.conversation_id = $1
		ORDER BY m.created_at DESC, m.id DESC`, conversationID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	messages := make([]database.Message, 0)
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}

// ForwardMessage copies a message into another conversation, pointing to the
// same file instead of copying it.
func (db *postgresDB) ForwardMessage(sourceMessageID, targetConversationID, senderID string) (database.Message, error) {
	source, err := db.GetMessage(sourceMessageID)
	if err != nil {
		return database.Message{}, err
	}
	fileID := ""
	if source.File != nil {
		fileID = source.File.ID
	}
	return db.createMessage(targetConversationID, senderID, source.Type, source.Content, fileID, "",
		sourceMessageID)
}

// DeleteMessage deletes a message sent by the user.
func (db *postgresDB) DeleteMessage(messageID, senderID string) error {
	res, err := db.c.Exec(`DELETE FROM messages WHERE id = $1 AND sender_id = $2`, messageID, senderID)
	if err != nil {
		return err
	}
	return requireOneRow(res, database.ErrMessageNotFound)
}

// MarkDelivered marks every pending message of the user as received, as happens
// when the user loads their conversation list.
func (db *postgresDB) MarkDelivered(userID string) error {
	_, err := db.c.Exec(`
		UPDATE message_receipts SET delivered_at = NOW()
		WHERE user_id = $1 AND delivered_at IS NULL`, userID)
	return err
}

// MarkRead marks every message of the conversation as read by the user, as
// happens when the user opens the conversation.
func (db *postgresDB) MarkRead(conversationID, userID string) error {
	_, err := db.c.Exec(`
		UPDATE message_receipts r
		SET read_at = NOW(), delivered_at = COALESCE(r.delivered_at, NOW())
		FROM messages m
		WHERE r.message_id = m.id AND r.user_id = $1 AND m.conversation_id = $2 AND r.read_at IS NULL`,
		userID, conversationID)
	return err
}

// scanMessage scans a row selected with messageSelect.
func scanMessage(row interface{ Scan(dest ...any) error }) (database.Message, error) {
	var m database.Message
	var fileID, fileName, contentType sql.NullString
	var fileSize sql.NullInt64
	var recipients, delivered, read int64
	err := row.Scan(
		&m.ID, &m.ConversationID,
		&m.Sender.ID, &m.Sender.Name, &m.Sender.PhotoFileID,
		&m.Type, &m.Content,
		&fileID, &fileName, &contentType, &fileSize,
		&m.ReplyToMessageID, &m.ForwardedFromMessageID, &m.CreatedAt,
		&recipients, &delivered, &read,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return database.Message{}, database.ErrMessageNotFound
	}
	if err != nil {
		return database.Message{}, err
	}
	if fileID.Valid {
		m.File = &database.File{
			ID:          fileID.String,
			FileName:    fileName.String,
			ContentType: contentType.String,
			Size:        fileSize.Int64,
		}
	}
	m.Status = messageStatus(recipients, delivered, read)
	return m, nil
}

// messageStatus computes the status of a message from its receipts. A message
// with no recipients (for example, a message in a group with only its sender)
// is "sent".
func messageStatus(recipients, delivered, read int64) string {
	switch {
	case recipients == 0:
		return "sent"
	case read == recipients:
		return "read"
	case delivered == recipients:
		return "delivered"
	default:
		return "sent"
	}
}

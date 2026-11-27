package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/sawers014/Wasa2026/service/database"
)

// CreateDirectConversation returns the direct conversation between the two
// users, creating it if it does not exist yet.
func (db *postgresDB) CreateDirectConversation(userID, otherUserID string) (database.Conversation, error) {
	key := directKey(userID, otherUserID)
	ctx := context.Background()

	tx, err := db.c.BeginTx(ctx, nil)
	if err != nil {
		return database.Conversation{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var id string
	err = tx.QueryRow(`
		INSERT INTO conversations (id, type, direct_key)
		VALUES ($1, 'direct', $2)
		ON CONFLICT (direct_key) DO NOTHING
		RETURNING id`, database.NewID(), key).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		// The conversation already exists.
		_ = tx.Rollback()
		return db.getConversationByDirectKey(key)
	}
	if err != nil {
		return database.Conversation{}, err
	}

	_, err = tx.Exec(`
		INSERT INTO conversation_members (conversation_id, user_id)
		VALUES ($1, $2), ($1, $3)`, id, userID, otherUserID)
	if err != nil {
		return database.Conversation{}, err
	}
	if err := tx.Commit(); err != nil {
		return database.Conversation{}, err
	}
	return database.Conversation{ID: id, Type: "direct"}, nil
}

func (db *postgresDB) getConversationByDirectKey(key string) (database.Conversation, error) {
	var c database.Conversation
	err := db.c.QueryRow(`
		SELECT id, type, name, photo_file_id
		FROM conversations WHERE direct_key = $1`, key).
		Scan(&c.ID, &c.Type, &c.Name, &c.PhotoFileID)
	if errors.Is(err, sql.ErrNoRows) {
		return database.Conversation{}, database.ErrConversationNotFound
	}
	return c, err
}

// directKey returns a stable key for a pair of users, independent of order.
func directKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "|" + b
}

// CreateGroup creates a group conversation with the creator and the given
// members.
func (db *postgresDB) CreateGroup(name, creatorID string, memberIDs []string) (database.Conversation, error) {
	ctx := context.Background()
	tx, err := db.c.BeginTx(ctx, nil)
	if err != nil {
		return database.Conversation{}, err
	}
	defer func() { _ = tx.Rollback() }()

	id := database.NewID()
	if _, err := tx.Exec(`INSERT INTO conversations (id, type, name) VALUES ($1, 'group', $2)`, id, name); err != nil {
		return database.Conversation{}, err
	}

	seen := map[string]bool{creatorID: true}
	members := []string{creatorID}
	for _, memberID := range memberIDs {
		if !seen[memberID] {
			seen[memberID] = true
			members = append(members, memberID)
		}
	}
	for _, memberID := range members {
		if _, err := tx.Exec(`
			INSERT INTO conversation_members (conversation_id, user_id) VALUES ($1, $2)`,
			id, memberID); err != nil {
			return database.Conversation{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return database.Conversation{}, err
	}
	return database.Conversation{ID: id, Type: "group", Name: name}, nil
}

// GetConversation returns a conversation if the user is one of its members.
func (db *postgresDB) GetConversation(conversationID, userID string) (database.Conversation, error) {
	var c database.Conversation
	err := db.c.QueryRow(`
		SELECT c.id, c.type, c.name, c.photo_file_id
		FROM conversations c
		JOIN conversation_members cm ON cm.conversation_id = c.id AND cm.user_id = $2
		WHERE c.id = $1`, conversationID, userID).
		Scan(&c.ID, &c.Type, &c.Name, &c.PhotoFileID)
	if errors.Is(err, sql.ErrNoRows) {
		return database.Conversation{}, database.ErrConversationNotFound
	}
	return c, err
}

// ListConversations returns the conversations of a user, newest activity first,
// with the other participant of direct conversations and the latest message.
func (db *postgresDB) ListConversations(userID string) ([]database.ConversationSummary, error) {
	rows, err := db.c.Query(`
		SELECT c.id, c.type, c.name, c.photo_file_id,
		       ou.id, ou.name, ou.photo_file_id,
		       lm.type, lm.content, lm.created_at
		FROM conversations c
		JOIN conversation_members cm ON cm.conversation_id = c.id AND cm.user_id = $1
		LEFT JOIN LATERAL (
			SELECT m.type, m.content, m.created_at
			FROM messages m
			WHERE m.conversation_id = c.id
			ORDER BY m.created_at DESC, m.id DESC
			LIMIT 1
		) lm ON TRUE
		LEFT JOIN LATERAL (
			SELECT u.id, u.name, u.photo_file_id
			FROM conversation_members ocm
			JOIN users u ON u.id = ocm.user_id
			WHERE ocm.conversation_id = c.id AND ocm.user_id <> $1
			LIMIT 1
		) ou ON c.type = 'direct'
		ORDER BY COALESCE(lm.created_at, c.created_at) DESC, c.id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	summaries := make([]database.ConversationSummary, 0)
	for rows.Next() {
		var s database.ConversationSummary
		var otherID, otherName, otherPhoto sql.NullString
		var lastType, lastContent sql.NullString
		var lastAt sql.NullTime
		if err := rows.Scan(
			&s.ID, &s.Type, &s.Name, &s.PhotoFileID,
			&otherID, &otherName, &otherPhoto,
			&lastType, &lastContent, &lastAt,
		); err != nil {
			return nil, err
		}
		if otherID.Valid {
			s.OtherUser = &database.User{ID: otherID.String, Name: otherName.String, PhotoFileID: otherPhoto.String}
		}
		if lastType.Valid {
			s.LastMessageType = lastType.String
			s.LastMessageContent = lastContent.String
		}
		if lastAt.Valid {
			s.LastMessageAt = lastAt.Time
		}
		summaries = append(summaries, s)
	}
	return summaries, rows.Err()
}

// GetConversationMembers returns the members of a conversation.
func (db *postgresDB) GetConversationMembers(conversationID string) ([]database.User, error) {
	rows, err := db.c.Query(`
		SELECT u.id, u.name, u.photo_file_id
		FROM conversation_members cm
		JOIN users u ON u.id = cm.user_id
		WHERE cm.conversation_id = $1
		ORDER BY u.name`, conversationID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	members := make([]database.User, 0)
	for rows.Next() {
		var u database.User
		if err := rows.Scan(&u.ID, &u.Name, &u.PhotoFileID); err != nil {
			return nil, err
		}
		members = append(members, u)
	}
	return members, rows.Err()
}

// AddGroupMember adds a user to a group. Adding an existing member is not an
// error.
func (db *postgresDB) AddGroupMember(conversationID, userID string) error {
	_, err := db.c.Exec(`
		INSERT INTO conversation_members (conversation_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (conversation_id, user_id) DO NOTHING`, conversationID, userID)
	return err
}

// RemoveGroupMember removes a user from a group.
func (db *postgresDB) RemoveGroupMember(conversationID, userID string) error {
	res, err := db.c.Exec(`
		DELETE FROM conversation_members WHERE conversation_id = $1 AND user_id = $2`,
		conversationID, userID)
	if err != nil {
		return err
	}
	return requireOneRow(res, database.ErrConversationNotFound)
}

// SetGroupName changes the name of a group.
func (db *postgresDB) SetGroupName(conversationID, name string) error {
	res, err := db.c.Exec(`
		UPDATE conversations SET name = $2 WHERE id = $1 AND type = 'group'`, conversationID, name)
	if err != nil {
		return err
	}
	return requireOneRow(res, database.ErrConversationNotFound)
}

// SetGroupPhoto changes the photo of a group.
func (db *postgresDB) SetGroupPhoto(conversationID, fileID string) error {
	res, err := db.c.Exec(`
		UPDATE conversations SET photo_file_id = $2 WHERE id = $1 AND type = 'group'`, conversationID, fileID)
	if err != nil {
		return err
	}
	return requireOneRow(res, database.ErrConversationNotFound)
}

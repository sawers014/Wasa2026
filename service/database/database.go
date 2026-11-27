/*
Package database defines the contract between the app and its data layer. All
data (de)serialization (save/load) from a persistent database is hidden behind
the AppDatabase interface: the rest of the program (for example the API
handlers) depends only on that interface, never on a concrete database.

The only implementation is service/database/postgres. Its constructor opens the
connection, applies pending migrations and returns an AppDatabase:

	db, err := postgres.New(ctx, "postgres://user:password@localhost:5432/decaf?sslmode=disable")
	if err != nil {
		return err
	}
	defer db.Close()

See the "Database migrations" section of the README for details on migrations.
*/
package database

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
)

// AppDatabase is the high level interface for the DB.
type AppDatabase interface {
	// Users.
	CreateOrGetUser(name string) (User, error)
	GetUser(id string) (User, error)
	SearchUsers(filter string) ([]User, error)
	SetUserName(id, name string) error
	SetUserPhoto(id, fileID string) error

	// Uploads.
	CreateUpload(u Upload) error
	GetUpload(id string) (Upload, error)
	MarkUploadUsed(id string) error
	ListStaleUploads(before time.Time) ([]Upload, error)
	DeleteUpload(id string) error
	CanAccessFile(fileID, userID string) (bool, error)

	// Conversations.
	CreateDirectConversation(userID, otherUserID string) (Conversation, error)
	CreateGroup(name, creatorID string, memberIDs []string) (Conversation, error)
	GetConversation(conversationID, userID string) (Conversation, error)
	ListConversations(userID string) ([]ConversationSummary, error)
	GetConversationMembers(conversationID string) ([]User, error)
	AddGroupMember(conversationID, userID string) error
	RemoveGroupMember(conversationID, userID string) error
	SetGroupName(conversationID, name string) error
	SetGroupPhoto(conversationID, fileID string) error

	// Messages.
	SendMessage(conversationID, senderID, messageType, content, fileID, replyToID string) (Message, error)
	GetMessage(messageID string) (Message, error)
	ListMessages(conversationID string) ([]Message, error)
	ForwardMessage(sourceMessageID, targetConversationID, senderID string) (Message, error)
	DeleteMessage(messageID, senderID string) error
	MarkDelivered(userID string) error
	MarkRead(conversationID, userID string) error

	// Reactions.
	ListReactions(conversationID string) ([]Reaction, error)
	AddReaction(messageID string, user User, emoji string) (Reaction, error)
	DeleteReaction(messageID, reactionID, userID string) error

	Ping() error
	Close() error
}

// User is a public user profile.
type User struct {
	ID          string
	Name        string
	PhotoFileID string
}

// File is the metadata of an uploaded file.
type File struct {
	ID          string
	FileName    string
	ContentType string
	Size        int64
}

// Upload is a file uploaded through createUpload. OwnerID is the user who
// requested the upload URL; UsedAt is zero until the file is attached to a
// message or used as a profile/group photo.
type Upload struct {
	File
	OwnerID   string
	CreatedAt time.Time
}

// Conversation is a direct or group conversation.
type Conversation struct {
	ID          string
	Type        string
	Name        string
	PhotoFileID string
}

// ConversationSummary is a conversation plus the data needed by the
// conversation list: the other participant (direct conversations) and the
// latest message. LastMessageAt is zero when the conversation has no messages.
type ConversationSummary struct {
	Conversation
	OtherUser          *User
	LastMessageType    string
	LastMessageContent string
	LastMessageAt      time.Time
}

// Message is a message in a conversation. File is nil for text messages.
// Status is "sent", "delivered" or "read".
type Message struct {
	ID                     string
	ConversationID         string
	Sender                 User
	Type                   string
	Content                string
	File                   *File
	ReplyToMessageID       string
	ForwardedFromMessageID string
	CreatedAt              time.Time
	Status                 string
}

// Reaction is an emoji reaction to a message.
type Reaction struct {
	ID        string
	MessageID string
	User      User
	Emoji     string
}

// ErrUserNotFound is returned when a user does not exist.
var ErrUserNotFound = errors.New("user not found")

// ErrNameTaken is returned by SetUserName when another user already has the
// requested name.
var ErrNameTaken = errors.New("name already taken")

// ErrUploadNotFound is returned when an upload does not exist.
var ErrUploadNotFound = errors.New("upload not found")

// ErrConversationNotFound is returned when a conversation does not exist or
// the user is not one of its members.
var ErrConversationNotFound = errors.New("conversation not found")

// ErrMessageNotFound is returned when a message does not exist.
var ErrMessageNotFound = errors.New("message not found")

// ErrReactionNotFound is returned when a reaction does not exist or does not
// belong to the user.
var ErrReactionNotFound = errors.New("reaction not found")

// NewID returns a random identifier suitable for the string IDs used by the
// API (128 bits, hex-encoded).
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand.Read never fails on supported platforms; if it does, the
		// process cannot generate safe identifiers.
		panic("generating random ID: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}

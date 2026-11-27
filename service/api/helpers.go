package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

const (
	// downloadURLExpiry is how long presigned download URLs remain valid.
	downloadURLExpiry = 5 * time.Minute
	// uploadURLExpiry is how long presigned upload URLs remain valid.
	uploadURLExpiry = 15 * time.Minute
	// maxJSONBodySize is the maximum size of a request body (file contents do
	// not pass through the API, so request bodies are small).
	maxJSONBodySize = 1 << 20
)

var (
	usernamePattern    = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,16}$`)
	identifierPattern  = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
	contentTypePattern = regexp.MustCompile(`^[A-Za-z0-9!#$&^_.+-]+/[A-Za-z0-9!#$&^_.+-]+$`)
)

// writeJSON sends v as a JSON response with the given HTTP status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError sends the standard error payload.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

// decodeJSON decodes the request body into v.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodySize)
	return json.NewDecoder(r.Body).Decode(v)
}

// validUsername reports whether s is a valid username.
func validUsername(s string) bool {
	return usernamePattern.MatchString(s)
}

// validIdentifier reports whether s is a valid identifier used in paths and
// bodies.
func validIdentifier(s string) bool {
	return identifierPattern.MatchString(s)
}

// validContentType reports whether s is a valid MIME type.
func validContentType(s string) bool {
	return contentTypePattern.MatchString(s)
}

// validText reports whether s has between min and max characters (runes).
func validText(s string, min, max int) bool {
	n := utf8.RuneCountInString(s)
	return n >= min && n <= max
}

// validFileName reports whether s is a valid original file name.
func validFileName(s string) bool {
	return validText(s, 1, 255) && !strings.ContainsAny(s, "\r\n")
}

// downloadURL returns a presigned download URL for the file, or an empty string
// if there is no file or signing fails.
func (rt *_router) downloadURL(ctx context.Context, fileID string) string {
	if fileID == "" {
		return ""
	}
	url, err := rt.storage.PresignedGetURL(ctx, fileID, downloadURLExpiry)
	if err != nil {
		reqcontext.FromContext(ctx).Logger.WithError(err).Error("cannot sign the download URL")
		return ""
	}
	return url
}

// userToResponse converts a database user to its JSON representation.
func (rt *_router) userToResponse(ctx context.Context, u database.User) userResponse {
	return userResponse{
		Identifier: u.ID,
		Name:       u.Name,
		PhotoURL:   rt.downloadURL(ctx, u.PhotoFileID),
	}
}

// fileToResponse converts a database file to its JSON representation.
func (rt *_router) fileToResponse(ctx context.Context, f *database.File) *fileResponse {
	if f == nil {
		return nil
	}
	return &fileResponse{
		FileID:      f.ID,
		FileName:    f.FileName,
		ContentType: f.ContentType,
		Size:        f.Size,
		DownloadURL: rt.downloadURL(ctx, f.ID),
	}
}

// reactionToResponse converts a database reaction to its JSON representation.
func (rt *_router) reactionToResponse(ctx context.Context, r database.Reaction) reactionResponse {
	return reactionResponse{
		ID:        r.ID,
		MessageID: r.MessageID,
		User:      rt.userToResponse(ctx, r.User),
		Emoji:     r.Emoji,
	}
}

// messageToResponse converts a database message to its JSON representation.
// reactions are the reactions to this message.
func (rt *_router) messageToResponse(ctx context.Context, m database.Message,
	reactions []database.Reaction) messageResponse {
	resp := messageResponse{
		ID:                     m.ID,
		ConversationID:         m.ConversationID,
		Sender:                 rt.userToResponse(ctx, m.Sender),
		Timestamp:              m.CreatedAt,
		Type:                   m.Type,
		Content:                m.Content,
		File:                   rt.fileToResponse(ctx, m.File),
		ReplyToMessageID:       m.ReplyToMessageID,
		ForwardedFromMessageID: m.ForwardedFromMessageID,
		Status:                 m.Status,
		Reactions:              make([]reactionResponse, 0, len(reactions)),
	}
	for _, r := range reactions {
		resp.Reactions = append(resp.Reactions, rt.reactionToResponse(ctx, r))
	}
	return resp
}

// requireFile checks that the file exists, belongs to the user and has actually
// been uploaded to the object storage. It returns the upload metadata.
func (rt *_router) requireFile(ctx context.Context, fileID, ownerID string) (database.Upload, error) {
	upload, err := rt.db.GetUpload(fileID)
	if err != nil {
		return database.Upload{}, err
	}
	if upload.OwnerID != ownerID {
		return database.Upload{}, database.ErrUploadNotFound
	}
	if _, err := rt.storage.Stat(ctx, fileID); err != nil {
		return database.Upload{}, err
	}
	return upload, nil
}

// requireGroup returns the group if it exists and the user is a member.
func (rt *_router) requireGroup(groupID, userID string) (database.Conversation, error) {
	conversation, err := rt.db.GetConversation(groupID, userID)
	if err != nil {
		return database.Conversation{}, err
	}
	if conversation.Type != "group" {
		return database.Conversation{}, database.ErrConversationNotFound
	}
	return conversation, nil
}

// writeGroupError replies to a request that failed while accessing a group.
func (rt *_router) writeGroupError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, database.ErrConversationNotFound) {
		writeError(w, http.StatusNotFound, "group not found")
		return
	}
	reqcontext.FromContext(r.Context()).Logger.WithError(err).Error("cannot access the group")
	writeError(w, http.StatusInternalServerError, "internal server error")
}

// requireVisibleMessage checks that the message exists and the user is a member
// of its conversation.
func (rt *_router) requireVisibleMessage(messageID, userID string) error {
	message, err := rt.db.GetMessage(messageID)
	if err != nil {
		return err
	}
	_, err = rt.db.GetConversation(message.ConversationID, userID)
	return err
}

// writeMessageError replies to a request that failed while accessing a message.
func (rt *_router) writeMessageError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, database.ErrMessageNotFound) || errors.Is(err, database.ErrConversationNotFound) {
		writeError(w, http.StatusNotFound, "message not found")
		return
	}
	reqcontext.FromContext(r.Context()).Logger.WithError(err).Error("cannot access the message")
	writeError(w, http.StatusInternalServerError, "internal server error")
}

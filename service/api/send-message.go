package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
	"github.com/sawers014/Wasa2026/service/objectstorage"
)

// sendMessage sends a text, photo or file message to a conversation.
func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	conversationID := chi.URLParam(r, "conversationId")
	if !validIdentifier(conversationID) {
		writeError(w, http.StatusNotFound, "conversation not found")
		return
	}
	if _, err := rt.db.GetConversation(conversationID, user.ID); err != nil {
		if errors.Is(err, database.ErrConversationNotFound) {
			writeError(w, http.StatusNotFound, "conversation not found")
			return
		}
		ctx.Logger.WithError(err).Error("cannot get the conversation")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req sendMessageRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.Type != "text" && req.Type != "photo" && req.Type != "file" {
		writeError(w, http.StatusBadRequest, "invalid message type")
		return
	}
	if req.Type == "text" && req.FileID != "" {
		writeError(w, http.StatusBadRequest, "text messages cannot have a file")
		return
	}
	if !validText(req.Content, 0, 4096) {
		writeError(w, http.StatusBadRequest, "invalid message content")
		return
	}

	switch req.Type {
	case "text":
		if strings.TrimSpace(req.Content) == "" {
			writeError(w, http.StatusBadRequest, "text messages require content")
			return
		}
	case "photo", "file":
		if !validIdentifier(req.FileID) {
			writeError(w, http.StatusBadRequest, "invalid file ID")
			return
		}
		if _, err := rt.requireFile(r.Context(), req.FileID, user.ID); err != nil {
			if errors.Is(err, database.ErrUploadNotFound) || errors.Is(err, objectstorage.ErrObjectNotFound) {
				writeError(w, http.StatusBadRequest, "invalid file or file not found")
				return
			}
			ctx.Logger.WithError(err).Error("cannot check the message file")
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}

	if req.ReplyToMessageID != "" {
		if !validIdentifier(req.ReplyToMessageID) {
			writeError(w, http.StatusBadRequest, "invalid replied message ID")
			return
		}
		replied, err := rt.db.GetMessage(req.ReplyToMessageID)
		if errors.Is(err, database.ErrMessageNotFound) {
			writeError(w, http.StatusNotFound, "replied message not found")
			return
		}
		if err != nil {
			ctx.Logger.WithError(err).Error("cannot get the replied message")
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if replied.ConversationID != conversationID {
			writeError(w, http.StatusBadRequest, "the replied message is in another conversation")
			return
		}
	}

	message, err := rt.db.SendMessage(conversationID, user.ID, req.Type, req.Content, req.FileID,
		req.ReplyToMessageID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot send the message")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if req.FileID != "" {
		if err := rt.db.MarkUploadUsed(req.FileID); err != nil {
			ctx.Logger.WithError(err).Error("cannot mark the message file as used")
		}
	}

	writeJSON(w, http.StatusCreated, rt.messageToResponse(r.Context(), message, nil))
}

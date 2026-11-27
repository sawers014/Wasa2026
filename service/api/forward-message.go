package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// forwardMessage forwards a message to another conversation. Files are not
// copied: the new message points to the same file.
func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	messageID := chi.URLParam(r, "messageId")
	if !validIdentifier(messageID) {
		writeError(w, http.StatusNotFound, "message not found")
		return
	}
	source, err := rt.db.GetMessage(messageID)
	if errors.Is(err, database.ErrMessageNotFound) {
		writeError(w, http.StatusNotFound, "message not found")
		return
	}
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the message")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if _, err := rt.db.GetConversation(source.ConversationID, user.ID); err != nil {
		if errors.Is(err, database.ErrConversationNotFound) {
			writeError(w, http.StatusNotFound, "message not found")
			return
		}
		ctx.Logger.WithError(err).Error("cannot get the source conversation")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var req forwardMessageRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validIdentifier(req.TargetConversationID) {
		writeError(w, http.StatusBadRequest, "invalid target conversation ID")
		return
	}
	if _, err := rt.db.GetConversation(req.TargetConversationID, user.ID); err != nil {
		if errors.Is(err, database.ErrConversationNotFound) {
			writeError(w, http.StatusNotFound, "target conversation not found")
			return
		}
		ctx.Logger.WithError(err).Error("cannot get the target conversation")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	message, err := rt.db.ForwardMessage(messageID, req.TargetConversationID, user.ID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot forward the message")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, rt.messageToResponse(r.Context(), message, nil))
}

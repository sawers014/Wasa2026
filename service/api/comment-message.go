package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// commentMessage adds an emoji reaction to a message.
func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	messageID := chi.URLParam(r, "messageId")
	if !validIdentifier(messageID) {
		writeError(w, http.StatusNotFound, "message not found")
		return
	}
	if err := rt.requireVisibleMessage(messageID, user.ID); err != nil {
		rt.writeMessageError(w, r, err)
		return
	}

	var req commentMessageRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validText(req.Emoji, 1, 16) {
		writeError(w, http.StatusBadRequest, "invalid emoji")
		return
	}

	reaction, err := rt.db.AddReaction(messageID, user, req.Emoji)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot add the reaction")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, rt.reactionToResponse(r.Context(), reaction))
}

// uncommentMessage removes one of the reactions of the authenticated user.
func (rt *_router) uncommentMessage(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())

	messageID := chi.URLParam(r, "messageId")
	commentID := chi.URLParam(r, "commentId")
	if !validIdentifier(messageID) || !validIdentifier(commentID) {
		writeError(w, http.StatusNotFound, "reaction not found")
		return
	}
	if err := rt.requireVisibleMessage(messageID, user.ID); err != nil {
		rt.writeMessageError(w, r, err)
		return
	}

	err := rt.db.DeleteReaction(messageID, commentID, user.ID)
	if errors.Is(err, database.ErrReactionNotFound) {
		writeError(w, http.StatusNotFound, "reaction not found")
		return
	}
	if err != nil {
		reqcontext.FromContext(r.Context()).Logger.WithError(err).Error("cannot delete the reaction")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

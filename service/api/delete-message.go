package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// deleteMessage deletes a message sent by the authenticated user.
func (rt *_router) deleteMessage(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	messageID := chi.URLParam(r, "messageId")
	if !validIdentifier(messageID) {
		writeError(w, http.StatusNotFound, "message not found")
		return
	}

	err := rt.db.DeleteMessage(messageID, user.ID)
	if errors.Is(err, database.ErrMessageNotFound) {
		writeError(w, http.StatusNotFound, "message not found")
		return
	}
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot delete the message")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

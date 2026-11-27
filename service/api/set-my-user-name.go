package api

import (
	"errors"
	"net/http"

	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// setMyUserName changes the username of the authenticated user.
func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	var req setUserNameRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validUsername(req.Name) {
		writeError(w, http.StatusBadRequest, "invalid username")
		return
	}

	err := rt.db.SetUserName(user.ID, req.Name)
	switch {
	case errors.Is(err, database.ErrNameTaken):
		writeError(w, http.StatusConflict, "username already in use")
		return
	case errors.Is(err, database.ErrUserNotFound):
		writeError(w, http.StatusUnauthorized, "unknown user")
		return
	case err != nil:
		ctx.Logger.WithError(err).Error("cannot change the username")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	user.Name = req.Name
	writeJSON(w, http.StatusOK, rt.userToResponse(r.Context(), user))
}

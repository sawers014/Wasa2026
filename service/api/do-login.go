package api

import (
	"net/http"

	"github.com/sawers014/Wasa2026/service/api/reqcontext"
)

// doLogin logs in an existing user or creates it, and returns the identifier to
// use as the Bearer token.
func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validUsername(req.Name) {
		writeError(w, http.StatusBadRequest, "invalid username")
		return
	}

	user, err := rt.db.CreateOrGetUser(req.Name)
	if err != nil {
		reqcontext.FromContext(r.Context()).Logger.WithError(err).Error("cannot log in the user")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, loginResponse{Identifier: user.ID})
}

package api

import (
	"net/http"

	"github.com/sawers014/Wasa2026/service/api/reqcontext"
)

// searchUsers lists the users, optionally filtered by username.
func (rt *_router) searchUsers(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())

	filter := r.URL.Query().Get("username")
	if filter != "" && !validUsername(filter) {
		writeError(w, http.StatusBadRequest, "invalid username filter")
		return
	}

	users, err := rt.db.SearchUsers(filter)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot search the users")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	resp := make([]userResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, rt.userToResponse(r.Context(), u))
	}
	writeJSON(w, http.StatusOK, resp)
}

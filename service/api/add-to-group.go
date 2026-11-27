package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// addToGroup adds a user to a group.
func (rt *_router) addToGroup(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	groupID := chi.URLParam(r, "groupId")
	if !validIdentifier(groupID) {
		writeError(w, http.StatusNotFound, "group not found")
		return
	}
	if _, err := rt.requireGroup(groupID, user.ID); err != nil {
		rt.writeGroupError(w, r, err)
		return
	}

	var req addToGroupRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validIdentifier(req.Identifier) {
		writeError(w, http.StatusBadRequest, "invalid user identifier")
		return
	}
	if _, err := rt.db.GetUser(req.Identifier); errors.Is(err, database.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	} else if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the user")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := rt.db.AddGroupMember(groupID, req.Identifier); err != nil {
		ctx.Logger.WithError(err).Error("cannot add the group member")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// leaveGroup removes the authenticated user from a group.
func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())

	groupID := chi.URLParam(r, "groupId")
	if !validIdentifier(groupID) {
		writeError(w, http.StatusNotFound, "group not found")
		return
	}
	if _, err := rt.requireGroup(groupID, user.ID); err != nil {
		rt.writeGroupError(w, r, err)
		return
	}

	if err := rt.db.RemoveGroupMember(groupID, user.ID); err != nil {
		rt.writeGroupError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

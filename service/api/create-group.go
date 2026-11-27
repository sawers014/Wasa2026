package api

import (
	"errors"
	"net/http"

	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// createGroup creates a group conversation with the given members.
func (rt *_router) createGroup(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	var req createGroupRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validText(req.Name, 1, 64) {
		writeError(w, http.StatusBadRequest, "invalid group name")
		return
	}
	if len(req.MemberIdentifiers) < 1 || len(req.MemberIdentifiers) > 100 {
		writeError(w, http.StatusBadRequest, "invalid group members")
		return
	}
	for _, memberID := range req.MemberIdentifiers {
		if !validIdentifier(memberID) {
			writeError(w, http.StatusBadRequest, "invalid member identifier")
			return
		}
		if _, err := rt.db.GetUser(memberID); errors.Is(err, database.ErrUserNotFound) {
			writeError(w, http.StatusNotFound, "member not found")
			return
		} else if err != nil {
			ctx.Logger.WithError(err).Error("cannot get the group member")
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}

	conversation, err := rt.db.CreateGroup(req.Name, user.ID, req.MemberIdentifiers)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot create the group")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	members, err := rt.db.GetConversationMembers(conversation.ID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the group members")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	resp := groupResponse{
		ID:      conversation.ID,
		Name:    conversation.Name,
		Members: make([]userResponse, 0, len(members)),
	}
	for _, member := range members {
		resp.Members = append(resp.Members, rt.userToResponse(r.Context(), member))
	}
	writeJSON(w, http.StatusCreated, resp)
}

package api

import (
	"errors"
	"net/http"

	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// createConversation starts a direct conversation with another user.
func (rt *_router) createConversation(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	var req createConversationRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validIdentifier(req.OtherUserIdentifier) {
		writeError(w, http.StatusBadRequest, "invalid user identifier")
		return
	}
	if req.OtherUserIdentifier == user.ID {
		writeError(w, http.StatusBadRequest, "cannot start a conversation with yourself")
		return
	}

	other, err := rt.db.GetUser(req.OtherUserIdentifier)
	if errors.Is(err, database.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the other user")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	conversation, err := rt.db.CreateDirectConversation(user.ID, other.ID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot create the conversation")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	members, err := rt.db.GetConversationMembers(conversation.ID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the conversation members")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	resp := conversationResponse{
		ID:       conversation.ID,
		Type:     conversation.Type,
		Name:     other.Name,
		PhotoURL: rt.downloadURL(r.Context(), other.PhotoFileID),
		Members:  make([]userResponse, 0, len(members)),
		Messages: make([]messageResponse, 0),
	}
	for _, m := range members {
		resp.Members = append(resp.Members, rt.userToResponse(r.Context(), m))
	}
	writeJSON(w, http.StatusCreated, resp)
}

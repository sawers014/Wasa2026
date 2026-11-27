package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// getConversation returns the details and the messages of a conversation.
// Opening the conversation marks its messages as read.
func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	conversationID := chi.URLParam(r, "conversationId")
	if !validIdentifier(conversationID) {
		writeError(w, http.StatusNotFound, "conversation not found")
		return
	}

	conversation, err := rt.db.GetConversation(conversationID, user.ID)
	if errors.Is(err, database.ErrConversationNotFound) {
		writeError(w, http.StatusNotFound, "conversation not found")
		return
	}
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the conversation")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := rt.db.MarkRead(conversationID, user.ID); err != nil {
		ctx.Logger.WithError(err).Error("cannot mark the messages as read")
	}

	members, err := rt.db.GetConversationMembers(conversationID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot get the conversation members")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	messages, err := rt.db.ListMessages(conversationID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot list the messages")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	reactions, err := rt.db.ListReactions(conversationID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot list the reactions")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	reactionsByMessage := make(map[string][]database.Reaction)
	for _, reaction := range reactions {
		reactionsByMessage[reaction.MessageID] = append(reactionsByMessage[reaction.MessageID], reaction)
	}

	resp := conversationResponse{
		ID:       conversation.ID,
		Type:     conversation.Type,
		Name:     conversation.Name,
		PhotoURL: rt.downloadURL(r.Context(), conversation.PhotoFileID),
		Members:  make([]userResponse, 0, len(members)),
		Messages: make([]messageResponse, 0, len(messages)),
	}
	if conversation.Type == "direct" {
		for _, member := range members {
			if member.ID != user.ID {
				resp.Name = member.Name
				resp.PhotoURL = rt.downloadURL(r.Context(), member.PhotoFileID)
				break
			}
		}
	}
	for _, member := range members {
		resp.Members = append(resp.Members, rt.userToResponse(r.Context(), member))
	}
	for _, message := range messages {
		resp.Messages = append(resp.Messages,
			rt.messageToResponse(r.Context(), message, reactionsByMessage[message.ID]))
	}
	writeJSON(w, http.StatusOK, resp)
}

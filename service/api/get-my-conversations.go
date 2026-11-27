package api

import (
	"net/http"
	"time"

	"github.com/sawers014/Wasa2026/service/api/reqcontext"
)

// getMyConversations returns the conversations of the authenticated user,
// newest activity first. It also marks the user's pending messages as
// delivered: loading the conversation list is how a client receives them.
func (rt *_router) getMyConversations(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	if err := rt.db.MarkDelivered(user.ID); err != nil {
		ctx.Logger.WithError(err).Error("cannot mark the messages as delivered")
	}

	summaries, err := rt.db.ListConversations(user.ID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot list the conversations")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	resp := make([]conversationSummaryResponse, 0, len(summaries))
	for _, s := range summaries {
		item := conversationSummaryResponse{
			ID:   s.ID,
			Type: s.Type,
			Name: s.Name,
		}
		if s.Type == "direct" && s.OtherUser != nil {
			item.Name = s.OtherUser.Name
			item.PhotoURL = rt.downloadURL(r.Context(), s.OtherUser.PhotoFileID)
		} else {
			item.PhotoURL = rt.downloadURL(r.Context(), s.PhotoFileID)
		}
		if s.LastMessageType != "" {
			item.LastMessageType = s.LastMessageType
			if s.LastMessageType == "text" {
				item.LastMessagePreview = s.LastMessageContent
			}
		}
		if !s.LastMessageAt.IsZero() {
			item.LastMessageAt = s.LastMessageAt.Format(time.RFC3339Nano)
		}
		resp = append(resp, item)
	}
	writeJSON(w, http.StatusOK, resp)
}

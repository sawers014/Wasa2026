package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Handler returns an instance of chi.Mux that handles the APIs registered here.
func (rt *_router) Handler() http.Handler {
	// Public routes.
	rt.router.Post("/session", rt.doLogin)
	rt.router.Get("/liveness", rt.liveness)

	// Authenticated routes.
	rt.router.Group(func(r chi.Router) {
		r.Use(rt.authMiddleware)

		r.Get("/users", rt.searchUsers)
		r.Put("/users/me/name", rt.setMyUserName)
		r.Put("/users/me/photo", rt.setMyPhoto)

		r.Post("/uploads", rt.createUpload)
		r.Get("/files/{fileId}", rt.getFile)

		r.Get("/conversations", rt.getMyConversations)
		r.Post("/conversations", rt.createConversation)
		r.Get("/conversations/{conversationId}", rt.getConversation)
		r.Post("/conversations/{conversationId}/messages", rt.sendMessage)

		r.Post("/messages/{messageId}/forward", rt.forwardMessage)
		r.Post("/messages/{messageId}/comments", rt.commentMessage)
		r.Delete("/messages/{messageId}/comments/{commentId}", rt.uncommentMessage)
		r.Delete("/messages/{messageId}", rt.deleteMessage)

		r.Post("/groups", rt.createGroup)
		r.Post("/groups/{groupId}/members", rt.addToGroup)
		r.Delete("/groups/{groupId}/members/me", rt.leaveGroup)
		r.Put("/groups/{groupId}/name", rt.setGroupName)
		r.Put("/groups/{groupId}/photo", rt.setGroupPhoto)
	})

	return rt.router
}

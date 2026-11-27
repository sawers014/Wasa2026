package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// userContextKey is the context key of the authenticated user.
type userContextKey struct{}

// userFromContext returns the authenticated user stored by authMiddleware.
func userFromContext(ctx context.Context) database.User {
	u, _ := ctx.Value(userContextKey{}).(database.User)
	return u
}

// authMiddleware authenticates the request using the Bearer token, which is the
// user identifier returned by doLogin. It replies with HTTP 401 if the header is
// missing or invalid.
func (rt *_router) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			writeError(w, http.StatusUnauthorized, "missing or invalid Authorization header")
			return
		}
		token = strings.TrimSpace(token)
		if !validIdentifier(token) {
			writeError(w, http.StatusUnauthorized, "invalid Authorization header")
			return
		}

		user, err := rt.db.GetUser(token)
		if errors.Is(err, database.ErrUserNotFound) {
			writeError(w, http.StatusUnauthorized, "unknown user")
			return
		}
		if err != nil {
			reqcontext.FromContext(r.Context()).Logger.WithError(err).Error("cannot authenticate the user")
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey{}, user)))
	})
}

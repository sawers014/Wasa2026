package api

import (
	"errors"
	"net/http"

	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
	"github.com/sawers014/Wasa2026/service/objectstorage"
)

// setMyPhoto sets the profile photo of the authenticated user.
func (rt *_router) setMyPhoto(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	var req setPhotoRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validIdentifier(req.FileID) {
		writeError(w, http.StatusBadRequest, "invalid file ID")
		return
	}

	if _, err := rt.requireFile(r.Context(), req.FileID, user.ID); err != nil {
		if errors.Is(err, database.ErrUploadNotFound) || errors.Is(err, objectstorage.ErrObjectNotFound) {
			writeError(w, http.StatusBadRequest, "invalid photo or file not found")
			return
		}
		ctx.Logger.WithError(err).Error("cannot check the profile photo")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := rt.db.MarkUploadUsed(req.FileID); err != nil {
		ctx.Logger.WithError(err).Error("cannot mark the profile photo as used")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if err := rt.db.SetUserPhoto(user.ID, req.FileID); err != nil {
		ctx.Logger.WithError(err).Error("cannot set the profile photo")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

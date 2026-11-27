package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
	"github.com/sawers014/Wasa2026/service/objectstorage"
)

// setGroupName changes the name of a group.
func (rt *_router) setGroupName(w http.ResponseWriter, r *http.Request) {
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

	var req setGroupNameRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validText(req.Name, 1, 64) {
		writeError(w, http.StatusBadRequest, "invalid group name")
		return
	}

	if err := rt.db.SetGroupName(groupID, req.Name); err != nil {
		rt.writeGroupError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// setGroupPhoto changes the photo of a group.
func (rt *_router) setGroupPhoto(w http.ResponseWriter, r *http.Request) {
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
		ctx.Logger.WithError(err).Error("cannot check the group photo")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := rt.db.MarkUploadUsed(req.FileID); err != nil {
		ctx.Logger.WithError(err).Error("cannot mark the group photo as used")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if err := rt.db.SetGroupPhoto(groupID, req.FileID); err != nil {
		rt.writeGroupError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

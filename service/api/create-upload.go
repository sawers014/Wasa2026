package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sawers014/Wasa2026/service/api/reqcontext"
	"github.com/sawers014/Wasa2026/service/database"
)

// createUpload returns a presigned URL that the client uses to upload a file
// directly to the object storage.
func (rt *_router) createUpload(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	var req fileUploadRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if !validFileName(req.FileName) {
		writeError(w, http.StatusBadRequest, "invalid file name")
		return
	}
	if !validContentType(req.ContentType) {
		writeError(w, http.StatusBadRequest, "invalid content type")
		return
	}
	if req.Size < 1 || req.Size > rt.maxUploadSize {
		writeError(w, http.StatusBadRequest, "invalid file size")
		return
	}

	id := database.NewID()
	upload := database.Upload{
		File: database.File{
			ID:          id,
			FileName:    req.FileName,
			ContentType: req.ContentType,
			Size:        req.Size,
		},
		OwnerID: user.ID,
	}
	if err := rt.db.CreateUpload(upload); err != nil {
		ctx.Logger.WithError(err).Error("cannot create the upload")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	url, err := rt.storage.PresignedPutURL(r.Context(), id, req.Size, req.ContentType, uploadURLExpiry)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot sign the upload URL")
		if err := rt.db.DeleteUpload(id); err != nil {
			ctx.Logger.WithError(err).Error("cannot remove the failed upload")
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, fileUploadResponse{FileID: id, UploadURL: url})
}

// getFile returns a presigned URL to download a file, if the user is allowed to
// see it.
func (rt *_router) getFile(w http.ResponseWriter, r *http.Request) {
	ctx := reqcontext.FromContext(r.Context())
	user := userFromContext(r.Context())

	fileID := chi.URLParam(r, "fileId")
	if !validIdentifier(fileID) {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}

	if _, err := rt.db.GetUpload(fileID); err != nil {
		if errors.Is(err, database.ErrUploadNotFound) {
			writeError(w, http.StatusNotFound, "file not found")
			return
		}
		ctx.Logger.WithError(err).Error("cannot get the file")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	allowed, err := rt.db.CanAccessFile(fileID, user.ID)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot check the file permissions")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if !allowed {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}

	url, err := rt.storage.PresignedGetURL(r.Context(), fileID, downloadURLExpiry)
	if err != nil {
		ctx.Logger.WithError(err).Error("cannot sign the download URL")
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, fileDownloadResponse{DownloadURL: url})
}

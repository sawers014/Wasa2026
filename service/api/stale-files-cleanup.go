package api

import (
	"context"
	"time"

	"github.com/sawers014/Wasa2026/service/globaltime"
)

// staleFilesCleanupInterval is how often uploaded but unused files are deleted.
const staleFilesCleanupInterval = 10 * time.Minute

// staleFilesCleanup periodically deletes files that were uploaded but never
// used, both from the object storage and from the database.
func (rt *_router) staleFilesCleanup(ctx context.Context) {
	rt.deleteStaleFiles(ctx)

	ticker := time.NewTicker(staleFilesCleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rt.deleteStaleFiles(ctx)
		}
	}
}

func (rt *_router) deleteStaleFiles(ctx context.Context) {
	before := globaltime.Now().Add(-rt.staleFileExpiration)
	uploads, err := rt.db.ListStaleUploads(before)
	if err != nil {
		rt.baseLogger.WithError(err).Error("cannot list the stale files")
		return
	}
	for _, upload := range uploads {
		if err := rt.storage.Delete(ctx, upload.ID); err != nil {
			rt.baseLogger.WithError(err).WithField("file", upload.ID).Error("cannot delete the stale file")
			continue
		}
		if err := rt.db.DeleteUpload(upload.ID); err != nil {
			rt.baseLogger.WithError(err).WithField("file", upload.ID).Error("cannot delete the stale upload")
		}
	}
}

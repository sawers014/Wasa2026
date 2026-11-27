package api

// Close stops the background goroutines started by the API package.
func (rt *_router) Close() error {
	rt.cleanupCancel()
	return nil
}

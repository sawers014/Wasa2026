package api

import "net/http"

// liveness checks that the API can serve requests, i.e. that the database and
// the object storage are reachable.
func (rt *_router) liveness(w http.ResponseWriter, r *http.Request) {
	if err := rt.db.Ping(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if err := rt.storage.Ping(r.Context()); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

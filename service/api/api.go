/*
Package api exposes the main API engine. All HTTP APIs are handled here -
so-called "business logic" should be here, or in a dedicated package (if that
logic is complex enough).

To use this package, you should create a new instance with New() passing a valid
Config. The resulting Router will have the Router.Handler() function that
returns a handler that can be used in a http.Server (or in other middlewares).

The HTTP layer is built on top of the chi router
(https://github.com/go-chi/chi). Middleware is plain net/http middleware, and
the request-specific data is carried in the request's context.Context (see the
reqcontext package).

Example:

	// Create the API router
	apirouter, err := api.New(api.Config{
		Logger:   logger,
		Database: appdb,
		Storage:  storage,
	})
	if err != nil {
		logger.WithError(err).Error("error creating the API server instance")
		return fmt.Errorf("error creating the API server instance: %w", err)
	}
	router := apirouter.Handler()

	// Create the API server
	apiserver := http.Server{
		Addr:              cfg.Web.APIHost,
		Handler:           router,
		ReadTimeout:       cfg.Web.ReadTimeout,
		ReadHeaderTimeout: cfg.Web.ReadTimeout,
		WriteTimeout:      cfg.Web.WriteTimeout,
	}

	// Start the service listening for requests in a separate goroutine
	apiserver.ListenAndServe()

See the `main.go` file inside the `cmd/webapi` for a full usage example.
*/
package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/sawers014/Wasa2026/service/database"
	"github.com/sawers014/Wasa2026/service/objectstorage"
	"github.com/sirupsen/logrus"
)

// Config is used to provide dependencies and configuration to the New function.
type Config struct {
	// Logger where log entries are sent.
	Logger logrus.FieldLogger

	// Database is the instance of database.AppDatabase where data are saved.
	Database database.AppDatabase

	// Storage is the object storage where files are saved.
	Storage objectstorage.ObjectStorage

	// MaxUploadSize is the maximum size of an uploaded file, in bytes.
	MaxUploadSize int64

	// StaleFileExpiration is how long an uploaded but unused file is kept before
	// being deleted.
	StaleFileExpiration time.Duration
}

// Router is the package API interface representing an API handler builder.
type Router interface {
	// Handler returns an HTTP handler for APIs provided in this package.
	Handler() http.Handler

	// Close terminates any resource used in the package.
	Close() error
}

// New returns a new Router instance.
func New(cfg Config) (Router, error) {
	// Check if the configuration is correct.
	switch {
	case cfg.Logger == nil:
		return nil, errors.New("logger is required")
	case cfg.Database == nil:
		return nil, errors.New("database is required")
	case cfg.Storage == nil:
		return nil, errors.New("object storage is required")
	case cfg.MaxUploadSize <= 0:
		return nil, errors.New("max upload size must be positive")
	case cfg.StaleFileExpiration <= 0:
		return nil, errors.New("stale file expiration must be positive")
	}

	cleanupContext, cleanupCancel := context.WithCancel(context.Background())
	rt := &_router{
		baseLogger:          cfg.Logger,
		db:                  cfg.Database,
		storage:             cfg.Storage,
		maxUploadSize:       cfg.MaxUploadSize,
		staleFileExpiration: cfg.StaleFileExpiration,
		cleanupCancel:       cleanupCancel,
	}

	// Create a new router where we will register HTTP endpoints. The server
	// will pass requests to this router to be handled. Middleware installed
	// with Use runs on every request, in the order it is added.
	router := chi.NewRouter()
	router.Use(
		middleware.RequestID,   // generates a request ID and stores it in the request context
		rt.contextMiddleware,   // builds the request-specific context and logger
		rt.recovererMiddleware, // logs panics through the request logger and replies with HTTP 500
	)
	rt.router = router

	// Delete uploaded files that are never used (for example, because the user
	// closed the browser before sending the message).
	go rt.staleFilesCleanup(cleanupContext)

	return rt, nil
}

type _router struct {
	router *chi.Mux

	// baseLogger is a logger for non-requests contexts, like goroutines or
	// background tasks not started by a request. Use context logger if available
	// (e.g., in requests) instead of this logger.
	baseLogger logrus.FieldLogger

	db database.AppDatabase

	storage objectstorage.ObjectStorage

	maxUploadSize       int64
	staleFileExpiration time.Duration

	// cleanupCancel stops the stale files cleanup goroutine.
	cleanupCancel context.CancelFunc
}

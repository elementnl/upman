package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
	"upman/config"
	"upman/store"
)

type Server struct {
	server                  *http.Server
	handler                 *Handler
	mux http.Handler
	logger                  *slog.Logger
	auth                    string
	publicPage              bool
}

func New(cfg config.Server, st store.Store, checks []config.Check, version string, logger *slog.Logger) *Server {
	handler := NewHandler(st, checks, version)

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	s := &Server{
		handler:    handler,
		logger:     logger,
		auth:       cfg.Auth,
		publicPage: cfg.PublicPage,
		server: &http.Server{
			Addr:         addr,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}

	s.setupRoutes()
	s.server.Handler = s.mux

	return s
}

func (s *Server) Start() error {
	s.logger.Info("starting http server", "addr", s.server.Addr)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down http server")
	return s.server.Shutdown(ctx)
}

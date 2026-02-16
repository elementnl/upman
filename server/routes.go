package server

import (
	"net/http"
	"upman/web"
)

func (s *Server) setupRoutes() {
	router := http.NewServeMux()

	router.HandleFunc("GET /health", s.handler.handleHealth)
	router.HandleFunc("GET /api/status", s.handler.handleStatus)
	router.HandleFunc("GET /api/checks/{name}", s.handler.handleCheckDetail)
	router.HandleFunc("GET /api/incidents", s.handler.handleIncidents)

	router.Handle("GET /", http.FileServer(http.FS(web.Assets)))

	var handler http.Handler = router
	handler = authMiddleware(s.auth, s.publicPage, handler)
	handler = loggingMiddleware(s.logger, handler)

	s.mux = handler
}

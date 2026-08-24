package httptransport

import (
	"github.com/wyw14/cry-093/internal/application"
	"github.com/wyw14/cry-093/internal/middleware"
	"net/http"
	"strings"
)

type Server struct {
	App application.Service
	Mux *http.ServeMux
}

func New(app application.Service) *Server {
	s := &Server{App: app, Mux: http.NewServeMux()}
	s.routes()
	return s
}
func (s *Server) Handler() http.Handler {
	var h http.Handler = s.Mux
	h = middleware.RequestID(h)
	h = middleware.Security(h)
	h = middleware.Recover(h)
	return h
}
func (s *Server) routes() {
	s.Mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	s.Mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ready"}) })
	s.Mux.HandleFunc("/api/v1/offers", s.handleOffers)
	s.Mux.HandleFunc("/api/v1/tasks", s.handleTasks)
	s.Mux.HandleFunc("/api/v1/matches", s.handleMatches)
	s.Mux.HandleFunc("/api/v1/invitations/accept", s.handleAccept)
	s.Mux.HandleFunc("/api/v1/tasks/cancel", s.handleCancel)
}
func pathID(path, prefix string) string { return strings.TrimPrefix(path, prefix) }

package httptransport

import (
	"encoding/json"
	"github.com/wyw14/cry-093/internal/domain/skills"
	"github.com/wyw14/cry-093/internal/middleware"
	"net/http"
	"strconv"
	"time"
)

type offerRequest struct {
	OwnerID     string    `json:"owner_id"`
	Skill       string    `json:"skill"`
	Description string    `json:"description"`
	RadiusKm    int       `json:"radius_km"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
}

func (s *Server) handleOffers(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, http.ErrNotSupported, middleware.GetRequestID(r.Context()))
		return
	}
	var req offerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, err, middleware.GetRequestID(r.Context()))
		return
	}
	o, err := s.App.PublishOffer(r.Context(), req.OwnerID, req.Skill, req.Description, req.RadiusKm, []skills.Slot{{Start: req.Start, End: req.End}})
	if err != nil {
		writeError(w, 400, err, middleware.GetRequestID(r.Context()))
		return
	}
	writeJSON(w, 201, o)
}

type taskRequest struct {
	RequesterID string    `json:"requester_id"`
	Skill       string    `json:"skill"`
	Description string    `json:"description"`
	Address     string    `json:"address"`
	Start       time.Time `json:"start"`
	DurationMin int       `json:"duration_min"`
	DistanceKm  int       `json:"distance_km"`
	Urgency     int       `json:"urgency"`
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, http.ErrNotSupported, middleware.GetRequestID(r.Context()))
		return
	}
	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, err, middleware.GetRequestID(r.Context()))
		return
	}
	t, err := s.App.CreateTask(r.Context(), req.RequesterID, req.Skill, req.Description, req.Address, req.Start, req.DurationMin, req.DistanceKm, req.Urgency)
	if err != nil {
		writeError(w, 400, err, middleware.GetRequestID(r.Context()))
		return
	}
	writeJSON(w, 201, t)
}
func (s *Server) handleMatches(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("task_id")
	if id == "" {
		writeError(w, 400, http.ErrMissingFile, middleware.GetRequestID(r.Context()))
		return
	}
	matches, err := s.App.Match(r.Context(), id)
	if err != nil {
		writeError(w, 404, err, middleware.GetRequestID(r.Context()))
		return
	}
	writeJSON(w, 200, map[string]any{"items": matches, "page": 1, "limit": len(matches)})
}
func (s *Server) handleAccept(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, http.ErrNotSupported, middleware.GetRequestID(r.Context()))
		return
	}
	id := r.URL.Query().Get("id")
	if err := s.App.Accept(r.Context(), id); err != nil {
		writeError(w, 409, err, middleware.GetRequestID(r.Context()))
		return
	}
	writeJSON(w, 200, map[string]string{"status": "scheduled"})
}
func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	actor := r.Header.Get("X-Actor-ID")
	if id == "" || actor == "" {
		writeError(w, 400, http.ErrMissingFile, middleware.GetRequestID(r.Context()))
		return
	}
	if err := s.App.CancelTask(r.Context(), id, actor); err != nil {
		writeError(w, 409, err, middleware.GetRequestID(r.Context()))
		return
	}
	writeJSON(w, 200, map[string]string{"status": "cancelled", "task_id": id, "version": strconv.Itoa(1)})
}

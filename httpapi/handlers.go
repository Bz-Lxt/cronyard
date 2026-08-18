package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Bz-Lxt/cronyard/engine"
	"github.com/Bz-Lxt/cronyard/types"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func statusOf(err error) int {
	switch {
	case err == nil:
		return 200
	case err == types.ErrInvalid:
		return 400
	case err == types.ErrNotFound:
		return 404
	case err == types.ErrPaused, err == types.ErrConflict, err == types.ErrNotDue:
		return 409
	case err == types.ErrCanceled:
		return 499
	default:
		return 500
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.relay.Stats())
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.relay.Events())
}

func (s *Server) handleJobs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		jobs, err := s.relay.ListJobs(r.Context())
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, jobs)
	case http.MethodPost:
		var in engine.AddInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil && err != io.EOF {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		job, err := s.relay.Add(r.Context(), in)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, job)
	default:
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handleRuns(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	runs, err := s.relay.ListRuns(r.Context(), limit)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, runs)
}

func (s *Server) handleErrors(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	runs, err := s.relay.RecentFailures(r.Context(), limit)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, runs)
}

func (s *Server) handleTick(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	nowStr := r.URL.Query().Get("now")
	now := parseStampQuery(nowStr)
	res, err := s.relay.Tick(r.Context(), now)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, res)
}

// handleJobPrefix dispatches /v1/jobs/{id}, /v1/jobs/{id}/pause,
// /v1/jobs/{id}/resume, and /v1/jobs/{id}/history.
func (s *Server) handleJobPrefix(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/jobs/")
	if rest == "" {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	parts := strings.SplitN(rest, "/", 2)
	id := parts[0]
	if len(parts) == 1 {
		j, err := s.relay.GetJob(r.Context(), id)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, j)
		return
	}
	suffix := parts[1]
	switch {
	case suffix == "pause" && r.Method == http.MethodPost:
		j, err := s.relay.Pause(r.Context(), id)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, j)
	case suffix == "resume" && r.Method == http.MethodPost:
		j, err := s.relay.Resume(r.Context(), id)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, j)
	case suffix == "history" && r.Method == http.MethodGet:
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		hist, err := s.relay.History(r.Context(), id, limit)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, hist)
	default:
		writeJSON(w, 404, map[string]string{"error": "not found"})
	}
}

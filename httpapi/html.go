package httpapi

import (
	"net/http"
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/web"
)

// handleIndex serves the embedded ops page at "/".
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	body, err := web.IndexHTML()
	if err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("ops page unavailable"))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(body)
}

// parseStampQuery turns an optional "YYYY-MM-DD HH:MM:SS" query value into
// a time, defaulting to the relay's clock now.
func parseStampQuery(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := clock.Parse(s)
	if err != nil {
		return time.Time{}
	}
	return t
}

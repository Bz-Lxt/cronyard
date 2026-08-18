package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/Bz-Lxt/cronyard/engine"
)

// Server is the HTTP front-end over the relay. It exposes a JSON API and
// serves the embedded ops page at "/".
type Server struct {
	relay *engine.Relay
	addr  string
	http  *http.Server
}

// New builds a server bound to addr over the supplied relay.
func New(r *engine.Relay, addr string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	s := &Server{relay: r, addr: addr}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/jobs", s.handleJobs)
	mux.HandleFunc("/v1/jobs/", s.handleJobPrefix)
	mux.HandleFunc("/v1/tick", s.handleTick)
	mux.HandleFunc("/v1/runs", s.handleRuns)
	mux.HandleFunc("/v1/errors", s.handleErrors)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/v1/events", s.handleEvents)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

// ListenAndServe starts the HTTP listener.
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown stops the listener gracefully.
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Addr returns the configured listen address.
func (s *Server) Addr() string { return s.addr }

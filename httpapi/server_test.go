package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Bz-Lxt/cronyard/clock"
	"github.com/Bz-Lxt/cronyard/config"
	"github.com/Bz-Lxt/cronyard/engine"
)

func newServer(t *testing.T, clk clock.Clock) (*Server, *engine.Relay) {
	t.Helper()
	dir := t.TempDir()
	r, err := engine.OpenWithClock(config.Config{Dir: dir, Addr: ":0"}, clk)
	if err != nil {
		t.Fatal(err)
	}
	return New(r, ":0"), r
}

func TestHealthEndpoint(t *testing.T) {
	srv, r := newServer(t, clock.NewStep(time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone()), 0))
	defer r.Close()
	rec := httptest.NewRecorder()
	srv.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != 200 {
		t.Fatalf("want 200 got %d", rec.Code)
	}
	var m map[string]string
	_ = json.NewDecoder(rec.Body).Decode(&m)
	if m["status"] != "ok" {
		t.Fatalf("health body: %v", m)
	}
}

func TestIndexServesOpsPage(t *testing.T) {
	srv, r := newServer(t, clock.NewStep(time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone()), 0))
	defer r.Close()
	rec := httptest.NewRecorder()
	srv.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 200 {
		t.Fatalf("want 200 got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("content type: %s", ct)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("cronyard")) {
		t.Fatalf("ops page missing title")
	}
}

func TestJobsAddAndTickFlow(t *testing.T) {
	clk := clock.NewStep(time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone()), 0)
	srv, r := newServer(t, clk)
	defer r.Close()

	body, _ := json.Marshal(map[string]string{"name": "e", "expr": "@every 5s", "command": "noop"})
	rec := httptest.NewRecorder()
	srv.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/jobs", bytes.NewReader(body)))
	if rec.Code != 201 {
		t.Fatalf("add: want 201 got %d %s", rec.Code, rec.Body.String())
	}
	var job map[string]string
	_ = json.NewDecoder(rec.Body).Decode(&job)

	clk.Advance(5 * time.Second)
	rec = httptest.NewRecorder()
	srv.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/tick", nil))
	if rec.Code != 200 {
		t.Fatalf("tick: want 200 got %d %s", rec.Code, rec.Body.String())
	}
	var tickRes map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&tickRes)
	if got := tickRes["fired"].(float64); got != 1 {
		t.Fatalf("want 1 fired got %v", got)
	}

	// Pause then tick must not fire.
	rec = httptest.NewRecorder()
	srv.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/jobs/"+job["id"]+"/pause", nil))
	if rec.Code != 200 {
		t.Fatalf("pause: want 200 got %d", rec.Code)
	}
	clk.Advance(5 * time.Second)
	rec = httptest.NewRecorder()
	srv.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/tick", nil))
	var tr map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&tr)
	if got := tr["fired"].(float64); got != 0 {
		t.Fatalf("paused tick should not fire, got %v", got)
	}

	// History endpoint returns the single run.
	rec = httptest.NewRecorder()
	srv.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/jobs/"+job["id"]+"/history", nil))
	if rec.Code != 200 {
		t.Fatalf("history: want 200 got %d", rec.Code)
	}
}

func TestStatsEndpoint(t *testing.T) {
	clk := clock.NewStep(time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone()), 0)
	srv, r := newServer(t, clk)
	defer r.Close()
	rec := httptest.NewRecorder()
	srv.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/stats", nil))
	if rec.Code != 200 {
		t.Fatalf("want 200 got %d", rec.Code)
	}
}

func TestInvalidJobRejected(t *testing.T) {
	srv, r := newServer(t, clock.NewStep(time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone()), 0))
	defer r.Close()
	body, _ := json.Marshal(map[string]string{"name": "e", "expr": "not a cron"})
	rec := httptest.NewRecorder()
	srv.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/jobs", bytes.NewReader(body)))
	if rec.Code != 400 {
		t.Fatalf("want 400 got %d", rec.Code)
	}
}

func TestContextCancelPropagates(t *testing.T) {
	clk := clock.NewStep(time.Date(2026, 8, 19, 9, 0, 0, 0, clock.Zone()), 0)
	srv, r := newServer(t, clk)
	defer r.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/tick", nil).WithContext(ctx)
	srv.http.Handler.ServeHTTP(rec, req)
	if rec.Code != 499 {
		t.Fatalf("want 499 got %d", rec.Code)
	}
}

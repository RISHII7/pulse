// Package server is the HTTP server every Pulse service runs: health checks,
// timeouts and a graceful shutdown.
package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// A Check returns an error when something the service depends on can't serve.
type Check func(ctx context.Context) error

// Server serves a service's routes, plus /healthz and /readyz.
type Server struct {
	log    *slog.Logger
	mux    *http.ServeMux
	checks map[string]Check
}

// New returns a server that already answers /healthz and /readyz.
func New(log *slog.Logger) *Server {
	s := &Server{log: log, mux: http.NewServeMux(), checks: map[string]Check{}}
	s.mux.HandleFunc("GET /healthz", s.healthz)
	s.mux.HandleFunc("GET /readyz", s.readyz)
	return s
}

// healthz says the process is alive. It checks nothing else, on purpose.
func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// readyz runs every check. It answers 503, and says what's down, when one fails.
func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	status, res := http.StatusOK, make(map[string]string, len(s.checks))
	for name, check := range s.checks {
		res[name] = "ok"
		if err := check(ctx); err != nil {
			s.log.WarnContext(ctx, "not ready", "check", name, "err", err)
			status, res[name] = http.StatusServiceUnavailable, "down"
		}
	}
	writeJSON(w, status, res)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Handle adds a route. The pattern is net/http's, like "GET /v1/users/{id}".
func (s *Server) Handle(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

// AddCheck makes /readyz depend on check. Call it before Run.
func (s *Server) AddCheck(name string, check Check) {
	s.checks[name] = check
}

// ServeHTTP makes the server a handler itself, so a test can call it without a network.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

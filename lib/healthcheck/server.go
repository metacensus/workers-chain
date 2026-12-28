package healthcheck

import (
	"context"
	"net/http"
	"time"

	"go.temporal.io/sdk/client"
)

const (
	HealthCheckRoute = "/health"
	ReadyCheckRoute  = "/ready"

	// checkTimeout bounds the Temporal health call a probe triggers.
	checkTimeout = 5 * time.Second
	// readHeaderTimeout bounds how long a client may take to send its headers.
	readHeaderTimeout = 5 * time.Second
)

type Server struct {
	temporalClient client.Client
}

func NewServer(c client.Client) *Server {
	return &Server{
		temporalClient: c,
	}
}

func (s *Server) Handler(w http.ResponseWriter, r *http.Request) {
	// Check Temporal connection, under the probe's own context
	ctx, cancel := context.WithTimeout(r.Context(), checkTimeout)
	defer cancel()
	_, err := s.temporalClient.CheckHealth(ctx, &client.CheckHealthRequest{})
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Server) Run(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc(HealthCheckRoute, s.Handler)
	mux.HandleFunc(ReadyCheckRoute, s.Handler)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: readHeaderTimeout}
	return srv.ListenAndServe()
}

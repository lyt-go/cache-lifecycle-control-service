package handler

import (
	"net/http"
	"strconv"

	"cachesvc/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.statsOverview)
	mux.HandleFunc("GET /api/stats/top-keys", s.statsTopKeys)
	mux.HandleFunc("GET /api/stats/namespace-entries", s.statsNamespaceEntries)
}

func (s *Server) statsOverview(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.Overview())
}

func (s *Server) statsTopKeys(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	httpx.OK(w, s.svc.TopKeys(limit))
}

func (s *Server) statsNamespaceEntries(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.NamespaceEntryCounts())
}

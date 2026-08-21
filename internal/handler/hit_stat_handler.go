package handler

import (
	"net/http"

	"cachesvc/internal/model"
	"cachesvc/pkg/httpx"
)

func (s *Server) registerHitStatRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/hit-stats", s.listHitStats)
}

func (s *Server) listHitStats(w http.ResponseWriter, r *http.Request) {
	filter := model.HitStatFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Date:        r.URL.Query().Get("date"),
	}
	httpx.OK(w, s.svc.ListHitStats(filter))
}

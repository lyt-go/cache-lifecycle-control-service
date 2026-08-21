package handler

import (
	"net/http"

	"cachesvc/internal/model"
	"cachesvc/pkg/httpx"
)

func (s *Server) registerEvictionRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/eviction-records", s.listEvictionRecords)
}

func (s *Server) listEvictionRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.EvictionRecordFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Reason:      r.URL.Query().Get("reason"),
	}
	items, total, err := s.svc.ListEvictionRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

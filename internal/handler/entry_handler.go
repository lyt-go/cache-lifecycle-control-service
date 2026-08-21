package handler

import (
	"net/http"

	"cachesvc/internal/model"
	"cachesvc/pkg/httpx"
)

func (s *Server) registerEntryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/namespaces/{id}/entries/{key}", s.getEntry)
	mux.HandleFunc("PUT /api/namespaces/{id}/entries/{key}", s.setEntry)
	mux.HandleFunc("DELETE /api/namespaces/{id}/entries/{key}", s.deleteEntry)
	mux.HandleFunc("GET /api/entries", s.listEntries)
	mux.HandleFunc("POST /api/namespaces/{id}/entries/batch-delete-expired", s.batchDeleteExpired)
}

type setEntryRequest struct {
	Value string `json:"value"`
	TTL   int    `json:"ttl"`
}

func (s *Server) getEntry(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.Get(r.PathValue("id"), r.PathValue("key"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) setEntry(w http.ResponseWriter, r *http.Request) {
	var req setEntryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.Set(r.PathValue("id"), r.PathValue("key"), req.Value, req.TTL)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) deleteEntry(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.Delete(r.PathValue("id"), r.PathValue("key")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) listEntries(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.EntryFilter{
		NamespaceID: r.URL.Query().Get("namespace_id"),
		Key:         r.URL.Query().Get("key"),
	}
	items, total, err := s.svc.ListEntries(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) batchDeleteExpired(w http.ResponseWriter, r *http.Request) {
	deleted, err := s.svc.BatchDeleteExpired(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"deleted": deleted})
}

package handler

import (
	"net/http"

	"cachesvc/internal/model"
	"cachesvc/pkg/httpx"
)

func (s *Server) registerNamespaceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/namespaces", s.createNamespace)
	mux.HandleFunc("GET /api/namespaces", s.listNamespaces)
	mux.HandleFunc("GET /api/namespaces/{id}", s.getNamespace)
	mux.HandleFunc("PUT /api/namespaces/{id}", s.updateNamespace)
	mux.HandleFunc("DELETE /api/namespaces/{id}", s.deleteNamespace)
	mux.HandleFunc("POST /api/namespaces/{id}/disable", s.disableNamespace)
}

type createNamespaceRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	MaxEntries  int    `json:"max_entries"`
}

func (s *Server) createNamespace(w http.ResponseWriter, r *http.Request) {
	var req createNamespaceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.CreateNamespace(model.Namespace{
		Name:        req.Name,
		Description: req.Description,
		MaxEntries:  req.MaxEntries,
		Status:      model.NamespaceStatusActive,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, n)
}

func (s *Server) listNamespaces(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.NamespaceFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListNamespaces(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getNamespace(w http.ResponseWriter, r *http.Request) {
	n, err := s.svc.GetNamespace(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

func (s *Server) updateNamespace(w http.ResponseWriter, r *http.Request) {
	var req createNamespaceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.UpdateNamespace(r.PathValue("id"), model.Namespace{
		Name:        req.Name,
		Description: req.Description,
		MaxEntries:  req.MaxEntries,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, n)
}

func (s *Server) deleteNamespace(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteNamespace(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) disableNamespace(w http.ResponseWriter, r *http.Request) {
	n, cleared, err := s.svc.DisableNamespace(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"namespace": n, "cleared": cleared})
}

package handler

import (
	"net/http"

	"cachesvc/internal/model"
	"cachesvc/pkg/httpx"
)

func (s *Server) registerClientRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/clients", s.createClient)
	mux.HandleFunc("GET /api/clients", s.listClients)
	mux.HandleFunc("GET /api/clients/{id}", s.getClient)
	mux.HandleFunc("PUT /api/clients/{id}", s.updateClient)
	mux.HandleFunc("DELETE /api/clients/{id}", s.deleteClient)
}

type createClientRequest struct {
	Name   string `json:"name"`
	APIKey string `json:"api_key"`
	Status string `json:"status"`
}

func (s *Server) createClient(w http.ResponseWriter, r *http.Request) {
	var req createClientRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateClient(model.Client{
		Name:   req.Name,
		APIKey: req.APIKey,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listClients(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ClientFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListClients(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getClient(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.GetClient(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) updateClient(w http.ResponseWriter, r *http.Request) {
	var req createClientRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateClient(r.PathValue("id"), model.Client{
		Name:   req.Name,
		APIKey: req.APIKey,
		Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteClient(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteClient(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

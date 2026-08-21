package handler

import (
	"net/http"

	"cachesvc/internal/model"
	"cachesvc/pkg/httpx"
)

func (s *Server) registerTTLPolicyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/ttl-policies", s.createTTLPolicy)
	mux.HandleFunc("GET /api/ttl-policies", s.listTTLPolicies)
	mux.HandleFunc("GET /api/ttl-policies/{id}", s.getTTLPolicy)
	mux.HandleFunc("PUT /api/ttl-policies/{id}", s.updateTTLPolicy)
	mux.HandleFunc("DELETE /api/ttl-policies/{id}", s.deleteTTLPolicy)
}

type createTTLPolicyRequest struct {
	NamespaceID string `json:"namespace_id"`
	Name        string `json:"name"`
	DefaultTTL  int    `json:"default_ttl"`
	MaxTTL      int    `json:"max_ttl"`
}

func (s *Server) createTTLPolicy(w http.ResponseWriter, r *http.Request) {
	var req createTTLPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreateTTLPolicy(model.TTLPolicy{
		NamespaceID: req.NamespaceID,
		Name:        req.Name,
		DefaultTTL:  req.DefaultTTL,
		MaxTTL:      req.MaxTTL,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listTTLPolicies(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.ListTTLPolicies(r.URL.Query().Get("namespace_id")))
}

func (s *Server) getTTLPolicy(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetTTLPolicy(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updateTTLPolicy(w http.ResponseWriter, r *http.Request) {
	var req createTTLPolicyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdateTTLPolicy(r.PathValue("id"), model.TTLPolicy{
		Name:       req.Name,
		DefaultTTL: req.DefaultTTL,
		MaxTTL:     req.MaxTTL,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deleteTTLPolicy(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteTTLPolicy(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

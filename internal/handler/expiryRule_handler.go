package handler

import (
	"net/http"

	"clipboard/internal/model"
	"clipboard/pkg/httpx"
)


func (s *Server) registerExpiryRuleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/expiry-rules", s.createExpiryRule)
	mux.HandleFunc("GET /api/expiry-rules", s.listExpiryRule)
	mux.HandleFunc("GET /api/expiry-rules/{id}", s.getExpiryRule)
	mux.HandleFunc("PUT /api/expiry-rules/{id}", s.updateExpiryRule)
	mux.HandleFunc("DELETE /api/expiry-rules/{id}", s.deleteExpiryRule)
	mux.HandleFunc("POST /api/expiry-rules/{id}/transition", s.transitionExpiryRule)
}

type expiryRuleRequest struct {
	Name string `json:"name"`
	Days int `json:"days"`
	MaxSize int `json:"max_size"`
	Kind string `json:"kind"`
}

func (s *Server) createExpiryRule(w http.ResponseWriter, r *http.Request) {
	var req expiryRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateExpiryRule(model.ExpiryRule{Name: req.Name, Days: req.Days, MaxSize: req.MaxSize, Kind: req.Kind})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listExpiryRule(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ExpiryRuleFilter{
		Kind: r.URL.Query().Get("kind"),
		Status: r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListExpiryRules(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getExpiryRule(w http.ResponseWriter, r *http.Request) {
	x, err := s.svc.GetExpiryRule(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) updateExpiryRule(w http.ResponseWriter, r *http.Request) {
	var req expiryRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateExpiryRule(r.PathValue("id"), model.ExpiryRule{Name: req.Name, Days: req.Days, MaxSize: req.MaxSize, Kind: req.Kind})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteExpiryRule(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteExpiryRule(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type expiryRuleTransitionRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionExpiryRule(w http.ResponseWriter, r *http.Request) {
	var req expiryRuleTransitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.TransitionExpiryRule(r.PathValue("id"), req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}
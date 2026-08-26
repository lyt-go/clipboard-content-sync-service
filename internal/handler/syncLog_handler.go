package handler

import (
	"net/http"

	"clipboard/internal/model"
	"clipboard/pkg/httpx"
)


func (s *Server) registerSyncLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/sync-logs", s.createSyncLog)
	mux.HandleFunc("GET /api/sync-logs", s.listSyncLog)
	mux.HandleFunc("GET /api/sync-logs/{id}", s.getSyncLog)
	mux.HandleFunc("PUT /api/sync-logs/{id}", s.updateSyncLog)
	mux.HandleFunc("DELETE /api/sync-logs/{id}", s.deleteSyncLog)
}

type syncLogRequest struct {
	DeviceID string `json:"device_id"`
	EntryCount int `json:"entry_count"`
	ErrorMsg string `json:"error_msg"`
	Action string `json:"action"`
	SyncStatus string `json:"sync_status"`
}

func (s *Server) createSyncLog(w http.ResponseWriter, r *http.Request) {
	var req syncLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.CreateSyncLog(model.SyncLog{DeviceID: req.DeviceID, EntryCount: req.EntryCount, ErrorMsg: req.ErrorMsg, Action: req.Action, SyncStatus: req.SyncStatus})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, x)
}

func (s *Server) listSyncLog(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SyncLogFilter{
		DeviceID: r.URL.Query().Get("device_id"),
		Action: r.URL.Query().Get("action"),
		SyncStatus: r.URL.Query().Get("sync_status"),
	}
	items, total, err := s.svc.ListSyncLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSyncLog(w http.ResponseWriter, r *http.Request) {
	x, err := s.svc.GetSyncLog(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) updateSyncLog(w http.ResponseWriter, r *http.Request) {
	var req syncLogRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	x, err := s.svc.UpdateSyncLog(r.PathValue("id"), model.SyncLog{DeviceID: req.DeviceID, EntryCount: req.EntryCount, ErrorMsg: req.ErrorMsg, Action: req.Action, SyncStatus: req.SyncStatus})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, x)
}

func (s *Server) deleteSyncLog(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteSyncLog(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

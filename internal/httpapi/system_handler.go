package httpapi

import (
	"net/http"

	"task190-toponymalign/internal/model"
)

// handleListDisputes GET /api/disputes?status=
func (s *Server) handleListDisputes(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	list, err := s.app.Dispute.List(status)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"disputes": list})
}

// handleGetDispute GET /api/disputes/{id}
func (s *Server) handleGetDispute(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	dp, err := s.app.Dispute.Get(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dp)
}

// handleResolveDispute POST /api/disputes/{id}/resolve
func (s *Server) handleResolveDispute(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	var req struct {
		Resolution string `json:"resolution"`
		ResolvedBy string `json:"resolved_by"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	dp, candStatus, err := s.app.Dispute.Resolve(id, req.Resolution, req.ResolvedBy)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dispute": dp, "candidate_status": candStatus})
}

// handleStats GET /api/stats
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	acc := newStoreAccessor(s.app)
	stats := map[string]any{}
	stats["entries"], _ = acc.entriesCount()
	stats["places"], _ = acc.placesCount()
	stats["candidates"], _ = acc.candidatesCount()
	stats["disputes"], _ = acc.disputesCount()
	stats["indexes"], _ = acc.indexesCount()
	writeJSON(w, http.StatusOK, map[string]any{"stats": stats})
}

// handleHealth GET /api/health
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

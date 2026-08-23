package httpapi

import (
	"net/http"
	"strconv"

	"task190-toponymalign/internal/model"
)

// createPlaceReq 创建地点请求体。
type createPlaceReq struct {
	Name      string   `json:"name"`
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
	Level     int      `json:"level"`
	UnitKind  string   `json:"unit_kind"`
	Aliases   []string `json:"aliases"`
}

// handleCreatePlace POST /api/places
func (s *Server) handleCreatePlace(w http.ResponseWriter, r *http.Request) {
	var req createPlaceReq
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	pl, err := s.app.Directory.CreatePlace(req.Name, req.Latitude, req.Longitude, req.Level, req.UnitKind, req.Aliases)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, pl)
}

// handleListPlaces GET /api/places?status=&limit=
func (s *Server) handleListPlaces(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	limit := parseInt(r.URL.Query().Get("limit"), 100)
	list, err := s.app.Directory.List(status, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"places": list})
}

// handleGetPlace GET /api/places/{id}
func (s *Server) handleGetPlace(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	detail, err := s.app.Directory.GetDetail(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// handleAddAlias POST /api/places/{id}/aliases
func (s *Server) handleAddAlias(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	var req struct {
		Alias string `json:"alias"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	if err := s.app.Directory.AddAlias(id, req.Alias); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleAddPlaceAdjacency POST /api/places/{id}/adjacencies
func (s *Server) handleAddPlaceAdjacency(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	var req struct {
		NeighborID string `json:"neighbor_id"`
		Direction  string `json:"direction"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	if err := s.app.Directory.AddAdjacency(id, req.NeighborID, req.Direction); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

// handleMergePlace POST /api/places/{id}/merge
func (s *Server) handleMergePlace(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	var req struct {
		IntoID string `json:"into_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	if err := s.app.Directory.MergePlace(id, req.IntoID); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleRetirePlace POST /api/places/{id}/retire
func (s *Server) handleRetirePlace(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.app.Directory.RetirePlace(id); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// parseInt 解析整数，失败返回默认值。
func parseInt(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

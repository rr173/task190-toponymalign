package httpapi

import (
	"net/http"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/model"
)

// importEntryReq 导入条目请求体。
type importEntryReq struct {
	RawName     string                     `json:"raw_name"`
	MapSource   string                     `json:"map_source"`
	GridCell    string                     `json:"grid_cell"`
	EraLabel    string                     `json:"era_label"`
	Transcripts []string                   `json:"transcripts"`
	AdminLevels []mapentry.AdminLevelInput `json:"admin_levels"`
	Clues       []mapentry.ClueInput       `json:"clues"`
}

// handleImportEntry POST /api/map-entries
func (s *Server) handleImportEntry(w http.ResponseWriter, r *http.Request) {
	var req importEntryReq
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	in := mapentry.ImportInput{
		RawName:     req.RawName,
		MapSource:   req.MapSource,
		GridCell:    req.GridCell,
		EraLabel:    req.EraLabel,
		Transcripts: req.Transcripts,
		AdminLevels: req.AdminLevels,
		Clues:       req.Clues,
	}
	e, exists, err := s.app.Entries.ImportEntryFull(in)
	if err != nil {
		writeErr(w, err)
		return
	}
	status := http.StatusCreated
	response := map[string]any{"entry": e, "duplicate": exists}
	if exists {
		status = http.StatusOK
		if detail, detailErr := s.app.Entries.GetDetail(e.ID); detailErr == nil {
			response["detail"] = detail
		}
	}
	writeJSON(w, status, response)
}

// handleListEntries GET /api/map-entries?status=&limit=
func (s *Server) handleListEntries(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	limit := parseInt(r.URL.Query().Get("limit"), 100)
	list, err := s.app.Entries.List(status, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": list})
}

// handleGetEntry GET /api/map-entries/{id}
func (s *Server) handleGetEntry(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	detail, err := s.app.Entries.GetDetail(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// handleAddTranscript POST /api/map-entries/{id}/transcripts
func (s *Server) handleAddTranscript(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	var req struct {
		Transcript string `json:"transcript"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	if err := s.app.Entries.AddTranscript(id, req.Transcript); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleAddAdminLevel POST /api/map-entries/{id}/admin-levels
func (s *Server) handleAddAdminLevel(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	var req struct {
		Level    int    `json:"level"`
		UnitName string `json:"unit_name"`
		UnitKind string `json:"unit_kind"`
		EraLabel string `json:"era_label"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	lv := model.AdminLevel{Level: req.Level, UnitName: req.UnitName, UnitKind: req.UnitKind, EraLabel: req.EraLabel}
	if err := s.app.Entries.AddAdminLevel(id, lv); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

// handleAddClue POST /api/map-entries/{id}/clues
func (s *Server) handleAddClue(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	var req struct {
		Neighbor  string `json:"neighbor"`
		Direction string `json:"direction"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	clue := model.AdjacencyClue{Neighbor: req.Neighbor, Direction: req.Direction}
	if err := s.app.Entries.AddClue(id, clue); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

// handleGenerateCandidates POST /api/map-entries/{id}/generate
func (s *Server) handleGenerateCandidates(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	cands, err := s.app.Candidate.GenerateForEntry(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"candidates": cands, "count": len(cands)})
}

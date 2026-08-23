package httpapi

import (
	"net/http"

	"task190-toponymalign/internal/model"
)

// handleListCandidates GET /api/candidates?entry_id=&place_id=
func (s *Server) handleListCandidates(w http.ResponseWriter, r *http.Request) {
	entryID := r.URL.Query().Get("entry_id")
	placeID := r.URL.Query().Get("place_id")
	if entryID != "" && placeID == "" {
		list, err := s.candStore().ListCandidatesByEntry(entryID)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"candidates": list})
		return
	}
	if placeID != "" && entryID == "" {
		list, err := s.candStore().ListCandidatesByPlace(placeID)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"candidates": list})
		return
	}
	writeErr(w, model.Invalidf("必须提供 entry_id 或 place_id 之一"))
}

// handleGetCandidate GET /api/candidates/{id}
func (s *Server) handleGetCandidate(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	cd, err := s.candStore().GetCandidate(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cd)
}

// handleReview POST /api/candidates/{id}/review
func (s *Server) handleReview(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	var req struct {
		Reviewer string `json:"reviewer"`
		Verdict  string `json:"verdict"`
		Note     string `json:"note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	if req.Reviewer == "" {
		writeErr(w, model.Invalidf("复核人不能为空"))
		return
	}
	cd, dispute, err := s.app.Review(id, req.Reviewer, req.Verdict, req.Note)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"candidate": cd,
		"dispute":   dispute,
	})
}

// handleEvidence GET /api/candidates/{id}/evidence
func (s *Server) handleEvidence(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	bundle, err := s.app.Evidence.GatherForCandidate(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bundle)
}

// candStore 返回候选仓库。
func (s *Server) candStore() *storeAccessor {
	return newStoreAccessor(s.app)
}

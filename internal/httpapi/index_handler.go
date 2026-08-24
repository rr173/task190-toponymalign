package httpapi

import (
	"net/http"
	"strconv"

	"task190-toponymalign/internal/model"
)

// handleCreateIndex POST /api/indexes
func (s *Server) handleCreateIndex(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title        string `json:"title"`
		DirectoryEra string `json:"directory_era"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, model.Invalidf("请求体解析失败: %v", err))
		return
	}
	idx, err := s.app.Index.CreateDraft(req.Title, req.DirectoryEra)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, idx)
}

// handleListIndexes GET /api/indexes
func (s *Server) handleListIndexes(w http.ResponseWriter, r *http.Request) {
	list, err := s.app.Index.List()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"indexes": list})
}

// handleGetIndex GET /api/indexes/{id}
func (s *Server) handleGetIndex(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	idx, entries, err := s.app.Index.Get(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"index": idx, "entries": entries, "count": len(entries)})
}

// handlePublishIndex POST /api/indexes/{id}/publish
func (s *Server) handlePublishIndex(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	// 发布前先冻结当前已接受候选为快照；已发布索引禁止重复发布，快照亦冻结。
	idx, _, err := s.app.Index.Get(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if idx.Status == model.IndexPublished {
		writeErr(w, model.Publishedf("索引 %s 已发布，重复发布被拒绝", id))
		return
	}
	if _, err := s.app.Index.SnapshotFromAccepted(id); err != nil {
		writeErr(w, err)
		return
	}
	idx, err = s.app.Index.Publish(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, idx)
}

// handleReviseIndex POST /api/indexes/{id}/revise
func (s *Server) handleReviseIndex(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	var req struct {
		Title string `json:"title"`
	}
	_ = decodeJSON(r, &req)
	idx, err := s.app.Index.Revise(id, req.Title)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, idx)
}

// handleIndexDiff GET /api/indexes/{id}/diff?from=
func (s *Server) handleIndexDiff(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	to, _, err := s.app.Index.Get(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	from := r.URL.Query().Get("from")
	if from == "" {
		// 默认与上一个版本比较
		from = strconv.Itoa(to.Version - 1)
	}
	fromV, err := strconv.Atoi(from)
	if err != nil {
		writeErr(w, model.Invalidf("from 必须是整数版本号"))
		return
	}
	diff, err := s.app.Index.Diff(fromV, to.Version)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, diff)
}

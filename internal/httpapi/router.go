// Package httpapi 提供 HTTP 接口层，路由统一 /api 前缀。
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/service"
)

// Server 持有业务编排与路由。
type Server struct {
	app *service.App
	mux *http.ServeMux
}

// NewServer 构造 HTTP 服务并注册全部路由。
func NewServer(app *service.App) *Server {
	s := &Server{app: app, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler 返回 HTTP 处理器。
func (s *Server) Handler() http.Handler {
	return s.mux
}

// routes 注册全部 API。
func (s *Server) routes() {
	// 地图条目
	s.mux.HandleFunc("POST /api/map-entries", s.handleImportEntry)
	s.mux.HandleFunc("GET /api/map-entries", s.handleListEntries)
	s.mux.HandleFunc("GET /api/map-entries/{id}", s.handleGetEntry)
	s.mux.HandleFunc("POST /api/map-entries/{id}/transcripts", s.handleAddTranscript)
	s.mux.HandleFunc("POST /api/map-entries/{id}/admin-levels", s.handleAddAdminLevel)
	s.mux.HandleFunc("POST /api/map-entries/{id}/clues", s.handleAddClue)
	s.mux.HandleFunc("POST /api/map-entries/{id}/generate", s.handleGenerateCandidates)

	// 现代地点目录
	s.mux.HandleFunc("POST /api/places", s.handleCreatePlace)
	s.mux.HandleFunc("GET /api/places", s.handleListPlaces)
	s.mux.HandleFunc("GET /api/places/{id}", s.handleGetPlace)
	s.mux.HandleFunc("POST /api/places/{id}/aliases", s.handleAddAlias)
	s.mux.HandleFunc("POST /api/places/{id}/adjacencies", s.handleAddPlaceAdjacency)
	s.mux.HandleFunc("POST /api/places/{id}/merge", s.handleMergePlace)
	s.mux.HandleFunc("POST /api/places/{id}/retire", s.handleRetirePlace)

	// 候选
	s.mux.HandleFunc("GET /api/candidates", s.handleListCandidates)
	s.mux.HandleFunc("GET /api/candidates/{id}", s.handleGetCandidate)
	s.mux.HandleFunc("POST /api/candidates/{id}/review", s.handleReview)
	s.mux.HandleFunc("GET /api/candidates/{id}/evidence", s.handleEvidence)

	// 争议
	s.mux.HandleFunc("GET /api/disputes", s.handleListDisputes)
	s.mux.HandleFunc("GET /api/disputes/{id}", s.handleGetDispute)
	s.mux.HandleFunc("POST /api/disputes/{id}/resolve", s.handleResolveDispute)

	// 索引
	s.mux.HandleFunc("POST /api/indexes", s.handleCreateIndex)
	s.mux.HandleFunc("GET /api/indexes", s.handleListIndexes)
	s.mux.HandleFunc("GET /api/indexes/{id}", s.handleGetIndex)
	s.mux.HandleFunc("POST /api/indexes/{id}/publish", s.handlePublishIndex)
	s.mux.HandleFunc("POST /api/indexes/{id}/revise", s.handleReviseIndex)
	s.mux.HandleFunc("GET /api/indexes/{id}/diff", s.handleIndexDiff)

	// 系统
	s.mux.HandleFunc("GET /api/stats", s.handleStats)
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
}

// writeJSON 统一 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeErr 统一错误响应。
func writeErr(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := err.Error()
	switch {
	case errors.Is(err, model.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, model.ErrInvalidInput), errors.Is(err, model.ErrNoEvidence),
		errors.Is(err, model.ErrCycle), errors.Is(err, model.ErrEraMismatch),
		errors.Is(err, model.ErrUnsatisfied), errors.Is(err, model.ErrInconsistent):
		status = http.StatusBadRequest
	case errors.Is(err, model.ErrConflict), errors.Is(err, model.ErrDuplicate),
		errors.Is(err, model.ErrAlreadyAccepted), errors.Is(err, model.ErrSealed),
		errors.Is(err, model.ErrPublished):
		status = http.StatusConflict
	case errors.Is(err, model.ErrForbidden):
		status = http.StatusForbidden
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

// decodeJSON 解析请求体。
func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// idParam 提取路径参数。
func idParam(r *http.Request, key string) string {
	return strings.TrimSpace(r.PathValue(key))
}

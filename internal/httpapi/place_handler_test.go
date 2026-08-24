package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

// newTestServer 构造基于临时数据库的 HTTP 服务。
func newTestServer(t *testing.T) *Server {
	t.Helper()
	st, err := store.Open(t.TempDir(), "t.db")
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return NewServer(service.NewApp(st))
}

// postPlace 向 /api/places 发起创建地点请求，返回响应状态码与响应体。
func postPlace(t *testing.T, s *Server, body map[string]any) (int, map[string]any) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/places", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	var resp map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	return rec.Code, resp
}

// TestCreatePlaceHTTP_FirstCreated 验证首次创建返回 201。
func TestCreatePlaceHTTP_FirstCreated(t *testing.T) {
	s := newTestServer(t)
	code, resp := postPlace(t, s, map[string]any{
		"name": "沧州市", "latitude": 38.31, "longitude": 116.86,
		"level": 2, "unit_kind": "地级市", "aliases": []string{"沧州"},
	})
	if code != http.StatusCreated {
		t.Fatalf("首次创建应返回 201，实际 %d 响应 %+v", code, resp)
	}
	if resp["id"] == nil || resp["name"] != "沧州市" {
		t.Fatalf("响应应包含已创建地点，实际 %+v", resp)
	}
}

// TestCreatePlaceHTTP_DuplicateConflict 验证重复创建同名地点返回 409 冲突。
func TestCreatePlaceHTTP_DuplicateConflict(t *testing.T) {
	s := newTestServer(t)
	if code, _ := postPlace(t, s, map[string]any{
		"name": "沧州市", "latitude": 38.31, "longitude": 116.86, "level": 2,
	}); code != http.StatusCreated {
		t.Fatalf("首次创建应返回 201，实际 %d", code)
	}
	code, resp := postPlace(t, s, map[string]any{
		"name": "沧州市", "latitude": 38.30, "longitude": 116.85, "level": 3,
	})
	if code != http.StatusConflict {
		t.Fatalf("重复创建应返回 409 冲突，实际 %d 响应 %+v", code, resp)
	}
	if resp["error"] == nil {
		t.Fatalf("冲突响应应携带 error 字段，实际 %+v", resp)
	}
}

// TestCreatePlaceHTTP_DifferentNamesCreated 验证不同名称均可创建。
func TestCreatePlaceHTTP_DifferentNamesCreated(t *testing.T) {
	s := newTestServer(t)
	for _, n := range []string{"沧州市", "南皮县", "长芦镇"} {
		if code, _ := postPlace(t, s, map[string]any{
			"name": n, "latitude": 38.0, "longitude": 116.0, "level": 3,
		}); code != http.StatusCreated {
			t.Fatalf("创建 %s 应返回 201，实际 %d", n, code)
		}
	}
}

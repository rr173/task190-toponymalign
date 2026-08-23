package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task190-toponymalign/internal/httpapi"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

func TestTask190Bug01_IdempotentImportReturnsPersistedAggregate(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h := httpapi.NewServer(service.NewApp(st)).Handler()
	payload := []byte(`{"raw_name":"幂等古城","map_source":"验收图志","grid_cell":"甲二","era_label":"明代","transcripts":["幂等古城"],"admin_levels":[{"level":0,"unit_name":"验收府","unit_kind":"府","era_label":"明代"}],"clues":[{"neighbor":"验收镇","direction":"东"}]}`)
	post := func() (int, map[string]any) {
		req := httptest.NewRequest(http.MethodPost, "/api/map-entries", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		var body map[string]any
		if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
			t.Fatalf("invalid response: %v; body=%s", err, rr.Body.String())
		}
		return rr.Code, body
	}
	code1, first := post()
	code2, second := post()
	if code1 != http.StatusCreated || code2 != http.StatusOK {
		t.Fatalf("unexpected statuses: first=%d second=%d", code1, code2)
	}
	firstEntry := first["entry"].(map[string]any)
	secondEntry := second["entry"].(map[string]any)
	if firstEntry["id"] != secondEntry["id"] || second["duplicate"] != true {
		t.Fatalf("duplicate import did not return the persisted entry: first=%v second=%v", first, second)
	}
	detail, ok := second["detail"].(map[string]any)
	if !ok || len(detail["admin_levels"].([]any)) != 1 || len(detail["adjacency_clues"].([]any)) != 1 {
		t.Fatalf("duplicate response lost persisted evidence: %v", second)
	}
}

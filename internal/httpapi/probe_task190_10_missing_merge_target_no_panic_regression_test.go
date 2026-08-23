package httpapi_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"task190-toponymalign/internal/httpapi"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

func TestTask190Bug10_MissingMergeTargetNoPanic(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil { t.Fatal(err) }
	defer st.Close()
	app := service.NewApp(st)
	from, err := app.Directory.CreatePlace("待合并地点", 38, 116, 2, "市", nil)
	if err != nil { t.Fatal(err) }
	h := httpapi.NewServer(app).Handler()
	req := httptest.NewRequest(http.MethodPost, "/api/places/"+from.ID+"/merge", bytes.NewBufferString(`{"into_id":"missing-place"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound { t.Fatalf("missing merge target: got %d body=%s", rr.Code, rr.Body.String()) }
}

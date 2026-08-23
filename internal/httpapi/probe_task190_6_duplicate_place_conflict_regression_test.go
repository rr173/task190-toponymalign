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

func TestTask190Bug06_DuplicatePlaceIsConflict(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil { t.Fatal(err) }
	defer st.Close()
	h := httpapi.NewServer(service.NewApp(st)).Handler()
	payload := []byte(`{"name":"沧州市","latitude":38.3,"longitude":116.8,"level":2,"unit_kind":"市"}`)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/places", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		want := http.StatusCreated
		if i == 1 { want = http.StatusConflict }
		if rr.Code != want { t.Fatalf("request %d: got status %d, want %d; body=%s", i+1, rr.Code, want, rr.Body.String()) }
	}
}

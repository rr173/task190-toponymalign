package index_test

import (
	"testing"

	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

func TestTask190Bug02_PublishIsSingleUse(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	idx, err := app.Index.CreateDraft("地名索引", "明代")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Index.Publish(idx.ID); err != nil {
		t.Fatalf("first publish failed: %v", err)
	}
	got, err := app.Index.Publish(idx.ID)
	if err == nil && got.Status == "已发布" {
		t.Fatal("a published index must reject a second publish")
	}
}

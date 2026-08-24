package candidate_test

import (
	"testing"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

func TestTask190Bug08_IncrementalGenerationDeduplicates(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	e, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{RawName: "待考古城", MapSource: "县志", Transcripts: []string{"待考古古城"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Directory.CreatePlace("待考古城", 38, 116, 2, "市", nil); err != nil {
		t.Fatal(err)
	}
	first, err := app.Candidate.GenerateForEntry(e.ID)
	if err != nil || len(first) != 1 {
		t.Fatalf("first generation: len=%d err=%v", len(first), err)
	}
	if _, _, err := app.Review(first[0].ID, "reviewer", model.VerdictReject, ""); err != nil {
		t.Fatal(err)
	}
	second, err := app.Candidate.GenerateForEntry(e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 1 {
		t.Fatalf("re-generation duplicated a rejected pair: got %d candidates", len(second))
	}
	var stored int
	if err := st.DB().QueryRow(`SELECT COUNT(1) FROM align_candidates WHERE entry_id=?`, e.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != 1 {
		t.Fatalf("database contains %d candidate rows for one entry/place pair", stored)
	}
}

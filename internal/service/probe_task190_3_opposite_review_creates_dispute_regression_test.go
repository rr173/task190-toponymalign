package service_test

import (
	"testing"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

func TestTask190Bug03_OppositeReviewCreatesOpenDispute(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil { t.Fatal(err) }
	defer st.Close()
	app := service.NewApp(st)
	e, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{RawName: "沧州故城", MapSource: "县志", Transcripts: []string{"沧州旧城"}})
	if err != nil { t.Fatal(err) }
	pl, err := app.Directory.CreatePlace("沧州市", 38.3, 116.8, 2, "市", []string{"沧州旧城"})
	if err != nil { t.Fatal(err) }
	cands, err := app.Candidate.GenerateForEntry(e.ID)
	if err != nil || len(cands) == 0 { t.Fatalf("generate: %v", err) }
	var target string
	for _, c := range cands { if c.PlaceID == pl.ID { target = c.ID } }
	if target == "" { t.Fatal("target candidate missing") }
	if _, _, err := app.Review(target, "reviewer-1", model.VerdictReject, ""); err != nil { t.Fatal(err) }
	_, dp, err := app.Review(target, "reviewer-2", model.VerdictAccept, "evidence")
	if err != nil { t.Fatal(err) }
	if dp == nil || dp.Status != model.DisputeOpen { t.Fatalf("expected open dispute, got %#v", dp) }
}

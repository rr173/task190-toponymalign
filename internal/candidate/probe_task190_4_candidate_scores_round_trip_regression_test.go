package candidate_test

import (
	"testing"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

func TestTask190Bug04_CandidateScoresRoundTrip(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	e, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{RawName: "沧州故城", MapSource: "县志", Transcripts: []string{"沧州旧城"}, AdminLevels: []mapentry.AdminLevelInput{{Level: 0, UnitName: "沧州", UnitKind: "州"}}})
	if err != nil {
		t.Fatal(err)
	}
	pl, err := app.Directory.CreatePlace("沧州市", 38.3, 116.8, 2, "市", []string{"沧州旧城"})
	if err != nil {
		t.Fatal(err)
	}
	cs, err := app.Candidate.GenerateForEntry(e.ID)
	if err != nil {
		t.Fatal(err)
	}
	var got *struct{ name, hier, total float64 }
	for i := range cs {
		if cs[i].PlaceID == pl.ID {
			got = &struct{ name, hier, total float64 }{cs[i].NameScore, cs[i].HierarchyScore, cs[i].TotalScore}
		}
	}
	if got == nil {
		t.Fatal("candidate missing")
	}
	loaded, err := store.NewCandidateStore(st.DB()).GetCandidate(cs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.NameScore != got.name || loaded.HierarchyScore != got.hier || loaded.ScoreBreakdown["name"] != got.name || loaded.ScoreBreakdown["hierarchy"] != got.hier || loaded.ScoreBreakdown["total"] != loaded.TotalScore {
		t.Fatalf("candidate score fields diverged: generated=%+v loaded=%+v breakdown=%v", *got, loaded, loaded.ScoreBreakdown)
	}
}

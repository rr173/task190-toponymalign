package directory_test

import (
	"testing"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

func TestTask190Bug07_MergePreservesAliasMatching(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil { t.Fatal(err) }
	defer st.Close()
	app := service.NewApp(st)
	from, err := app.Directory.CreatePlace("旧沧州", 38, 116, 2, "市", []string{"沧州故城"})
	if err != nil { t.Fatal(err) }
	into, err := app.Directory.CreatePlace("沧州市", 38, 116, 2, "市", nil)
	if err != nil { t.Fatal(err) }
	if err := app.Directory.MergePlace(from.ID, into.ID); err != nil { t.Fatal(err) }
	e, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{RawName: "沧州故城", MapSource: "县志", Transcripts: []string{"沧州故城"}})
	if err != nil { t.Fatal(err) }
	cs, err := app.Candidate.GenerateForEntry(e.ID)
	if err != nil { t.Fatal(err) }
	for _, c := range cs { if c.PlaceID == into.ID && c.NameScore >= 0.8 { return } }
	t.Fatalf("merged alias did not contribute to matching: %#v", cs)
}

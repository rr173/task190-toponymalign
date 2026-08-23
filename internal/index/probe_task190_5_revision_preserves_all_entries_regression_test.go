package index_test

import (
	"testing"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

func TestTask190Bug05_RevisionPreservesAllEntries(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	app := service.NewApp(st)
	makePair := func(name, place string) string {
		e, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{RawName: name, MapSource: "县志", Transcripts: []string{name}})
		if err != nil {
			t.Fatal(err)
		}
		_, err = app.Directory.CreatePlace(place, 38, 116, 2, "市", nil)
		if err != nil {
			t.Fatal(err)
		}
		cs, err := app.Candidate.GenerateForEntry(e.ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(cs) > 0 {
			if _, _, err := app.Review(cs[0].ID, "r", model.VerdictAccept, ""); err != nil {
				t.Fatal(err)
			}
			return e.ID
		}
		t.Fatalf("candidate missing: %d", len(cs))
		return ""
	}
	makePair("甲城", "甲城")
	makePair("乙城", "乙城")
	v1, err := app.Index.CreateDraft("索引", "明代")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Index.SnapshotFromAccepted(v1.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Index.Publish(v1.ID); err != nil {
		t.Fatal(err)
	}
	v2, err := app.Index.Revise(v1.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	_, entries, err := app.Index.Get(v2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("revision lost entries: got %d", len(entries))
	}
}

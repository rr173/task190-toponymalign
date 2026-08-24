package service_test

import (
	"sync"
	"testing"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

func TestTask190Bug09_ConcurrentAcceptHasOneWinner(t *testing.T) {
	st, err := store.Open(t.TempDir(), "task190.db")
	if err != nil { t.Fatal(err) }
	defer st.Close()
	app := service.NewApp(st)
	e, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{RawName: "并发古城", MapSource: "县志", Transcripts: []string{"并发古城"}})
	if err != nil { t.Fatal(err) }
	if _, err := app.Directory.CreatePlace("并发古城", 38, 116, 2, "市", nil); err != nil { t.Fatal(err) }
	if _, err := app.Directory.CreatePlace("并发旧城", 38, 116, 2, "市", nil); err != nil { t.Fatal(err) }
	cs, err := app.Candidate.GenerateForEntry(e.ID)
	if err != nil || len(cs) < 2 { t.Fatalf("candidates: %d %v", len(cs), err) }
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		id := cs[i%2].ID
		wg.Add(1)
		go func(i int, id string) {
			defer wg.Done()
			<-start
			_, _, _ = app.Review(id, "reviewer-"+string(rune('a'+i)), model.VerdictAccept, "parallel")
		}(i, id)
	}
	close(start)
	wg.Wait()
	var accepted int
	if err := st.DB().QueryRow(`SELECT COUNT(1) FROM align_candidates WHERE entry_id=? AND status=?`, e.ID, model.CandidateAccepted).Scan(&accepted); err != nil { t.Fatal(err) }
	if accepted != 1 { t.Fatalf("concurrent acceptance produced %d winners", accepted) }
}

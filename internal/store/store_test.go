package store

import (
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"task190-toponymalign/internal/model"
)

// TestStoreRoundTrip 验证 SQLite 建表、写入与重启恢复。
func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	_ = filepath.Join(dir, "test.db")

	st, err := Open(dir, "test.db")
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	entries := NewMapEntryStore(st.DB())
	e := &model.MapEntry{
		ID: "me-1", Fingerprint: "fp-1", RawName: "沧州故城",
		MapSource: "县志", GridCell: "甲", EraLabel: "明代",
		Status: model.MapEntryPendingTranscription,
		CreatedAt: model.Timestamp(), UpdatedAt: model.Timestamp(),
	}
	exists, err := entries.InsertEntry(e)
	if err != nil || exists {
		t.Fatalf("插入失败 exists=%v err=%v", exists, err)
	}
	// 幂等
	exists, err = entries.InsertEntry(e)
	if err != nil || !exists {
		t.Fatalf("重复插入应返回已存在 exists=%v err=%v", exists, err)
	}
	if _, err := entries.SetStatus("me-1", model.MapEntryPendingMatch, model.Timestamp()); err != nil {
		t.Fatalf("状态转移失败: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("关闭失败: %v", err)
	}

	// 重开
	st2, err := Open(dir, "test.db")
	if err != nil {
		t.Fatalf("重开失败: %v", err)
	}
	defer st2.Close()
	got, err := NewMapEntryStore(st2.DB()).GetEntry("me-1")
	if err != nil {
		t.Fatalf("重启后读取失败: %v", err)
	}
	if got.Status != model.MapEntryPendingMatch {
		t.Fatalf("重启后状态应为待匹配，实际 %s", got.Status)
	}
}

// TestUniqueAccepted 验证同一条目只能有一个已接受候选。
func TestUniqueAccepted(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir, "t.db")
	if err != nil {
		t.Fatalf("打开失败: %v", err)
	}
	defer st.Close()
	ts := model.Timestamp()
	// 外键依赖：先建条目与地点
	entries := NewMapEntryStore(st.DB())
	if _, err := entries.InsertEntry(&model.MapEntry{
		ID: "e1", Fingerprint: "fp-e1", RawName: "沧州故城",
		MapSource: "县志", Status: model.MapEntryPendingMatch,
		CreatedAt: ts, UpdatedAt: ts,
	}); err != nil {
		t.Fatalf("插入条目失败: %v", err)
	}
	places := NewPlaceStore(st.DB())
	if err := places.InsertPlace(&model.ModernPlace{
		ID: "p1", Name: "沧州市", Status: model.PlaceActive,
		CreatedAt: ts, UpdatedAt: ts,
	}); err != nil {
		t.Fatalf("插入地点 p1 失败: %v", err)
	}
	if err := places.InsertPlace(&model.ModernPlace{
		ID: "p2", Name: "南皮县", Status: model.PlaceActive,
		CreatedAt: ts, UpdatedAt: ts,
	}); err != nil {
		t.Fatalf("插入地点 p2 失败: %v", err)
	}
	cs := NewCandidateStore(st.DB())
	base := model.AlignmentCandidate{
		EntryID: "e1", Status: model.CandidatePending,
		Evidence: []string{}, ScoreBreakdown: map[string]float64{},
		CreatedAt: ts,
	}
	c1 := base
	c1.ID = "c1"
	c1.PlaceID = "p1"
	c2 := base
	c2.ID = "c2"
	c2.PlaceID = "p2"
	if err := cs.InsertCandidate(&c1); err != nil {
		t.Fatalf("插入 c1 失败: %v", err)
	}
	if err := cs.InsertCandidate(&c2); err != nil {
		t.Fatalf("插入 c2 失败: %v", err)
	}
	// c1 接受
	if err := cs.AcceptCandidateTx("c1", "e1", model.Timestamp()); err != nil {
		t.Fatalf("接受 c1 失败: %v", err)
	}
	// c2 再接受 → 部分唯一索引冲突
	if err := cs.AcceptCandidateTx("c2", "e1", model.Timestamp()); err == nil {
		t.Fatalf("第二个已接受应被拒绝")
	}
	// c1 状态应为已接受，c2 被自动拒绝
	got, _ := cs.GetCandidate("c1")
	if got.Status != model.CandidateAccepted {
		t.Fatalf("c1 应为已接受")
	}
	got2, _ := cs.GetCandidate("c2")
	if got2.Status != model.CandidateRejected {
		t.Fatalf("c2 应为已拒绝，实际 %s", got2.Status)
	}
}

// TestConcurrentAcceptOneWinner 验证多个研究者并发接受同一条目的不同候选时，
// 最终恰有一个保持已接受，其余被一致地降为已拒绝。
func TestConcurrentAcceptOneWinner(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir, "t.db")
	if err != nil {
		t.Fatalf("打开失败: %v", err)
	}
	defer st.Close()
	ts := model.Timestamp()
	entries := NewMapEntryStore(st.DB())
	if _, err := entries.InsertEntry(&model.MapEntry{
		ID: "e1", Fingerprint: "fp-e1", RawName: "沧州故城",
		MapSource: "县志", Status: model.MapEntryPendingMatch,
		CreatedAt: ts, UpdatedAt: ts,
	}); err != nil {
		t.Fatalf("插入条目失败: %v", err)
	}
	places := NewPlaceStore(st.DB())
	cs := NewCandidateStore(st.DB())
	base := model.AlignmentCandidate{
		EntryID: "e1", Status: model.CandidatePending,
		Evidence: []string{}, ScoreBreakdown: map[string]float64{},
		CreatedAt: ts,
	}
	const n = 8
	ids := make([]string, n)
	for i := 0; i < n; i++ {
		pid := "p" + strconv.Itoa(i)
		if err := places.InsertPlace(&model.ModernPlace{
			ID: pid, Name: "地点" + strconv.Itoa(i), Status: model.PlaceActive,
			CreatedAt: ts, UpdatedAt: ts,
		}); err != nil {
			t.Fatalf("插入地点 %s 失败: %v", pid, err)
		}
		c := base
		c.ID = "c" + strconv.Itoa(i)
		c.PlaceID = pid
		ids[i] = c.ID
		if err := cs.InsertCandidate(&c); err != nil {
			t.Fatalf("插入候选 %s 失败: %v", c.ID, err)
		}
	}

	// n 个研究者并发接受各自候选
	errs := make([]error, n)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			errs[i] = cs.AcceptCandidateTx(ids[i], "e1", model.Timestamp())
		}()
	}
	wg.Wait()

	// 统计终态：恰一个已接受，其余全部已拒绝
	accepted, err := cs.ListAcceptedByEntry("e1")
	if err != nil {
		t.Fatalf("读取已接受失败: %v", err)
	}
	if len(accepted) != 1 {
		t.Fatalf("应有 1 个已接受，实际 %d", len(accepted))
	}
	winner := accepted[0].ID
	for _, id := range ids {
		got, _ := cs.GetCandidate(id)
		if id == winner {
			if got.Status != model.CandidateAccepted {
				t.Fatalf("胜出候选 %s 应为已接受，实际 %s", id, got.Status)
			}
			continue
		}
		if got.Status != model.CandidateRejected {
			t.Fatalf("落败候选 %s 应为已拒绝，实际 %s", id, got.Status)
		}
	}
}

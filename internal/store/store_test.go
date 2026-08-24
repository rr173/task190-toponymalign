package store

import (
	"path/filepath"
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
		Status:    model.MapEntryPendingTranscription,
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

// round3 与 candidate 包中的同名工具一致（保留 3 位小数）。
func round3(f float64) float64 { return float64(int(f*1000+0.5)) / 1000 }

// checkScoreConsistency 校验候选的分项明细彼此对应、与总分一致：
//   - 标量 NameScore/HierarchyScore/AdjacencyScore/TotalScore 与 ScoreBreakdown
//     中同名键一一相等（不发生分项错位）；
//   - TotalScore 等于按权重重新计算的加权和。
func checkScoreConsistency(t *testing.T, label string, c *model.AlignmentCandidate) {
	t.Helper()
	const (
		wn = 0.5 // WeightName
		wh = 0.3 // WeightHierarchy
		wa = 0.2 // WeightAdjacency
	)
	wantTotal := round3(wn*c.NameScore + wh*c.HierarchyScore + wa*c.AdjacencyScore)
	if got := round3(c.TotalScore); got != wantTotal {
		t.Errorf("%s 总分与分项加权和不一致：got %v want %v (name=%v hier=%v adj=%v)",
			label, got, wantTotal, c.NameScore, c.HierarchyScore, c.AdjacencyScore)
	}
	if c.ScoreBreakdown == nil {
		t.Fatalf("%s ScoreBreakdown 为空", label)
	}
	cases := []struct {
		field, key string
		val        float64
	}{
		{"NameScore", "name", c.NameScore},
		{"HierarchyScore", "hierarchy", c.HierarchyScore},
		{"AdjacencyScore", "adjacency", c.AdjacencyScore},
		{"TotalScore", "total", c.TotalScore},
	}
	for _, tc := range cases {
		bv, ok := c.ScoreBreakdown[tc.key]
		if !ok {
			t.Errorf("%s ScoreBreakdown 缺少键 %q", label, tc.key)
			continue
		}
		if round3(bv) != round3(tc.val) {
			t.Errorf("%s 分项错位：%s=%v 但 ScoreBreakdown[%q]=%v",
				label, tc.field, tc.val, tc.key, bv)
		}
	}
}

// TestCandidateScoreAlignment 验证候选的分项明细（标量分、ScoreBreakdown、总分）
// 在写库后与重新读取时彼此对应、不发生分项错位。
func TestCandidateScoreAlignment(t *testing.T) {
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
		t.Fatalf("插入地点失败: %v", err)
	}

	// 用三个互不相等的分项值，确保任何错位都会被发现（不会被“全相等”掩盖）。
	// name=0.9, hierarchy=0.6, adjacency=0.3 → total=0.5*0.9+0.3*0.6+0.2*0.3=0.69
	name, hier, adj := 0.9, 0.6, 0.3
	total := round3(0.5*name + 0.3*hier + 0.2*adj)
	cs := NewCandidateStore(st.DB())
	c := &model.AlignmentCandidate{
		ID: "c1", EntryID: "e1", PlaceID: "p1", Status: model.CandidatePending,
		NameScore:      name,
		HierarchyScore: hier,
		AdjacencyScore: adj,
		TotalScore:     total,
		Evidence:       []string{"证据A"},
		ScoreBreakdown: map[string]float64{
			"name": name, "hierarchy": hier, "adjacency": adj, "total": total,
		},
		CreatedAt: ts,
	}
	if err := cs.InsertCandidate(c); err != nil {
		t.Fatalf("插入失败: %v", err)
	}

	// 写入后内存对象自身一致
	checkScoreConsistency(t, "写入后", c)

	// 重新读取：不得发生分项错位
	got, err := cs.GetCandidate(c.ID)
	if err != nil {
		t.Fatalf("读取失败: %v", err)
	}
	if got.NameScore != name {
		t.Fatalf("NameScore 错位：got %v want %v", got.NameScore, name)
	}
	if got.HierarchyScore != hier {
		t.Fatalf("HierarchyScore 错位：got %v want %v", got.HierarchyScore, hier)
	}
	if got.AdjacencyScore != adj {
		t.Fatalf("AdjacencyScore 错位：got %v want %v", got.AdjacencyScore, adj)
	}
	if got.TotalScore != total {
		t.Fatalf("TotalScore 错位：got %v want %v", got.TotalScore, total)
	}
	checkScoreConsistency(t, "重读后", got)

	// 列表查询同样不得错位
	list, err := cs.ListCandidatesByEntry("e1")
	if err != nil || len(list) != 1 {
		t.Fatalf("列表查询失败 list=%v err=%v", list, err)
	}
	checkScoreConsistency(t, "列表查询", &list[0])
}

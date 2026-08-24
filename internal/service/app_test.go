package service

import (
	"path/filepath"
	"testing"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// TestReviewDispute 验证相反裁决产生争议，解决后按决议落定。
func TestReviewDispute(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir, "t.db")
	if err != nil {
		t.Fatalf("打开失败: %v", err)
	}
	defer st.Close()
	app := NewApp(st)

	entry, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{
		RawName:     "沧州故城",
		MapSource:   "县志",
		Transcripts: []string{"沧州旧城"},
	})
	if err != nil {
		t.Fatalf("导入失败: %v", err)
	}
	pl, err := app.Directory.CreatePlace("沧州市", 38.3, 116.8, 2, "市", []string{"沧州旧城"})
	if err != nil {
		t.Fatalf("创建地点失败: %v", err)
	}
	cands, err := app.Candidate.GenerateForEntry(entry.ID)
	if err != nil {
		t.Fatalf("生成候选失败: %v", err)
	}
	var target *model.AlignmentCandidate
	for i := range cands {
		if cands[i].PlaceID == pl.ID {
			target = &cands[i]
		}
	}
	if target == nil {
		t.Fatalf("未找到目标候选")
	}
	// reviewer-1 先拒绝
	if _, _, err := app.Review(target.ID, "reviewer-1", model.VerdictReject, ""); err != nil {
		t.Fatalf("拒绝失败: %v", err)
	}
	// reviewer-2 接受 → 应产生争议
	_, dp, err := app.Review(target.ID, "reviewer-2", model.VerdictAccept, "证据充分")
	if err != nil {
		t.Fatalf("接受应触发争议而非错误: %v", err)
	}
	if dp == nil || dp.Status != model.DisputeOpen {
		t.Fatalf("应产生未解决争议")
	}
	// 解决：接受
	resolved, candStatus, err := app.Dispute.Resolve(dp.ID, model.VerdictAccept, "仲裁者")
	if err != nil {
		t.Fatalf("解决争议失败: %v", err)
	}
	if resolved.Status != model.DisputeResolved || candStatus != model.CandidateAccepted {
		t.Fatalf("解决后状态错误: dispute=%s cand=%s", resolved.Status, candStatus)
	}
}

// TestReviewNoEvidence 验证无证据候选不能被强制接受。
func TestReviewNoEvidence(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir, "t.db")
	if err != nil {
		t.Fatalf("打开失败: %v", err)
	}
	defer st.Close()
	app := NewApp(st)

	entry, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{
		RawName:   "乌有村",
		MapSource: "佚志",
	})
	if err != nil {
		t.Fatalf("导入失败: %v", err)
	}
	if _, err := app.Directory.CreatePlace("南皮县", 38.04, 116.70, 3, "县", nil); err != nil {
		t.Fatalf("创建地点失败: %v", err)
	}
	cands, err := app.Candidate.GenerateForEntry(entry.ID)
	if err != nil {
		t.Fatalf("生成候选失败: %v", err)
	}
	if len(cands) == 0 {
		t.Fatalf("应至少生成一个候选")
	}
	// 强制接受无证据候选 → ErrNoEvidence / ErrUnsatisfied
	_, _, err = app.Review(cands[0].ID, "reviewer", model.VerdictAccept, "无证据")
	if err == nil {
		t.Fatalf("无证据接受应被拒绝")
	}
}

// TestGenerateNoDuplicateAfterReject 验证候选生成的增量语义：
// 一个（条目,地点）配对被拒绝后，重新生成不得在数据库中留下第二条
// 相同配对。被拒绝的配对应被视为已覆盖，既不复活也不重复。
func TestGenerateNoDuplicateAfterReject(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir, "t.db")
	if err != nil {
		t.Fatalf("打开失败: %v", err)
	}
	defer st.Close()
	app := NewApp(st)

	entry, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{
		RawName:   "乌有村",
		MapSource: "佚志",
	})
	if err != nil {
		t.Fatalf("导入失败: %v", err)
	}
	pl, err := app.Directory.CreatePlace("南皮县", 38.04, 116.70, 3, "县", nil)
	if err != nil {
		t.Fatalf("创建地点失败: %v", err)
	}
	if _, err := app.Candidate.GenerateForEntry(entry.ID); err != nil {
		t.Fatalf("首次生成失败: %v", err)
	}
	cands, err := app.Candidate.GenerateForEntry(entry.ID)
	if err != nil {
		t.Fatalf("读取候选失败: %v", err)
	}
	var target *model.AlignmentCandidate
	for i := range cands {
		if cands[i].PlaceID == pl.ID {
			target = &cands[i]
		}
	}
	if target == nil {
		t.Fatalf("未找到指向目标地点的候选")
	}
	if _, _, err := app.Review(target.ID, "reviewer-1", model.VerdictReject, "不匹配"); err != nil {
		t.Fatalf("拒绝失败: %v", err)
	}

	// 重新生成：被拒绝的配对不得再次生成
	if _, err := app.Candidate.GenerateForEntry(entry.ID); err != nil {
		t.Fatalf("重新生成失败: %v", err)
	}
	var rowCount int
	if err := st.DB().QueryRow(
		`SELECT COUNT(1) FROM align_candidates WHERE entry_id=? AND place_id=?`,
		entry.ID, pl.ID,
	).Scan(&rowCount); err != nil {
		t.Fatalf("查询候选行数失败: %v", err)
	}
	if rowCount != 1 {
		t.Fatalf("被拒绝的（条目,地点）配对重新生成后应仍为 1 行，实际 %d", rowCount)
	}
	// 该唯一行应保持已拒绝状态（未被复活）
	got, err := app.candStore().GetCandidate(target.ID)
	if err != nil {
		t.Fatalf("读取候选失败: %v", err)
	}
	if got.Status != model.CandidateRejected {
		t.Fatalf("被拒绝候选应保持已拒绝，实际 %s", got.Status)
	}
}

var _ = filepath.Join

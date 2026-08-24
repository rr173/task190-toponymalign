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

// TestMergePlace_AliasesParticipateInMatching 验证合并后来源地点的别名
// 转移到目标地点，并继续参与历史地名候选匹配。
//
// 缺陷对照：
//   - 修复前 directory.MergePlace 把 GetAliases(fromID) 的结果丢弃，别名从不写入目标；
//   - 修复前 candidate.buildCandidate 里 `aliases = nil`，目标地点别名从不流入评分。
//
// 两处任一未修，目标地点候选的 NameScore 都无法因迁移别名而走高。
func TestMergePlace_AliasesParticipateInMatching(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir, "t.db")
	if err != nil {
		t.Fatalf("打开失败: %v", err)
	}
	defer st.Close()
	app := NewApp(st)

	// 历史条目：原始名/转写为「旧甲」——将通过别名命中合并后的目标地点
	entry, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{
		RawName:     "旧甲",
		MapSource:   "县志",
		Transcripts: []string{"旧甲读"},
	})
	if err != nil {
		t.Fatalf("导入失败: %v", err)
	}

	// 来源地点 A：主名「旧名」，别名「旧甲」；目标 B：主名「新名」
	from, err := app.Directory.CreatePlace("旧名", 38.0, 116.0, 3, "县", []string{"旧甲"})
	if err != nil {
		t.Fatalf("创建来源地点失败: %v", err)
	}
	into, err := app.Directory.CreatePlace("新名", 38.1, 116.1, 3, "县", nil)
	if err != nil {
		t.Fatalf("创建目标地点失败: %v", err)
	}

	// 合并 A→B：别名「旧甲」应转移到 B
	if err := app.Directory.MergePlace(from.ID, into.ID); err != nil {
		t.Fatalf("合并失败: %v", err)
	}
	intoAliases, err := app.Stores.DB().Query(`SELECT alias FROM place_aliases WHERE place_id=?`, into.ID)
	if err != nil {
		t.Fatalf("读取目标别名失败: %v", err)
	}
	defer intoAliases.Close()
	hasAlias := false
	for intoAliases.Next() {
		var a string
		_ = intoAliases.Scan(&a)
		if a == "旧甲" {
			hasAlias = true
		}
	}
	if !hasAlias {
		t.Fatalf("合并后目标地点应含迁移别名「旧甲」")
	}

	// 生成候选：迁移别名应流入评分，使指向目标的候选 NameScore 走高（别名命中 ≥0.8）
	cands, err := app.Candidate.GenerateForEntry(entry.ID)
	if err != nil {
		t.Fatalf("生成候选失败: %v", err)
	}
	var intoCand *model.AlignmentCandidate
	for i := range cands {
		if cands[i].PlaceID == into.ID {
			intoCand = &cands[i]
		}
	}
	if intoCand == nil {
		t.Fatalf("应存在指向目标地点的候选")
	}
	if intoCand.NameScore < 0.8 {
		t.Fatalf("迁移别名应参与匹配使目标候选 NameScore≥0.8，实际 %v", intoCand.NameScore)
	}
}

var _ = filepath.Join

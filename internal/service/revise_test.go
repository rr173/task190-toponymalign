package service

import (
	"testing"

	"task190-toponymalign/internal/mapentry"
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// TestReviseInheritsUnchangedEntries 验证从已发布索引创建修订版本时，
// 修订版本必须完整继承上一版的全部条目：未变化的地图条目不能因为
// 复制快照而丢失，变更条目以最新对齐覆盖继承记录。
//
// 场景：v1 含两条目（A→沧州市、B→南皮县）。修订时 A 改指向新建沧县，
// B 不变；v2 应同时含 A→沧县（刷新）与 B→南皮县（继承）。
func TestReviseInheritsUnchangedEntries(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir, "t.db")
	if err != nil {
		t.Fatalf("打开失败: %v", err)
	}
	defer st.Close()
	app := NewApp(st)

	// 条目 A、B，分别接受到沧州市、南皮县
	eA, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{
		RawName: "沧州故城", MapSource: "县志", Transcripts: []string{"沧州旧城"},
	})
	if err != nil {
		t.Fatalf("导入 A 失败: %v", err)
	}
	if err := app.Entries.SetStatus(eA.ID, model.MapEntryPendingMatch); err != nil {
		t.Fatalf("推进 A 失败: %v", err)
	}
	eB, _, err := app.Entries.ImportEntryFull(mapentry.ImportInput{
		RawName: "南皮旧治", MapSource: "县志", Transcripts: []string{"南皮"},
	})
	if err != nil {
		t.Fatalf("导入 B 失败: %v", err)
	}
	if err := app.Entries.SetStatus(eB.ID, model.MapEntryPendingMatch); err != nil {
		t.Fatalf("推进 B 失败: %v", err)
	}
	if _, err := app.Directory.CreatePlace("沧州市", 38.3, 116.8, 2, "市", []string{"沧州", "沧州故城"}); err != nil {
		t.Fatalf("创建沧州市失败: %v", err)
	}
	if _, err := app.Directory.CreatePlace("南皮县", 38.04, 116.70, 3, "县", nil); err != nil {
		t.Fatalf("创建南皮县失败: %v", err)
	}

	cA, err := app.Candidate.GenerateForEntry(eA.ID)
	if err != nil {
		t.Fatalf("生成 A 候选失败: %v", err)
	}
	for i := range cA {
		if cA[i].PlaceName == "沧州市" {
			if _, _, err := app.Review(cA[i].ID, "r1", model.VerdictAccept, "ok"); err != nil {
				t.Fatalf("接受 A 失败: %v", err)
			}
		}
	}
	cB, err := app.Candidate.GenerateForEntry(eB.ID)
	if err != nil {
		t.Fatalf("生成 B 候选失败: %v", err)
	}
	for i := range cB {
		if cB[i].PlaceName == "南皮县" {
			if _, _, err := app.Review(cB[i].ID, "r1", model.VerdictAccept, "ok"); err != nil {
				t.Fatalf("接受 B 失败: %v", err)
			}
		}
	}

	// 发布 v1，含两条目
	idx1, err := app.Index.CreateDraft("v1", "2026")
	if err != nil {
		t.Fatalf("创建索引失败: %v", err)
	}
	if _, err := app.Index.SnapshotFromAccepted(idx1.ID); err != nil {
		t.Fatalf("v1 快照失败: %v", err)
	}
	if _, err := app.Index.Publish(idx1.ID); err != nil {
		t.Fatalf("发布 v1 失败: %v", err)
	}
	_, v1Entries, err := app.Index.Get(idx1.ID)
	if err != nil {
		t.Fatalf("读取 v1 失败: %v", err)
	}
	if len(v1Entries) != 2 {
		t.Fatalf("v1 应含 2 条目，实际 %d", len(v1Entries))
	}

	// 修订：A 改指向新建沧县，B 不变
	if _, err := app.Directory.CreatePlace("沧县", 38.30, 116.87, 3, "县", []string{"沧州旧城"}); err != nil {
		t.Fatalf("创建沧县失败: %v", err)
	}
	newA, err := app.Candidate.GenerateForEntry(eA.ID)
	if err != nil {
		t.Fatalf("重新生成 A 候选失败: %v", err)
	}
	var newCID string
	for i := range newA {
		if newA[i].PlaceName == "沧县" {
			newCID = newA[i].ID
		}
	}
	if newCID == "" {
		t.Fatalf("未生成指向沧县的修订候选")
	}
	if _, _, err := app.Review(newCID, "r1", model.VerdictAccept, "拆分后指向沧县"); err != nil {
		t.Fatalf("接受修订候选失败: %v", err)
	}

	idx2, err := app.Index.Revise(idx1.ID, "v2")
	if err != nil {
		t.Fatalf("修订失败: %v", err)
	}
	_, v2Entries, err := app.Index.Get(idx2.ID)
	if err != nil {
		t.Fatalf("读取 v2 失败: %v", err)
	}

	// v2 必须完整继承：A→沧县（刷新）与 B→南皮县（继承）同时存在
	if len(v2Entries) != 2 {
		t.Fatalf("v2 应继承并刷新为 2 条目，实际 %d（未变化条目丢失）", len(v2Entries))
	}
	got := map[string]string{}
	for _, e := range v2Entries {
		got[e.EntryID] = e.PlaceName
	}
	if got[eA.ID] != "沧县" {
		t.Fatalf("v2 中 A 应指向沧县，实际 %q", got[eA.ID])
	}
	if got[eB.ID] != "南皮县" {
		t.Fatalf("v2 中 B 应继承南皮县，实际 %q（未变化条目在修订中丢失）", got[eB.ID])
	}

	// 差异：A 视为沧州市(removed)+沧县(added)，B 不变不出现在差异中
	diff, err := app.Index.Diff(idx1.Version, idx2.Version)
	if err != nil {
		t.Fatalf("差异失败: %v", err)
	}
	for _, e := range diff.Added {
		if e.EntryID == eB.ID {
			t.Fatalf("未变化的 B 不应出现在 added 差异中")
		}
	}
	for _, e := range diff.Removed {
		if e.EntryID == eB.ID {
			t.Fatalf("未变化的 B 不应出现在 removed 差异中")
		}
	}
}

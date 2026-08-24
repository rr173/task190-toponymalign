package directory

import (
	"testing"

	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// TestMergePlace_TransfersAliases 验证合并后来源地点的别名转移到目标地点。
//
// 缺陷对照：修复前 directory/service.go 把 GetAliases(fromID) 的结果丢弃（`_, _ =`），
// 别名从不写入目标；修复后逐条 AddAlias 到 into（INSERT OR IGNORE 幂等）。
func TestMergePlace_TransfersAliases(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir, "t.db")
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	defer st.Close()
	places := store.NewPlaceStore(st.DB())
	svc := NewService(places)

	// 来源地点 A：主名“旧名”，别名“旧甲”“旧乙”
	from, err := svc.CreatePlace("旧名", 38.0, 116.0, 3, "县", []string{"旧甲", "旧乙"})
	if err != nil {
		t.Fatalf("创建来源地点失败: %v", err)
	}
	// 目标地点 B：主名“新名”，已有别名“既有别名”
	into, err := svc.CreatePlace("新名", 38.1, 116.1, 3, "县", []string{"既有别名"})
	if err != nil {
		t.Fatalf("创建目标地点失败: %v", err)
	}
	if err := svc.MergePlace(from.ID, into.ID); err != nil {
		t.Fatalf("合并失败: %v", err)
	}

	// 1. 来源别名应已转移到目标
	intoAliases, err := places.GetAliases(into.ID)
	if err != nil {
		t.Fatalf("读取目标别名失败: %v", err)
	}
	if !containsStr(intoAliases, "旧甲") || !containsStr(intoAliases, "旧乙") {
		t.Fatalf("目标地点应含迁移别名 旧甲/旧乙，实际 %v", intoAliases)
	}
	if !containsStr(intoAliases, "既有别名") {
		t.Fatalf("目标既有别名不应丢失，实际 %v", intoAliases)
	}

	// 2. 来源状态已合并，指向目标；目标仍可用
	from2, _ := places.GetPlace(from.ID)
	if from2.Status != model.PlaceMerged || from2.MergedIntoID != into.ID {
		t.Fatalf("来源状态错误 status=%s merged_into=%s", from2.Status, from2.MergedIntoID)
	}
	into2, _ := places.GetPlace(into.ID)
	if into2.Status != model.PlaceActive {
		t.Fatalf("目标状态应为可用，实际 %s", into2.Status)
	}

	// 3. 重复合并幂等：对同一 (from,into) 再合并应报冲突（from 已合并）
	if err := svc.MergePlace(from.ID, into.ID); err == nil {
		t.Fatalf("重复合并已合并地点应报错")
	}
}

// containsStr 判断切片是否含某字符串。
func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

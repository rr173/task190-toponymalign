package directory

import (
	"errors"
	"testing"

	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// newTestService 构造一个使用临时 SQLite 的目录服务。
func newTestService(t *testing.T) *Service {
	t.Helper()
	st, err := store.Open(t.TempDir(), "t.db")
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewService(store.NewPlaceStore(st.DB()))
}

func TestMergePlace_IntoNotFound(t *testing.T) {
	svc := newTestService(t)
	ts := model.Timestamp()

	// 源地点存在，目标地点不存在。
	if err := svc.places.InsertPlace(&model.ModernPlace{
		ID: "p-from", Name: "南皮县", Status: model.PlaceActive,
		CreatedAt: ts, UpdatedAt: ts,
	}); err != nil {
		t.Fatalf("插入源地点失败: %v", err)
	}

	err := svc.MergePlace("p-from", "p-missing")
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("合并到不存在的目标应返回 ErrNotFound，实际: %v", err)
	}

	// 源地点不应被标记为已合并。
	from, _ := svc.places.GetPlace("p-from")
	if from.Status != model.PlaceActive {
		t.Fatalf("源地点状态不应改变，实际: %s", from.Status)
	}
}

func TestMergePlace_FromNotFound(t *testing.T) {
	svc := newTestService(t)
	ts := model.Timestamp()

	if err := svc.places.InsertPlace(&model.ModernPlace{
		ID: "p-into", Name: "沧州市", Status: model.PlaceActive,
		CreatedAt: ts, UpdatedAt: ts,
	}); err != nil {
		t.Fatalf("插入目标地点失败: %v", err)
	}

	if err := svc.MergePlace("p-missing", "p-into"); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("源地点不存在应返回 ErrNotFound，实际: %v", err)
	}
}

func TestMergePlace_BothMissing(t *testing.T) {
	svc := newTestService(t)

	// 两侧均不存在，不得触发空指针解引用崩溃。
	if err := svc.MergePlace("p-a", "p-b"); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("双侧不存在应返回 ErrNotFound，实际: %v", err)
	}
}

func TestMergePlace_SelfMerge(t *testing.T) {
	svc := newTestService(t)

	if err := svc.MergePlace("p-x", "p-x"); !errors.Is(err, model.ErrInvalidInput) {
		t.Fatalf("合并到自身应返回 ErrInvalidInput，实际: %v", err)
	}
}

func TestMergePlace_Success(t *testing.T) {
	svc := newTestService(t)
	ts := model.Timestamp()

	if err := svc.places.InsertPlace(&model.ModernPlace{
		ID: "p-from", Name: "南皮县", Status: model.PlaceActive,
		CreatedAt: ts, UpdatedAt: ts,
	}); err != nil {
		t.Fatalf("插入源地点失败: %v", err)
	}
	if err := svc.places.InsertPlace(&model.ModernPlace{
		ID: "p-into", Name: "沧州市", Status: model.PlaceActive,
		CreatedAt: ts, UpdatedAt: ts,
	}); err != nil {
		t.Fatalf("插入目标地点失败: %v", err)
	}
	if err := svc.places.AddAlias("p-from", "古南皮"); err != nil {
		t.Fatalf("添加别名失败: %v", err)
	}

	if err := svc.MergePlace("p-from", "p-into"); err != nil {
		t.Fatalf("正常合并应成功，实际: %v", err)
	}

	from, _ := svc.places.GetPlace("p-from")
	if from.Status != model.PlaceMerged || from.MergedIntoID != "p-into" {
		t.Fatalf("源地点应已合并进 p-into，状态=%s 目标=%s", from.Status, from.MergedIntoID)
	}
	// 别名应已转移到目标地点。
	aliases, _ := svc.places.GetAliases("p-into")
	found := false
	for _, a := range aliases {
		if a == "古南皮" {
			found = true
		}
	}
	if !found {
		t.Fatalf("别名应转移至目标地点，实际: %v", aliases)
	}
}

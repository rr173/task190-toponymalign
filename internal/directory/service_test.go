package directory

import (
	"errors"
	"testing"

	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// newTestService 构造基于临时数据库的目录服务。
func newTestService(t *testing.T) *Service {
	t.Helper()
	st, err := store.Open(t.TempDir(), "t.db")
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return NewService(store.NewPlaceStore(st.DB()))
}

// TestCreatePlace_FirstSucceeds 验证首次创建地点正常成功。
func TestCreatePlace_FirstSucceeds(t *testing.T) {
	s := newTestService(t)
	pl, err := s.CreatePlace("沧州市", 38.31, 116.86, 2, "地级市", []string{"沧州"})
	if err != nil {
		t.Fatalf("首次创建应成功，实际错误: %v", err)
	}
	if pl == nil || pl.Status != model.PlaceActive {
		t.Fatalf("首次创建应返回可用地点，实际 %+v", pl)
	}
}

// TestCreatePlace_DuplicateConflict 验证重复创建同名地点返回冲突语义。
func TestCreatePlace_DuplicateConflict(t *testing.T) {
	s := newTestService(t)
	if _, err := s.CreatePlace("沧州市", 38.31, 116.86, 2, "地级市", nil); err != nil {
		t.Fatalf("首次创建失败: %v", err)
	}
	_, err := s.CreatePlace("沧州市", 38.30, 116.85, 3, "县级市", nil)
	if err == nil {
		t.Fatalf("重复创建同名地点应返回冲突错误")
	}
	if !errors.Is(err, model.ErrConflict) {
		t.Fatalf("重复创建应返回 ErrConflict（HTTP 409），实际类型: %v", err)
	}
}

// TestCreatePlace_DifferentNamesSucceed 验证不同名称仍可正常创建。
func TestCreatePlace_DifferentNamesSucceed(t *testing.T) {
	s := newTestService(t)
	if _, err := s.CreatePlace("沧州市", 38.31, 116.86, 2, "地级市", nil); err != nil {
		t.Fatalf("创建沧州市失败: %v", err)
	}
	if _, err := s.CreatePlace("南皮县", 38.04, 116.70, 3, "县", nil); err != nil {
		t.Fatalf("创建南皮县应成功，实际错误: %v", err)
	}
}

package index

import (
	"errors"
	"strings"
	"testing"
	"time"

	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// newService 构造一个带空数据库的索引服务与条目/地点/候选仓库集合。
func newService(t *testing.T) (*Service, *store.Store) {
	t.Helper()
	st, err := store.Open(t.TempDir(), "t.db")
	if err != nil {
		t.Fatalf("打开数据库失败: %v", err)
	}
	idx := store.NewIndexStore(st.DB())
	cands := store.NewCandidateStore(st.DB())
	entries := store.NewMapEntryStore(st.DB())
	places := store.NewPlaceStore(st.DB())
	return NewService(idx, cands, entries, places), st
}

// publishOnce 发布一次索引并返回发布后的对象。
func publishOnce(t *testing.T, s *Service, id string) *model.MapIndex {
	t.Helper()
	idx, err := s.Publish(id)
	if err != nil {
		t.Fatalf("首次发布应成功，实际失败: %v", err)
	}
	if idx.Status != model.IndexPublished {
		t.Fatalf("发布后状态应为已发布，实际 %s", idx.Status)
	}
	if idx.PublishedAt == "" {
		t.Fatalf("发布后应写入发布时间")
	}
	return idx
}

// TestPublishFreezesOnRepublish 验证：已发布索引重复发布被明确拒绝，
// 且原发布时间不被清空或改写。
func TestPublishFreezesOnRepublish(t *testing.T) {
	s, st := newService(t)
	defer st.Close()

	draft, err := s.CreateDraft("测试索引", "2026")
	if err != nil {
		t.Fatalf("创建草案失败: %v", err)
	}
	first := publishOnce(t, s, draft.ID)
	origPublishedAt := first.PublishedAt

	// 等待一瞬以保证若被改写，时间戳会不同
	time.Sleep(1100 * time.Millisecond)

	// 重复发布 → 必须被明确拒绝（而非静默成功）
	if _, err := s.Publish(draft.ID); err == nil {
		t.Fatalf("重复发布应被拒绝，实际返回 nil")
	} else if !errors.Is(err, model.ErrPublished) {
		t.Fatalf("重复发布应返回 ErrPublished，实际 %v", err)
	}

	// 原发布时间不得被清空或改写
	got, _, err := s.Get(draft.ID)
	if err != nil {
		t.Fatalf("读取索引失败: %v", err)
	}
	if got.PublishedAt != origPublishedAt {
		t.Fatalf("原发布时间被改写: 原 %q 现 %q", origPublishedAt, got.PublishedAt)
	}
	if got.Status != model.IndexPublished {
		t.Fatalf("状态应仍为已发布，实际 %s", got.Status)
	}
}

// TestPublishRepublishIsRejectedAtHTTPLayer 验证快照在已发布时也冻结：
// 对已发布索引再次 SnapshotFromAccepted 必须被拒绝。
func TestSnapshotFrozenAfterPublish(t *testing.T) {
	s, st := newService(t)
	defer st.Close()

	draft, err := s.CreateDraft("测试索引", "2026")
	if err != nil {
		t.Fatalf("创建草案失败: %v", err)
	}
	publishOnce(t, s, draft.ID)

	// 已发布索引上再生成快照 → 被拒绝
	if _, err := s.SnapshotFromAccepted(draft.ID); err == nil {
		t.Fatalf("已发布索引上生成快照应被拒绝")
	} else if !errors.Is(err, model.ErrPublished) {
		t.Fatalf("应返回 ErrPublished，实际 %v", err)
	}
}

// TestSetIndexStatusNeverOverwritesPublishedAt 直接验证存储层冻结：
// 即便显式传入新时间戳，已存在的发布时间也不会被改写。
func TestSetIndexStatusNeverOverwritesPublishedAt(t *testing.T) {
	s, st := newService(t)
	defer st.Close()
	ids := store.NewIndexStore(st.DB())

	draft, err := s.CreateDraft("测试索引", "2026")
	if err != nil {
		t.Fatalf("创建草案失败: %v", err)
	}
	first := publishOnce(t, s, draft.ID)
	orig := first.PublishedAt

	time.Sleep(1100 * time.Millisecond)

	// 直接在存储层模拟「带新时间戳的改写企图」
	if err := ids.SetIndexStatus(draft.ID, model.IndexPublished, model.Timestamp()); err != nil {
		t.Fatalf("SetIndexStatus 失败: %v", err)
	}
	got, _ := ids.GetIndex(draft.ID)
	if got.PublishedAt != orig {
		t.Fatalf("存储层不应改写已存在发布时间: 原 %q 现 %q", orig, got.PublishedAt)
	}

	// 传入空时间戳（如替代/修订场景）也不得清空原发布时间
	if err := ids.SetIndexStatus(draft.ID, model.IndexSuperseded, ""); err != nil {
		t.Fatalf("SetIndexStatus(替代) 失败: %v", err)
	}
	got2, _ := ids.GetIndex(draft.ID)
	if got2.PublishedAt != orig {
		t.Fatalf("替代时不应清空发布时间: 原 %q 现 %q", orig, got2.PublishedAt)
	}
	if got2.Status != model.IndexSuperseded {
		t.Fatalf("状态应为已替代，实际 %s", got2.Status)
	}
}

// TestPublishRejectsWrongState 验证非草案/待发布状态（除已发布外）不可发布。
func TestPublishRejectsWrongState(t *testing.T) {
	s, st := newService(t)
	defer st.Close()

	draft, err := s.CreateDraft("测试索引", "2026")
	if err != nil {
		t.Fatalf("创建草案失败: %v", err)
	}
	// 手动把状态拨到已替代，发布应被拒绝
	if err := s.indexes.SetIndexStatus(draft.ID, model.IndexSuperseded, ""); err != nil {
		t.Fatalf("设置状态失败: %v", err)
	}
	_, err = s.Publish(draft.ID)
	if err == nil {
		t.Fatalf("已替代状态不应可发布")
	}
	if !strings.Contains(err.Error(), "不可发布") && !errors.Is(err, model.ErrConflict) {
		t.Fatalf("应返回状态冲突错误，实际 %v", err)
	}
}

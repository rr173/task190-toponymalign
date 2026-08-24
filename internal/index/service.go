// Package index 负责地图索引的创建、发布、修订与差异比对。
package index

import (
	"sort"

	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// Service 提供索引领域操作。
type Service struct {
	indexes *store.IndexStore
	cands   *store.CandidateStore
	entries *store.MapEntryStore
	places  *store.PlaceStore
}

// NewService 构造索引服务。
func NewService(indexes *store.IndexStore, cands *store.CandidateStore, entries *store.MapEntryStore, places *store.PlaceStore) *Service {
	return &Service{indexes: indexes, cands: cands, places: places, entries: entries}
}

// CreateDraft 创建索引草案（版本号自增）。
func (s *Service) CreateDraft(title, directoryEra string) (*model.MapIndex, error) {
	if title == "" {
		return nil, model.Invalidf("索引标题不能为空")
	}
	v, err := s.indexes.NextVersion()
	if err != nil {
		return nil, err
	}
	idx := &model.MapIndex{
		ID:           model.NewID("idx"),
		Version:      v,
		Title:        title,
		Status:       model.IndexDraft,
		DirectoryEra: directoryEra,
		CreatedAt:    model.Timestamp(),
	}
	if err := s.indexes.InsertIndex(idx); err != nil {
		return nil, err
	}
	return idx, nil
}

// SnapshotFromAccepted 把当前全部已接受候选冻结为索引快照条目。
// 返回写入的条目数。
func (s *Service) SnapshotFromAccepted(indexID string) (int, error) {
	idx, err := s.indexes.GetIndex(indexID)
	if err != nil {
		return 0, err
	}
	if idx.Status != model.IndexDraft && idx.Status != model.IndexRevising {
		return 0, model.Conflictf("索引 %s 当前状态 %s 不允许生成快照", indexID, idx.Status)
	}
	entries, err := s.entries.ListEntries("", 500)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, e := range entries {
		accepted, err := s.cands.ListAcceptedByEntry(e.ID)
		if err != nil {
			return 0, err
		}
		if len(accepted) == 0 {
			continue
		}
		a := accepted[0]
		pl, err := s.places.GetPlace(a.PlaceID)
		if err != nil {
			return 0, err
		}
		ie := &model.IndexEntry{
			ID:          model.NewID("ie"),
			IndexID:     indexID,
			EntryID:     e.ID,
			EntryName:   e.RawName,
			PlaceID:     a.PlaceID,
			PlaceName:   pl.Name,
			CandidateID: a.ID,
			AcceptedAt:  a.ReviewedAt,
		}
		if err := s.indexes.InsertIndexEntry(ie); err != nil {
			return 0, err
		}
		count++
	}
	return count, nil
}

// Publish 发布索引：状态 草案/待发布 → 已发布。
func (s *Service) Publish(indexID string) (*model.MapIndex, error) {
	idx, err := s.indexes.GetIndex(indexID)
	if err != nil {
		return nil, err
	}
	switch idx.Status {
	case model.IndexDraft, model.IndexPending:
	default:
		return nil, model.Conflictf("索引 %s 当前状态 %s 不可发布", indexID, idx.Status)
	}
	if err := s.indexes.SetIndexStatus(indexID, model.IndexPublished, model.Timestamp()); err != nil {
		return nil, err
	}
	// 若存在上一版已发布索引，将其标记为已替代
	all, _ := s.indexes.ListIndexes()
	for _, other := range all {
		if other.ID != indexID && other.Status == model.IndexPublished && other.Version < idx.Version {
			_ = s.indexes.SetIndexStatus(other.ID, model.IndexSuperseded, "")
		}
	}
	return s.indexes.GetIndex(indexID)
}

// Revise 创建修订：已发布索引 → 新草案（绑定 base）。
//
// 修订版本必须完整继承 base 已发布快照中的全部条目，再用当前已接受
// 候选叠加刷新（条目对齐变更则替换该条目，未变化条目保持继承）。
// 任何一步失败都向上返回错误，避免因复制快照失败而丢失未变化的地图条目。
func (s *Service) Revise(baseIndexID string, title string) (*model.MapIndex, error) {
	base, err := s.indexes.GetIndex(baseIndexID)
	if err != nil {
		return nil, err
	}
	if base.Status != model.IndexPublished {
		return nil, model.Conflictf("仅已发布索引可被修订")
	}
	if title == "" {
		title = base.Title + "（修订）"
	}
	// 原索引进入修订中
	if err := s.indexes.SetIndexStatus(baseIndexID, model.IndexRevising, ""); err != nil {
		return nil, err
	}
	v, err := s.indexes.NextVersion()
	if err != nil {
		return nil, err
	}
	idx := &model.MapIndex{
		ID:           model.NewID("idx"),
		Version:      v,
		Title:        title,
		Status:       model.IndexDraft,
		DirectoryEra: base.DirectoryEra,
		BaseIndexID:  baseIndexID,
		CreatedAt:    model.Timestamp(),
	}
	if err := s.indexes.InsertIndex(idx); err != nil {
		return nil, err
	}
	// 修订快照完整继承 base 的条目（未变化条目由此保留），再用当前已接受候选叠加刷新
	if err := s.copyEntries(baseIndexID, idx.ID); err != nil {
		return nil, err
	}
	if _, err := s.SnapshotFromAccepted(idx.ID); err != nil {
		return nil, err
	}
	return s.indexes.GetIndex(idx.ID)
}

// copyEntries 把 base 索引的全部条目复制到新索引。
//
// 复制时必须把 IndexID 改写为 toID，使继承的条目归入新索引版本；
// 否则条目会因外键约束（index_id 引用 map_indexes.id）写入失败，
// 导致修订版本丢失上一版的全部条目。新分配主键以避免与 base 冲突。
func (s *Service) copyEntries(fromID, toID string) error {
	entries, err := s.indexes.ListIndexEntries(fromID)
	if err != nil {
		return err
	}
	for _, e := range entries {
		ne := e
		ne.ID = model.NewID("ie")
		ne.IndexID = toID
		if err := s.indexes.InsertIndexEntry(&ne); err != nil {
			return err
		}
	}
	return nil
}

// Diff 计算两个版本索引的差异。
func (s *Service) Diff(fromVersion, toVersion int) (*model.IndexDiff, error) {
	from, err := s.indexes.GetIndexByVersion(fromVersion)
	if err != nil {
		return nil, err
	}
	to, err := s.indexes.GetIndexByVersion(toVersion)
	if err != nil {
		return nil, err
	}
	fromEntries, err := s.indexes.ListIndexEntries(from.ID)
	if err != nil {
		return nil, err
	}
	toEntries, err := s.indexes.ListIndexEntries(to.ID)
	if err != nil {
		return nil, err
	}
	fromMap := map[string]model.IndexEntry{}
	for _, e := range fromEntries {
		fromMap[e.EntryID] = e
	}
	toMap := map[string]model.IndexEntry{}
	for _, e := range toEntries {
		toMap[e.EntryID] = e
	}
	diff := &model.IndexDiff{FromVersion: fromVersion, ToVersion: toVersion}
	for id, e := range toMap {
		if old, ok := fromMap[id]; !ok {
			diff.Added = append(diff.Added, e)
		} else if old.PlaceID != e.PlaceID {
			// 同一条目地点变更：视为 removed(old) + added(new)
			diff.Removed = append(diff.Removed, old)
			diff.Added = append(diff.Added, e)
		}
	}
	for id, e := range fromMap {
		if _, ok := toMap[id]; !ok {
			diff.Removed = append(diff.Removed, e)
		}
	}
	sort.Slice(diff.Added, func(i, j int) bool { return diff.Added[i].EntryName < diff.Added[j].EntryName })
	sort.Slice(diff.Removed, func(i, j int) bool { return diff.Removed[i].EntryName < diff.Removed[j].EntryName })
	return diff, nil
}

// List 列出全部索引。
func (s *Service) List() ([]model.MapIndex, error) {
	return s.indexes.ListIndexes()
}

// Get 读取索引详情（含快照）。
func (s *Service) Get(indexID string) (*model.MapIndex, []model.IndexEntry, error) {
	idx, err := s.indexes.GetIndex(indexID)
	if err != nil {
		return nil, nil, err
	}
	entries, err := s.indexes.ListIndexEntries(indexID)
	if err != nil {
		return nil, nil, err
	}
	return idx, entries, nil
}

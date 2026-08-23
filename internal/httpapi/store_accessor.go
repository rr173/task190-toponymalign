package httpapi

import (
	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/service"
	"task190-toponymalign/internal/store"
)

// modelCandidate 是 model.AlignmentCandidate 的类型别名，供 handler 层使用。
type modelCandidate = model.AlignmentCandidate

// storeAccessor 提供对存储层的只读访问，供 handler 直接查询列表类数据。
type storeAccessor struct {
	app *service.App
}

// newStoreAccessor 构造访问器。
func newStoreAccessor(app *service.App) *storeAccessor {
	return &storeAccessor{app: app}
}

// candidates 返回候选仓库。
func (a *storeAccessor) candidates() *store.CandidateStore {
	return store.NewCandidateStore(a.app.Stores.DB())
}

// ListCandidatesByEntry 列出条目的候选。
func (a *storeAccessor) ListCandidatesByEntry(entryID string) ([]modelCandidate, error) {
	rows, err := a.candidates().ListCandidatesByEntry(entryID)
	if err != nil {
		return nil, err
	}
	out := make([]modelCandidate, 0, len(rows))
	for _, r := range rows {
		out = append(out, modelCandidate(r))
	}
	return out, nil
}

// ListCandidatesByPlace 列出地点的候选。
func (a *storeAccessor) ListCandidatesByPlace(placeID string) ([]modelCandidate, error) {
	rows, err := a.candidates().ListCandidatesByPlace(placeID)
	if err != nil {
		return nil, err
	}
	out := make([]modelCandidate, 0, len(rows))
	for _, r := range rows {
		out = append(out, modelCandidate(r))
	}
	return out, nil
}

// GetCandidate 读取单个候选。
func (a *storeAccessor) GetCandidate(id string) (*modelCandidate, error) {
	cd, err := a.candidates().GetCandidate(id)
	if err != nil {
		return nil, err
	}
	c := modelCandidate(*cd)
	return &c, nil
}

// entriesCount 统计条目总数。
func (a *storeAccessor) entriesCount() (int, error) {
	return store.NewMapEntryStore(a.app.Stores.DB()).CountEntries("")
}

// placesCount 统计地点总数。
func (a *storeAccessor) placesCount() (int, error) {
	return store.NewPlaceStore(a.app.Stores.DB()).CountPlaces()
}

// candidatesCount 统计候选总数。
func (a *storeAccessor) candidatesCount() (int, error) {
	return store.NewCandidateStore(a.app.Stores.DB()).CountCandidates("")
}

// disputesCount 统计争议总数。
func (a *storeAccessor) disputesCount() (int, error) {
	return store.NewDisputeStore(a.app.Stores.DB()).CountDisputes()
}

// indexesCount 统计索引总数。
func (a *storeAccessor) indexesCount() (int, error) {
	return store.NewIndexStore(a.app.Stores.DB()).CountIndexes()
}

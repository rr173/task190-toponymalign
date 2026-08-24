// Package directory 负责现代地名目录的维护：创建、别名、邻接、合并与停用。
package directory

import (
	"strings"

	"task190-toponymalign/internal/model"
	"task190-toponymalign/internal/store"
)

// Service 提供现代地名目录领域操作。
type Service struct {
	places *store.PlaceStore
}

// NewService 构造目录服务。
func NewService(places *store.PlaceStore) *Service {
	return &Service{places: places}
}

// CreatePlace 创建现代地点。
func (s *Service) CreatePlace(name string, lat, lon float64, level int, unitKind string, aliases []string) (*model.ModernPlace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, model.Invalidf("地点名称不能为空")
	}
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return nil, model.Invalidf("坐标越界")
	}
	pl := &model.ModernPlace{
		ID:        model.NewID("pl"),
		Name:      name,
		Latitude:  lat,
		Longitude: lon,
		Level:     level,
		UnitKind:  unitKind,
		Status:    model.PlaceActive,
		CreatedAt: model.Timestamp(),
		UpdatedAt: model.Timestamp(),
	}
	if err := s.places.InsertPlace(pl); err != nil {
		return nil, err
	}
	for _, a := range aliases {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		// 别名与现有名称/别名冲突 → 该地点进入别名冲突状态
		if _, err := s.places.FindPlaceByName(a); err == nil {
			_ = s.places.SetPlaceStatus(pl.ID, model.PlaceAliasConflict, model.Timestamp())
		}
		_ = s.places.AddAlias(pl.ID, a)
	}
	return pl, nil
}

// GetDetail 返回地点完整视图。
func (s *Service) GetDetail(placeID string) (*model.PlaceDetail, error) {
	pl, err := s.places.GetPlace(placeID)
	if err != nil {
		return nil, err
	}
	aliases, err := s.places.GetAliases(placeID)
	if err != nil {
		return nil, err
	}
	adjs, err := s.places.GetAdjacencies(placeID)
	if err != nil {
		return nil, err
	}
	pl.Aliases = aliases
	return &model.PlaceDetail{Place: *pl, Adjacencies: adjs}, nil
}

// List 列出地点。
func (s *Service) List(status string, limit int) ([]model.ModernPlace, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	return s.places.ListPlaces(status, limit)
}

// AddAlias 添加别名并检查冲突。
func (s *Service) AddAlias(placeID, alias string) error {
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return model.Invalidf("别名不能为空")
	}
	if _, err := s.places.GetPlace(placeID); err != nil {
		return err
	}
	// 别名与目录中其他地点名称冲突 → 标为别名冲突
	if other, err := s.places.FindPlaceByName(alias); err == nil && other.ID != placeID {
		_ = s.places.SetPlaceStatus(placeID, model.PlaceAliasConflict, model.Timestamp())
	}
	if err := s.places.AddAlias(placeID, alias); err != nil {
		return err
	}
	// 若地点因别名冲突而所有别名不再冲突，恢复可用（简化：不自动恢复，由合并/人工处理）
	return nil
}

// AddAdjacency 添加现代地点邻接；拒绝与自身邻接。
func (s *Service) AddAdjacency(placeID, neighborID, direction string) error {
	if placeID == neighborID {
		return model.Invalidf("地点不能与自身邻接")
	}
	if _, err := s.places.GetPlace(placeID); err != nil {
		return err
	}
	if _, err := s.places.GetPlace(neighborID); err != nil {
		return err
	}
	a := &model.PlaceAdjacency{
		ID: model.NewID("pa"), PlaceID: placeID, NeighborID: neighborID,
		Direction: direction, CreatedAt: model.Timestamp(),
	}
	return s.places.AddAdjacency(a)
}

// MergePlace 把 fromID 合并进 intoID：from 置为已合并，其别名转移到 into。
func (s *Service) MergePlace(fromID, intoID string) error {
	if fromID == intoID {
		return model.Invalidf("不能合并到自身")
	}
	// GetPlace 对不存在的 ID 返回 (nil, nil)；必须显式判空，否则后续解引用 Status 会崩溃。
	from, err := s.places.GetPlace(fromID)
	if err != nil {
		return err
	}
	if from == nil {
		return model.NotFoundf("源地点 %s 不存在", fromID)
	}
	into, err := s.places.GetPlace(intoID)
	if err != nil {
		return err
	}
	if into == nil {
		// 目标地点不存在：安全返回资源不存在，绝不吞掉错误后解引用 nil。
		return model.NotFoundf("目标地点 %s 不存在", intoID)
	}
	if from.Status == model.PlaceMerged {
		return model.Conflictf("地点 %s 已合并", fromID)
	}
	if into.Status == model.PlaceMerged || into.Status == model.PlaceRetired {
		return model.Conflictf("目标地点 %s 不可用", intoID)
	}
	// 转移别名（忽略重复）
	aliases, _ := s.places.GetAliases(fromID)
	for _, a := range aliases {
		_ = s.places.AddAlias(intoID, a)
	}
	// 转移邻接（忽略重复与自环）
	adjs, _ := s.places.GetAdjacencies(fromID)
	for _, adj := range adjs {
		if adj.NeighborID == intoID {
			continue
		}
		_ = s.places.AddAdjacency(&model.PlaceAdjacency{
			ID: model.NewID("pa"), PlaceID: intoID, NeighborID: adj.NeighborID,
			Direction: adj.Direction, CreatedAt: model.Timestamp(),
		})
	}
	from.Status = model.PlaceMerged
	from.MergedIntoID = intoID
	from.UpdatedAt = model.Timestamp()
	return s.places.UpdatePlace(from)
}

// RetirePlace 停用地点；已合并地点不可再次停用。
func (s *Service) RetirePlace(placeID string) error {
	pl, err := s.places.GetPlace(placeID)
	if err != nil {
		return err
	}
	if pl.Status == model.PlaceMerged {
		return model.Conflictf("已合并地点不可停用")
	}
	return s.places.SetPlaceStatus(placeID, model.PlaceRetired, model.Timestamp())
}

// ActiveAliasNames 返回地点的全部可检索名称（名称+别名）。
func (s *Service) ActiveAliasNames(placeID string) ([]string, error) {
	pl, err := s.places.GetPlace(placeID)
	if err != nil {
		return nil, err
	}
	aliases, _ := s.places.GetAliases(placeID)
	return append([]string{pl.Name}, aliases...), nil
}

// FindByName 按名称或别名查找地点。
func (s *Service) FindByName(name string) (*model.ModernPlace, error) {
	return s.places.FindPlaceByName(name)
}

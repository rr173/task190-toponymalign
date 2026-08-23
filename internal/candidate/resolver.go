package candidate

import (
	"task190-toponymalign/internal/store"
)

// PlaceResolver 解析现代地点的邻接名称，供候选评分使用。
type PlaceResolver struct {
	places *store.PlaceStore
}

// NewPlaceResolver 构造地点解析器。
func NewPlaceResolver(places *store.PlaceStore) *PlaceResolver {
	return &PlaceResolver{places: places}
}

// NeighborNames 返回地点全部邻接地物的名称（不含自身，跳过停用/合并目标）。
func (r *PlaceResolver) NeighborNames(placeID string) ([]string, error) {
	adjs, err := r.places.GetAdjacencies(placeID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(adjs))
	for _, a := range adjs {
		nb, err := r.places.GetPlace(a.NeighborID)
		if err != nil {
			continue
		}
		if nb.Status == "" || nb.Status == "已停用" || nb.Status == "已合并" {
			continue
		}
		out = append(out, nb.Name)
	}
	return out, nil
}

// NeighborIDs 返回地点全部邻接地物 ID（用于一致性核对）。
func (r *PlaceResolver) NeighborIDs(placeID string) ([]string, error) {
	adjs, err := r.places.GetAdjacencies(placeID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(adjs))
	for _, a := range adjs {
		out = append(out, a.NeighborID)
	}
	return out, nil
}

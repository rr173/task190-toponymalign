package model

// 现代地点：现代地名目录中的实体。
//
// 状态机：
//
//	可用 -> 别名冲突 -> 已合并 -> 已停用
//	  |                  ^
//	  +------------------+
type ModernPlace struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Aliases      []string `json:"aliases,omitempty"`
	Latitude     float64  `json:"latitude"`
	Longitude    float64  `json:"longitude"`
	Level        int      `json:"level"`     // 行政层级，0=最高
	UnitKind     string   `json:"unit_kind"` // 省/市/县/乡镇...
	Status       string   `json:"status"`    // 见 PlaceStatus*
	MergedIntoID string   `json:"merged_into_id,omitempty"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

// 现代地点状态常量。
const (
	PlaceActive        = "可用"
	PlaceAliasConflict = "别名冲突"
	PlaceMerged        = "已合并"
	PlaceRetired       = "已停用"
)

// ValidPlaceStatuses 有效地点状态集合。
var ValidPlaceStatuses = map[string]bool{
	PlaceActive:        true,
	PlaceAliasConflict: true,
	PlaceMerged:        true,
	PlaceRetired:       true,
}

// PlaceAdjacency 现代地点之间的邻接关系。
type PlaceAdjacency struct {
	ID         string `json:"id"`
	PlaceID    string `json:"place_id"`
	NeighborID string `json:"neighbor_id"`
	Direction  string `json:"direction"`
	CreatedAt  string `json:"created_at"`
}

// PlaceDetail 单个现代地点完整视图。
type PlaceDetail struct {
	Place       ModernPlace     `json:"place"`
	Adjacencies []PlaceAdjacency `json:"adjacencies"`
}

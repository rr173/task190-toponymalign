package model

// 地图索引：已接受对齐决定构成的地图索引版本。
//
// 状态机：
//
//	草案 -> 待发布 -> 已发布 -> 修订中 -> 已替代
//	  |                  ^
//	  +------------------+
type MapIndex struct {
	ID          string `json:"id"`
	Version     int    `json:"version"`
	Title       string `json:"title"`
	Status      string `json:"status"` // 见 IndexStatus*
	DirectoryEra string `json:"directory_era"`
	BaseIndexID string `json:"base_index_id,omitempty"`
	CreatedAt   string `json:"created_at"`
	PublishedAt string `json:"published_at,omitempty"`
}

// 索引状态常量。
const (
	IndexDraft      = "草案"
	IndexPending    = "待发布"
	IndexPublished  = "已发布"
	IndexRevising   = "修订中"
	IndexSuperseded = "已替代"
)

// ValidIndexStatuses 有效索引状态集合。
var ValidIndexStatuses = map[string]bool{
	IndexDraft:      true,
	IndexPending:    true,
	IndexPublished:  true,
	IndexRevising:   true,
	IndexSuperseded: true,
}

// IndexEntry 索引快照中的单条对齐决定。
type IndexEntry struct {
	ID         string `json:"id"`
	IndexID    string `json:"index_id"`
	EntryID    string `json:"entry_id"`
	EntryName  string `json:"entry_name"`
	PlaceID    string `json:"place_id"`
	PlaceName  string `json:"place_name"`
	CandidateID string `json:"candidate_id"`
	AcceptedAt string `json:"accepted_at"`
}

// IndexDiff 两个索引版本之间的差异。
type IndexDiff struct {
	FromVersion int    `json:"from_version"`
	ToVersion   int    `json:"to_version"`
	Added       []IndexEntry `json:"added"`
	Removed     []IndexEntry `json:"removed"`
}

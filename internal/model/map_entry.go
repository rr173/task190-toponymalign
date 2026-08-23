package model

// 地图条目：旧地图上被转写与对齐的原始地名条目。
//
// 状态机：
//
//	待转写 -> 待匹配 -> 存在歧义 -> 已对齐 -> 已封存
//	  ^          |            |
//	  +----------+            +-> 已对齐(弱证据亦可)
type MapEntry struct {
	ID            string   `json:"id"`
	Fingerprint   string   `json:"fingerprint"`
	RawName       string   `json:"raw_name"`
	MapSource     string   `json:"map_source"`     // 地图来源（图名/册次）
	GridCell      string   `json:"grid_cell"`      // 图幅网格
	EraLabel      string   `json:"era_label"`      // 时代标签
	Status        string   `json:"status"`         // 见 MapEntryStatus*
	Transcripts   []string `json:"transcripts,omitempty"`
	AmbiguityNote string   `json:"ambiguity_note,omitempty"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
}

// 地图条目状态常量。
const (
	MapEntryPendingTranscription = "待转写"
	MapEntryPendingMatch         = "待匹配"
	MapEntryAmbiguous            = "存在歧义"
	MapEntryAligned              = "已对齐"
	MapEntrySealed               = "已封存"
)

// 有效地图条目状态集合。
var ValidMapEntryStatuses = map[string]bool{
	MapEntryPendingTranscription: true,
	MapEntryPendingMatch:         true,
	MapEntryAmbiguous:            true,
	MapEntryAligned:              true,
	MapEntrySealed:               true,
}

// 旧行政层级证据：某条目在某时代归属的行政单位。
type AdminLevel struct {
	ID        string `json:"id"`
	EntryID   string `json:"entry_id"`
	Level     int    `json:"level"`     // 0=最高级，越大越细
	UnitName  string `json:"unit_name"` // 如“某某府”
	UnitKind  string `json:"unit_kind"` // 府/州/县/卫/所等
	EraLabel  string `json:"era_label"`
	CreatedAt string `json:"created_at"`
}

// 邻接线索：旧地图上与该条目相邻的地物名。
type AdjacencyClue struct {
	ID        string `json:"id"`
	EntryID   string `json:"entry_id"`
	Neighbor  string `json:"neighbor"`
	Direction string `json:"direction"` // 东/西/南/北/东南...
	CreatedAt string `json:"created_at"`
}

// MapEntryDetail 是单个条目的完整视图（含层级与邻接）。
type MapEntryDetail struct {
	Entry       MapEntry        `json:"entry"`
	AdminLevels []AdminLevel    `json:"admin_levels"`
	Clues       []AdjacencyClue `json:"adjacency_clues"`
}

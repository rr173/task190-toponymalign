package model

// 对齐候选：系统为某地图条目生成的与现代地点的对齐假设。
//
// 状态机：
//
//	待复核 -> 强匹配 / 弱匹配 -> 已接受 / 已拒绝
type AlignmentCandidate struct {
	ID           string      `json:"id"`
	EntryID      string      `json:"entry_id"`
	EntryName    string      `json:"entry_name"`
	PlaceID      string      `json:"place_id"`
	PlaceName    string      `json:"place_name"`
	Status       string      `json:"status"` // 见 CandidateStatus*
	NameScore    float64     `json:"name_score"`
	HierarchyScore float64   `json:"hierarchy_score"`
	AdjacencyScore float64   `json:"adjacency_score"`
	TotalScore   float64     `json:"total_score"`
	Evidence     []string    `json:"evidence,omitempty"`
	ScoreBreakdown map[string]float64 `json:"score_breakdown,omitempty"`
	CreatedAt    string      `json:"created_at"`
	ReviewedAt   string      `json:"reviewed_at,omitempty"`
}

// 候选状态常量。
const (
	CandidatePending    = "待复核"
	CandidateStrong     = "强匹配"
	CandidateWeak       = "弱匹配"
	CandidateAccepted   = "已接受"
	CandidateRejected   = "已拒绝"
)

// ValidCandidateStatuses 有效候选状态集合。
var ValidCandidateStatuses = map[string]bool{
	CandidatePending:  true,
	CandidateStrong:   true,
	CandidateWeak:     true,
	CandidateAccepted: true,
	CandidateRejected: true,
}

// ReviewDecision 复核决定。
type ReviewDecision struct {
	ID          string `json:"id"`
	CandidateID string `json:"candidate_id"`
	EntryID     string `json:"entry_id"`
	PlaceID     string `json:"place_id"`
	Reviewer    string `json:"reviewer"`
	Verdict     string `json:"verdict"` // accept / reject / defer
	Note        string `json:"note,omitempty"`
	CreatedAt   string `json:"created_at"`
}

// 复核结论常量。
const (
	VerdictAccept = "accept"
	VerdictReject = "reject"
	VerdictDefer  = "defer"
)

// Dispute 争议：两个研究者对同一候选相反裁决。
type Dispute struct {
	ID          string `json:"id"`
	CandidateID string `json:"candidate_id"`
	EntryID     string `json:"entry_id"`
	PlaceID     string `json:"place_id"`
	ReviewerA   string `json:"reviewer_a"`
	VerdictA    string `json:"verdict_a"`
	ReviewerB   string `json:"reviewer_b"`
	VerdictB    string `json:"verdict_b"`
	Status      string `json:"status"` // open / resolved
	Resolution  string `json:"resolution,omitempty"`
	ResolvedBy  string `json:"resolved_by,omitempty"`
	CreatedAt   string `json:"created_at"`
	ResolvedAt  string `json:"resolved_at,omitempty"`
}

// 争议状态常量。
const (
	DisputeOpen     = "open"
	DisputeResolved = "resolved"
)

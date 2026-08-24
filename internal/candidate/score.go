// Package candidate 负责对齐候选的生成与评分。
//
// 评分由三部分组成：名称变体相似度（namesim）、层级连续性（hierarchy）、
// 邻接一致性（adjacency）。总分 = 加权和。
package candidate

import (
	"strings"

	"task190-toponymalign/internal/model"
)

// 评分权重。
const (
	WeightName      = 0.5
	WeightHierarchy = 0.3
	WeightAdjacency = 0.2

	// 强/弱匹配阈值。
	StrongThreshold = 0.70
	WeakThreshold   = 0.40
)

// ScoreInput 是评分所需的全部上下文。
type ScoreInput struct {
	EntryName      string   // 条目原始名
	Transcripts    []string // 转写读法
	EntryUnits     []string // 条目旧行政层级（低到高或高到低均可，评分前统一）
	EntryClues     []string // 条目邻接地物名
	PlaceName      string   // 候选现代地点名
	PlaceAliases   []string // 候选地点别名
	PlaceUnits     []string // 候选地点的行政层级路径
	PlaceNeighbors []string // 候选地点的邻接地物名
}

// Score 计算候选总分并返回分项。
func Score(in ScoreInput) (total, name, hier, adj float64, evidence []string, breakdown map[string]float64) {
	name = NameSimilarity(in.EntryName, in.Transcripts, in.PlaceName, in.PlaceAliases)
	hier = HierarchyContinuity(in.EntryUnits, in.PlaceUnits)
	adj = AdjacencyConsistency(in.EntryClues, in.PlaceNeighbors)

	total = WeightName*name + WeightHierarchy*hier + WeightAdjacency*adj

	evidence = BuildEvidence(in, name, hier, adj)
	// 分项明细的键必须与对应分项语义一一对应，避免写库与读回时错位。
	breakdown = map[string]float64{
		"name":      round3(name),
		"hierarchy": round3(hier),
		"adjacency": round3(adj),
		"total":     round3(total),
	}
	return round3(total), round3(name), round3(hier), round3(adj), evidence, breakdown
}

// Classify 按阈值把总分归为强匹配/弱匹配/待复核。
func Classify(total float64) string {
	switch {
	case total >= StrongThreshold:
		return model.CandidateStrong
	case total >= WeakThreshold:
		return model.CandidateWeak
	default:
		return model.CandidatePending
	}
}

// BuildEvidence 生成人类可读的证据描述。
func BuildEvidence(in ScoreInput, name, hier, adj float64) []string {
	var ev []string
	if name >= 0.6 {
		ev = append(ev, "名称变体匹配度较高："+in.EntryName+" ↔ "+in.PlaceName)
	} else if name >= 0.3 {
		ev = append(ev, "名称变体部分匹配（含转写/别名近似）")
	}
	if hier >= 0.6 {
		ev = append(ev, "行政层级连续：旧层级与目录路径吻合")
	} else if hier > 0 {
		ev = append(ev, "行政层级部分吻合")
	}
	if adj >= 0.6 {
		ev = append(ev, "邻接证据一致：邻接地物与现代邻接关系吻合")
	} else if adj > 0 {
		ev = append(ev, "邻接证据部分吻合")
	}
	if len(ev) == 0 {
		ev = append(ev, "暂无明显证据支持该候选")
	}
	return ev
}

// normalize 统一字符串用于比较：去空白、转小写、去标点。
func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= '\u4e00' && r <= '\u9fff': // 汉字保留
			b.WriteRune(r)
		}
	}
	return b.String()
}

// round3 保留 3 位小数。
func round3(f float64) float64 {
	return float64(int(f*1000+0.5)) / 1000
}

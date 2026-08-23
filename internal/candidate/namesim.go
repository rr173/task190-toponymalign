package candidate

import "strings"

// NameSimilarity 计算名称变体相似度。
//
// 考虑四种信号：
//  1. 规范化后完全一致 → 1.0
//  2. 条目转写（含异体字读法）与地点名/别名一致 → 0.9
//  3. 编辑距离接近（Levenshtein ≤ 2）→ 按距离衰减
//  4. 公共子串占比 → 0.3~0.7
//
// 返回 0~1 的分数，取四者中的最大值，但编辑距离与子串命中需要至少一次字符重合。
func NameSimilarity(entryName string, transcripts []string, placeName string, placeAliases []string) float64 {
	en := normalize(entryName)
	pn := normalize(placeName)
	if en == "" || pn == "" {
		return 0
	}
	if en == pn {
		return 1.0
	}

	best := 0.0

	// 候选侧名称集合：主名 + 别名
	cands := append([]string{pn}, normalizeAll(placeAliases)...)

	// 条目侧名称集合：原始名 + 转写
	entryNames := append([]string{en}, normalizeAll(transcripts)...)

	for _, en2 := range entryNames {
		for _, pn2 := range cands {
			if en2 == "" || pn2 == "" {
				continue
			}
			if en2 == pn2 {
				best = maxf(best, 0.9)
				continue
			}
			d := levenshtein(en2, pn2)
			// 编辑距离归一化
			maxLen := float64(max(len(en2), len(pn2)))
			if maxLen == 0 {
				continue
			}
			sim := 1.0 - float64(d)/maxLen
			if d <= 2 && sim > 0.6 {
				best = maxf(best, sim)
			}
			// 公共子串
			lcs := longestCommonSubstringLen(en2, pn2)
			if lcs >= 1 {
				sub := float64(lcs) / maxLen
				if sub > 0.4 {
					best = maxf(best, 0.3+0.4*sub)
				}
			}
		}
	}
	return round3(best)
}

// normalizeAll 批量规范化。
func normalizeAll(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, normalize(s))
	}
	return out
}

// levenshtein 计算编辑距离（经典 DP，按 rune 处理以正确支持中文）。
func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	prev := make([]int, lb+1)
	cur := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		cur[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min3(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[lb]
}

// longestCommonSubstringLen 返回最长公共子串长度（按 rune）。
func longestCommonSubstringLen(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 || lb == 0 {
		return 0
	}
	dp := make([][]int, la)
	maxLen := 0
	for i := 0; i < la; i++ {
		dp[i] = make([]int, lb)
		for j := 0; j < lb; j++ {
			if ra[i] == rb[j] {
				if i == 0 || j == 0 {
					dp[i][j] = 1
				} else {
					dp[i][j] = dp[i-1][j-1] + 1
				}
				if dp[i][j] > maxLen {
					maxLen = dp[i][j]
				}
			}
		}
	}
	return maxLen
}

// HierarchyContinuity 计算层级连续性。
//
// 条目旧层级（如“某府→某县”）与现代地点路径（如“某省→某市→某县”）
// 比较：从最细粒度向上，统计连续匹配的单位数。返回 0~1。
func HierarchyContinuity(entryUnits, placeUnits []string) float64 {
	if len(entryUnits) == 0 || len(placeUnits) == 0 {
		return 0
	}
	// 统一为从粗到细（level 0 = 最粗）
	eu := normalizeAll(entryUnits)
	pu := normalizeAll(placeUnits)

	// 从最细端（最后一个）向前匹配
	matched := 0
	i, j := len(eu)-1, len(pu)-1
	for i >= 0 && j >= 0 {
		if eu[i] == pu[j] || containsAny(pu[:j+1], eu[i]) {
			matched++
			i--
			j--
		} else {
			break
		}
	}
	if len(eu) == 0 {
		return 0
	}
	// 匹配数占条目层级数比例，同时考虑路径长度合理性
	ratio := float64(matched) / float64(len(eu))
	if matched > 0 {
		// 若至少匹配一级，且双方路径均非空，给 0.5 保底以上
		ratio = maxf(ratio, 0.5)
	}
	return round3(ratio)
}

// AdjacencyConsistency 计算邻接一致性：条目邻接地物名与现代地点邻接地物名的重合比例。
// 使用包含匹配（现代名称包含条目地物名即视为命中），容忍“长芦”↔“长芦镇”这类层级后缀差异。
func AdjacencyConsistency(entryClues, placeNeighbors []string) float64 {
	if len(entryClues) == 0 || len(placeNeighbors) == 0 {
		return 0
	}
	ec := normalizeAll(entryClues)
	pn := normalizeAll(placeNeighbors)
	hits := 0
	for _, c := range ec {
		if containsSub(pn, c) {
			hits++
		}
	}
	return round3(float64(hits) / float64(len(ec)))
}

// containsSub 判断 sub 是否为切片中任一元素（或任一元素的子串）。
func containsSub(list []string, sub string) bool {
	for _, s := range list {
		if s == sub || (len(sub) >= 1 && len(s) >= len(sub) && indexSub(s, sub) >= 0) {
			return true
		}
	}
	return false
}

// indexSub 返回 sub 在 s 中的首个下标，找不到返回 -1。
func indexSub(s, sub string) int {
	rs, rsub := []rune(s), []rune(sub)
	if len(rsub) == 0 || len(rs) < len(rsub) {
		return -1
	}
	for i := 0; i+len(rsub) <= len(rs); i++ {
		match := true
		for j := 0; j < len(rsub); j++ {
			if rs[i+j] != rsub[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// containsAny 判断 sub 是否等于切片任一元素。
func containsAny(list []string, sub string) bool {
	for _, s := range list {
		if s == sub {
			return true
		}
	}
	return false
}

func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func min3(a, b, c int) int {
	if a < b && a < c {
		return a
	}
	if b < c {
		return b
	}
	return c
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

var _ = strings.TrimSpace

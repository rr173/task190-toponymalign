package candidate

import "testing"

func TestNameSimilarity_Exact(t *testing.T) {
	got := NameSimilarity("沧州故城", nil, "沧州故城", nil)
	if got != 1.0 {
		t.Fatalf("完全一致应得 1.0，实际 %v", got)
	}
}

func TestNameSimilarity_Alias(t *testing.T) {
	// 转写命中别名 → 0.9
	got := NameSimilarity("沧州故城", []string{"沧州旧城"}, "沧州市", []string{"沧州旧城"})
	if got < 0.8 {
		t.Fatalf("转写命中别名应 ≥0.8，实际 %v", got)
	}
}

func TestNameSimilarity_Unrelated(t *testing.T) {
	got := NameSimilarity("沧州故城", nil, "南皮县", nil)
	if got > 0.3 {
		t.Fatalf("无关名称应低分，实际 %v", got)
	}
}

func TestLevenshtein(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"abc", "abc", 0},
		{"kitten", "sitting", 3},
		{"book", "back", 2},
	}
	for _, c := range cases {
		if got := levenshtein(c.a, c.b); got != c.want {
			t.Errorf("levenshtein(%q,%q)=%d 期望 %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLongestCommonSubstring(t *testing.T) {
	if got := longestCommonSubstringLen("沧州故城", "沧州旧城"); got != 2 {
		t.Fatalf("公共子串应为 2（沧州），实际 %d", got)
	}
}

func TestHierarchyContinuity(t *testing.T) {
	// 条目：府→州；目录：市→县（地名路径）→ 不全匹配
	got := HierarchyContinuity([]string{"河间府", "沧州"}, []string{"沧州市", "沧县"})
	if got < 0 {
		t.Fatalf("层级连续性不应为负：%v", got)
	}
}

func TestAdjacencyConsistency(t *testing.T) {
	got := AdjacencyConsistency([]string{"长芦", "南皮"}, []string{"长芦镇", "南皮县"})
	if got < 0.9 {
		t.Fatalf("两个邻接全命中应接近 1.0，实际 %v", got)
	}
	got0 := AdjacencyConsistency([]string{"甲村"}, []string{"乙镇"})
	if got0 != 0 {
		t.Fatalf("无命中应为 0，实际 %v", got0)
	}
}

func TestScoreWeights(t *testing.T) {
	in := ScoreInput{
		EntryName:      "沧州故城",
		Transcripts:    []string{"沧州旧城"},
		EntryUnits:     []string{"河间府", "沧州"},
		EntryClues:     []string{"长芦", "南皮"},
		PlaceName:      "沧州市",
		PlaceAliases:   []string{"沧州旧城"},
		PlaceUnits:     []string{"沧州市"},
		PlaceNeighbors: []string{"长芦镇", "南皮县"},
	}
	total, name, hier, adj, _, _ := Score(in)
	if total <= 0 || total > 1 {
		t.Fatalf("总分应在 (0,1]：%v", total)
	}
	if name < 0.8 {
		t.Fatalf("名称分应高：%v", name)
	}
	if hier < 0 || hier > 1 || adj < 0 || adj > 1 {
		t.Fatalf("分项越界：hier=%v adj=%v", hier, adj)
	}
}

func TestClassify(t *testing.T) {
	if got := Classify(0.9); got != "强匹配" {
		t.Fatalf("0.9 应为强匹配，实际 %s", got)
	}
	if got := Classify(0.5); got != "弱匹配" {
		t.Fatalf("0.5 应为弱匹配，实际 %s", got)
	}
	if got := Classify(0.2); got != "待复核" {
		t.Fatalf("0.2 应为待复核，实际 %s", got)
	}
}

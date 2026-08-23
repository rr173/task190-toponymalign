package mapentry

import (
	"testing"

	"task190-toponymalign/internal/model"
)

func TestFingerprint_Stable(t *testing.T) {
	a := Fingerprint("沧州故城", "嘉靖河间府志", "甲三", "明代")
	b := Fingerprint("沧州故城", "嘉靖河间府志", "甲三", "明代")
	if a != b {
		t.Fatalf("指纹应稳定：%s != %s", a, b)
	}
	c := Fingerprint("沧州故城", "嘉靖河间府志", "甲三", "清代")
	if a == c {
		t.Fatalf("不同时代指纹不应相同")
	}
}

func TestFingerprint_Length(t *testing.T) {
	fp := Fingerprint("x", "y", "z", "w")
	if len(fp) != 24 {
		t.Fatalf("指纹应为 24 个十六进制字符，实际 %d", len(fp))
	}
}

func TestSortedAdminUnits(t *testing.T) {
	// 乱序输入应输出按 level 排序
	units := SortedAdminUnits([]model.AdminLevel{
		{Level: 2, UnitName: "沧州"},
		{Level: 0, UnitName: "河间府"},
	})
	if len(units) != 2 || units[0] != "河间府" || units[1] != "沧州" {
		t.Fatalf("排序结果错误: %v", units)
	}
}

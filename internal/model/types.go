package model

import (
	"fmt"
	"time"
)

// 通用值与时间工具。

// Timestamp 返回当前 UTC 时间，格式化为 RFC3339 字符串。
func Timestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// NowMillis 返回当前毫秒时间戳。
func NowMillis() int64 {
	return time.Now().UnixMilli()
}

// sprintf 是 fmt.Sprintf 的薄包装，避免 errors.go 直接依赖 fmt。
func sprintf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

// KeyVal 用于构建统一的自检/统计 KV。
type KeyVal struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

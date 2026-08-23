package model

import (
	"crypto/rand"
	"encoding/hex"
	"sync/atomic"
)

var idCounter atomic.Uint64

// NewID 生成带前缀的唯一 ID：prefix-<时间戳><计数><随机8字节>。
func NewID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	n := idCounter.Add(1)
	return prefix + "-" + sprintf("%d-%d-%s", NowMillis(), n, hex.EncodeToString(b[:]))
}

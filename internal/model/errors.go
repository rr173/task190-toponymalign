package model

import "errors"

// 领域错误。所有业务错误统一由此处派生，HTTP 层据此映射状态码。
var (
	ErrNotFound          = errors.New("资源不存在")
	ErrConflict          = errors.New("状态冲突")
	ErrInvalidInput      = errors.New("输入不合法")
	ErrForbidden         = errors.New("操作被禁止")
	ErrDuplicate         = errors.New("重复提交")
	ErrCycle             = errors.New("检测到层级环")
	ErrNoEvidence        = errors.New("缺少证据")
	ErrSealed            = errors.New("条目已封存不可修改")
	ErrPublished         = errors.New("索引已发布不可直接编辑")
	ErrAlreadyAccepted   = errors.New("该条目已存在已接受的对齐候选")
	ErrEraMismatch       = errors.New("跨时代目录引用被拒绝")
	ErrUnsatisfied       = errors.New("候选未满足接受条件")
	ErrInconsistent      = errors.New("复核结论不一致")
)

// NotFoundf 构造带上下文的 ErrNotFound。
func NotFoundf(format string, args ...any) error {
	return wrapErr(ErrNotFound, format, args...)
}

// Conflictf 构造带上下文的 ErrConflict。
func Conflictf(format string, args ...any) error {
	return wrapErr(ErrConflict, format, args...)
}

// Invalidf 构造带上下文的 ErrInvalidInput。
func Invalidf(format string, args ...any) error {
	return wrapErr(ErrInvalidInput, format, args...)
}

// Forbiddenf 构造带上下文的 ErrForbidden。
func Forbiddenf(format string, args ...any) error {
	return wrapErr(ErrForbidden, format, args...)
}

// Publishedf 构造带上下文的 ErrPublished。
func Publishedf(format string, args ...any) error {
	return wrapErr(ErrPublished, format, args...)
}

func wrapErr(base error, format string, args ...any) error {
	if len(args) == 0 {
		return base
	}
	return &wrappedError{base: base, msg: sprintf(format, args...)}
}

type wrappedError struct {
	base error
	msg  string
}

func (w *wrappedError) Error() string { return w.msg }
func (w *wrappedError) Unwrap() error { return w.base }

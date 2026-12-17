package paging

import (
	"github.com/jiangbyte/light-gozero/common/errorx"
)

const (
	DefaultCurrent = int64(1)
	DefaultSize    = int64(10)
	MaxSize        = int64(100)
	MaxCurrent     = int64(10000)
)

// Resolve 应用分页默认值并校验参数。nil 表示调用方没有传该参数；显式传入的
// 0 不会被当作缺省值。
func Resolve(current, size *int64) (resolvedCurrent, resolvedSize int, err error) {
	resolvedCurrent, err = resolveValue(current, DefaultCurrent, "页码无效", MaxCurrent, "页码超出上限")
	if err != nil {
		return 0, 0, err
	}
	resolvedSize, err = resolveValue(size, DefaultSize, "每页条数无效", MaxSize, "每页条数超出上限")
	if err != nil {
		return 0, 0, err
	}
	return resolvedCurrent, resolvedSize, nil
}

func resolveValue(value *int64, defaultValue int64, invalidMessage string, max int64, maxMessage string) (int, error) {
	n := defaultValue
	if value != nil {
		n = *value
	}
	if n < 1 {
		return 0, errorx.New(400, invalidMessage)
	}
	if n > max {
		return 0, errorx.New(400, maxMessage)
	}
	return int(n), nil
}

// Offset 计算 SQL OFFSET。
func Offset(current, size int) int {
	return (current - 1) * size
}

// Pages 返回总页数；空结果没有页。
func Pages(total int64, size int) int64 {
	if total <= 0 || size <= 0 {
		return 0
	}
	return (total + int64(size) - 1) / int64(size)
}

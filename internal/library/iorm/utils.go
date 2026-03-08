package iorm

import (
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gutil"
)

// Like 返回 LIKE 模糊查询的值（两边模糊匹配 %val%）
// 如果 val 为空，则返回空字符串，配合 OmitEmptyWhere() 可自动过滤该条件
func Like(val any) string {
	str := gconv.String(val)
	if gutil.IsEmpty(str) {
		return ""
	}
	return "%" + str + "%"
}

// LikeLeft 返回 LIKE 左模糊查询的值（左侧模糊匹配 %val）
// 如果 val 为空，则返回空字符串，配合 OmitEmptyWhere() 可自动过滤该条件
func LikeLeft(val any) string {
	str := gconv.String(val)
	if gutil.IsEmpty(str) {
		return ""
	}
	return "%" + str
}

// LikeRight 返回 LIKE 右模糊查询的值（右侧模糊匹配 val%）
// 如果 val 为空，则返回空字符串，配合 OmitEmptyWhere() 可自动过滤该条件
func LikeRight(val any) string {
	str := gconv.String(val)
	if gutil.IsEmpty(str) {
		return ""
	}
	return str + "%"
}

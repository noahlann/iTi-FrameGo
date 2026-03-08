package handler

import "github.com/gogf/gf/v2/database/gdb"

// Option 预处理选项
type Option struct {
	FilterScope  bool // 过滤数据权限
	ForceCache   bool // 强制缓存
	FilterTenant bool // 过滤多租户权限
}

// DefaultOption 默认预处理选项
var DefaultOption = &Option{
	FilterScope: true,
}

func Model(m *gdb.Model, opt ...*Option) *gdb.Model {
	var option *Option
	if len(opt) > 0 {
		option = opt[0]
	} else {
		option = DefaultOption
	}
	if option.FilterScope {
		m = m.Handler(DataScopeHandler)
	}
	if option.ForceCache {
		m = m.Handler(ForceCache)
	}
	// if option.FilterTenant {
	// 	m = m.Handler(FilterTenant)
	// }
	return m
}

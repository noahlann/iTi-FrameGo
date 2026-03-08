package basedto

import "github.com/gogf/gf/v2/util/gconv"

// 选择器列表，用于指定多个选择器
type Selects []*Select

// 选择器，用于指定选择字段和选择值
type Select struct {
	Value    any    `json:"value" dc:"选择值"`
	Label    string `json:"label" dc:"选择标签"`
	Name     string `json:"name" dc:"选择名称"`
	Disabled bool   `json:"disabled" dc:"是否禁用"`
}

// 实现长度接口
func (p Selects) Len() int {
	return len(p)
}

// 实现交换接口
func (p Selects) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

// 实现排序接口
func (p Selects) Less(i, j int) bool {
	return gconv.Int64(p[j].Value) > gconv.Int64(p[i].Value)
}

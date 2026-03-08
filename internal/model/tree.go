package model

import "iTi-FrameGo/internal/model/entity"

// DefaultTree 默认树表字段
type DefaultTree struct {
	Id    string `json:"id" description:"ID"`     // ID
	Pid   string `json:"pid" description:"父ID"`   // 父ID
	Path  string `json:"path" description:"路径枚举"` // 路径枚举（如: /1/2/3/）
	Depth int    `json:"depth" description:"深度"`  // 深度（从0开始，根节点深度为0）
}

// TreeMenu 菜单树
// 方案3示例：使用嵌入基类（需要在外部实现接口）
// 方案4示例：使用函数式选项（推荐，无需修改此结构体）
type TreeMenu struct {
	entity.SysMenu
	Children []*TreeMenu `json:"children"`
}

package itree

// TreeNodeBuilder 树节点构建器接口
type TreeNodeBuilder interface {
	GetId() any
	GetPid() any
	GetChildren() []TreeNodeBuilder
	SetChildren(children []TreeNodeBuilder)
}

// BaseTreeNode 树节点基础实现，可嵌入到用户结构体中
type BaseTreeNode struct {
	TreeNodeId       any
	TreeNodePid      any
	TreeNodeChildren []TreeNodeBuilder
}

func (b *BaseTreeNode) GetId() any                             { return b.TreeNodeId }
func (b *BaseTreeNode) GetPid() any                            { return b.TreeNodePid }
func (b *BaseTreeNode) GetChildren() []TreeNodeBuilder         { return b.TreeNodeChildren }
func (b *BaseTreeNode) SetChildren(children []TreeNodeBuilder) { b.TreeNodeChildren = children }

// TreeOption 树构建选项
type TreeOption[T any] struct {
	IdGetter       func(T) any
	PidGetter      func(T) any
	ChildrenGetter func(T) []T
	ChildrenSetter func(T, []T)
}

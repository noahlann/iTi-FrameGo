package itree

import (
	"context"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/utility/tree"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
)

// GetTreeWithType 获取树结构（基于类型，T 需实现 TreeNodeBuilder 接口）
// 注意：由于 Go 不支持方法泛型，此函数作为独立函数提供
func GetTreeWithType[T TreeNodeBuilder](ctx context.Context, dao iorm.DaoInstance, treeDao *TreeDao, rootPid any) ([]T, error) {
	if err := treeDao.validateTreeFields(ctx, dao); err != nil {
		return nil, err
	}

	var allNodes []T
	if err := dao.Ctx(ctx).OrderAsc(treeDao.config.DepthField).OrderAsc(treeDao.config.IdField).Scan(&allNodes); err != nil {
		return nil, gerror.Wrap(err, "查询所有节点失败")
	}

	if len(allNodes) == 0 {
		return []T{}, nil
	}

	nodeMap := make(map[string]T, len(allNodes))
	for _, node := range allNodes {
		nodeMap[gconv.String(node.GetId())] = node
		node.SetChildren([]TreeNodeBuilder{})
	}

	rootPidStr := tree.NormalizeRootPid(rootPid)
	var rootNodes []T
	for _, node := range allNodes {
		pidStr := gconv.String(node.GetPid())
		if tree.IsRootNode(pidStr, rootPidStr) {
			rootNodes = append(rootNodes, node)
		} else if parent, ok := nodeMap[pidStr]; ok {
			parent.SetChildren(append(parent.GetChildren(), node))
		}
	}

	return rootNodes, nil
}

// GetTreeWithOptions 获取树结构（函数式选项模式）
// 注意：由于 Go 不支持方法泛型，此函数作为独立函数提供
func GetTreeWithOptions[T any](ctx context.Context, dao iorm.DaoInstance, treeDao *TreeDao, rootPid any, opts ...func(*TreeOption[T])) ([]T, error) {
	if err := treeDao.validateTreeFields(ctx, dao); err != nil {
		return nil, err
	}

	option := &TreeOption[T]{}
	for _, opt := range opts {
		opt(option)
	}

	if option.IdGetter == nil || option.PidGetter == nil || option.ChildrenSetter == nil {
		return nil, gerror.New("必须提供 WithIdGetter、WithPidGetter 和 WithChildrenSetter 选项")
	}

	var allNodes []T
	if err := dao.Ctx(ctx).OrderAsc(treeDao.config.DepthField).OrderAsc(treeDao.config.IdField).Scan(&allNodes); err != nil {
		return nil, gerror.Wrap(err, "查询所有节点失败")
	}

	if len(allNodes) == 0 {
		return []T{}, nil
	}

	nodeMap := make(map[string]T, len(allNodes))
	for _, node := range allNodes {
		nodeMap[gconv.String(option.IdGetter(node))] = node
		option.ChildrenSetter(node, []T{})
	}

	rootPidStr := tree.NormalizeRootPid(rootPid)
	var rootNodes []T
	for _, node := range allNodes {
		pidStr := gconv.String(option.PidGetter(node))
		if tree.IsRootNode(pidStr, rootPidStr) {
			rootNodes = append(rootNodes, node)
		} else if parent, ok := nodeMap[pidStr]; ok {
			var children []T
			if option.ChildrenGetter != nil {
				children = option.ChildrenGetter(parent)
			}
			option.ChildrenSetter(parent, append(children, node))
		}
	}

	return rootNodes, nil
}

package itree

// 使用示例文件
// 本文件仅用于展示如何使用 TreeDao，实际使用时请参考以下示例

/*
import (
	"context"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/iorm/isort"
	"iTi-FrameGo/internal/library/iorm/itree"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// ==================== 基础操作示例 ====================

// 示例1: 使用默认配置创建树DAO（使用 For() 绑定 DAO）
func Example1_CreateNode(ctx context.Context) error {
	// 使用 For() 绑定 DAO，后续调用无需重复传入 dao
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)

	// 创建根节点
	rootId, err := treeDao.Create(ctx, &do.SysMenu{
		Name: "系统管理",
		Type: "menu",
	}, "")
	if err != nil {
		return err
	}

	// 创建子节点
	childId, err := treeDao.Create(ctx, &do.SysMenu{
		Name: "用户管理",
		Type: "menu",
	}, rootId)
	if err != nil {
		return err
	}

	// 创建孙子节点
	_, err = treeDao.Create(ctx, &do.SysMenu{
		Name: "用户列表",
		Type: "menu",
	}, childId)
	return err
}

// 示例2: 使用自定义配置
func Example2_CustomConfig(ctx context.Context) error {
	config := itree.DefaultTreeConfig().
		WithIdField("menu_id").
		WithPidField("parent_id").
		WithPathField("tree_path").
		WithDepthField("level")

	treeDao := itree.NewTreeDaoWithConfig(config)
	_, err := treeDao.Create(ctx, &dao.SysMenu, &do.SysMenu{
		Name: "菜单",
	}, "")
	return err
}

// 示例2.1: 使用 sort hook（按 pid 分组自动设置 sort 值）
func Example2_1_CreateWithSortHook(ctx context.Context) error {
	// 导入 isort 包
	// import "iTi-FrameGo/internal/library/iorm/isort"

	// 创建 sort hook，按 pid 分组设置 sort 值
	sortHook := isort.NewSortHookWithDataExtractor(nil, func(data any) func(*gdb.Model) *gdb.Model {
		dataMap := gconv.Map(data)
		if pid, ok := dataMap["pid"]; ok && pid != nil && pid != "" && pid != "0" {
			return func(m *gdb.Model) *gdb.Model {
				return m.Where("pid", pid)
			}
		}
		// pid 为空或根节点时，无条件（所有根节点共享 sort 序列）
		return nil
	})

	treeDao := itree.NewTreeDao().For(&dao.SysMenu)

	// 使用 CreateAutoSort 创建节点，传入 sort hook 会自动设置 sort 值
	rootId, err := treeDao.CreateAutoSort(ctx, &do.SysMenu{
		Name: "系统管理",
		Type: "menu",
	}, "", sortHook)
	if err != nil {
		return err
	}

	// 创建子节点时，会自动在同级（相同 pid）中设置递增的 sort 值
	_, err = treeDao.CreateAutoSort(ctx, &do.SysMenu{
		Name: "用户管理",
		Type: "menu",
	}, rootId, sortHook)
	return err
}

// 示例3: 更新节点（包括移动节点）
func Example3_UpdateNode(ctx context.Context, menuId any, newPid any) error {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.Update(ctx, menuId, g.Map{
		"name": "新名称",
		"sort": 100,
	}, newPid)
}

// 示例4: 移动节点
func Example4_MoveNode(ctx context.Context, menuId any, newPid any) error {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.Move(ctx, menuId, newPid)
}

// 示例5: 删除节点及所有子孙
func Example5_DeleteNode(ctx context.Context, menuId any) error {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.Delete(ctx, menuId)
}

// 示例6: 删除节点但保留子孙（移动到父级）
func Example6_DeleteWithMove(ctx context.Context, menuId any) error {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.DeleteWithMove(ctx, menuId)
}

// ==================== 查询操作示例 ====================

// 示例7: 获取树结构（返回 g.Map）
func Example7_GetTree(ctx context.Context) ([]g.Map, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.GetTree(ctx, "")
}

// 示例8: 获取所有后代节点
func Example8_GetDescendants(ctx context.Context, menuId any) ([]g.Map, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.GetDescendants(ctx, menuId)
}

// 示例9: 获取所有祖先节点
func Example9_GetAncestors(ctx context.Context, menuId any) ([]g.Map, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.GetAncestors(ctx, menuId)
}

// 示例10: 获取节点路径
func Example10_GetPath(ctx context.Context, menuId any) ([]g.Map, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.GetPath(ctx, menuId)
}

// 示例11: 判断节点关系
func Example11_CheckRelation(ctx context.Context, ancestorId, descendantId any) (bool, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.IsAncestor(ctx, ancestorId, descendantId)
}

// 示例12: 获取直接子节点
func Example12_GetChildren(ctx context.Context, menuId any) ([]g.Map, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.GetChildren(ctx, menuId)
}

// 示例13: 获取父节点
func Example13_GetParent(ctx context.Context, menuId any) (g.Map, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.GetParent(ctx, menuId)
}

// 示例14: 获取兄弟节点
func Example14_GetSiblings(ctx context.Context, menuId any) ([]g.Map, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.GetSiblings(ctx, menuId)
}

// 示例15: 获取根节点
func Example15_GetRoot(ctx context.Context, menuId any) (g.Map, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.GetRoot(ctx, menuId)
}

// 示例16: 获取节点深度
func Example16_GetDepth(ctx context.Context, menuId any) (int, error) {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return treeDao.GetDepth(ctx, menuId)
}

// ==================== 类型安全的树构建示例 ====================

// 示例17: 获取树结构（方案1：接口方式，使用 util 函数）
func Example17_GetTreeWithType(ctx context.Context) ([]*model.TreeMenu, error) {
	treeDao := itree.NewTreeDao()
	// 注意：GetTreeWithType 是独立函数，位于 util.go 中
	return itree.GetTreeWithType[*model.TreeMenu](ctx, &dao.SysMenu, treeDao, "")
}

// 示例18: 获取树结构（方案3：嵌入基类）
// TreeMenuWithBase 使用 BaseTreeNode 嵌入的菜单树结构
type TreeMenuWithBase struct {
	entity.SysMenu
	itree.BaseTreeNode
	Children []*TreeMenuWithBase `json:"children"`
}

// 实现 TreeNodeBuilder 接口（方案3：使用嵌入基类）
func (m *TreeMenuWithBase) GetId() any {
	return m.Id
}

func (m *TreeMenuWithBase) GetPid() any {
	return m.Pid
}

func (m *TreeMenuWithBase) GetChildren() []itree.TreeNodeBuilder {
	return m.BaseTreeNode.GetChildren()
}

func (m *TreeMenuWithBase) SetChildren(children []itree.TreeNodeBuilder) {
	m.BaseTreeNode.SetChildren(children)
	m.Children = make([]*TreeMenuWithBase, len(children))
	for i, child := range children {
		m.Children[i] = child.(*TreeMenuWithBase)
	}
}

func Example18_GetTreeWithBaseNode(ctx context.Context) ([]*TreeMenuWithBase, error) {
	treeDao := itree.NewTreeDao()
	return itree.GetTreeWithType[*TreeMenuWithBase](ctx, &dao.SysMenu, treeDao, "")
}

// 示例19: 获取树结构（方案4：函数式选项，推荐！使用 util 函数）
func Example19_GetTreeWithOptions(ctx context.Context) ([]*model.TreeMenu, error) {
	treeDao := itree.NewTreeDao()
	// 注意：GetTreeWithOptions 是独立函数，位于 util.go 中
	// 无需修改模型，只需提供 getter/setter 函数
	return itree.GetTreeWithOptions[*model.TreeMenu](ctx, &dao.SysMenu, treeDao, "",
		itree.WithIdGetter[*model.TreeMenu](func(n *model.TreeMenu) any { return n.Id }),
		itree.WithPidGetter[*model.TreeMenu](func(n *model.TreeMenu) any { return n.Pid }),
		itree.WithChildrenGetter[*model.TreeMenu](func(n *model.TreeMenu) []*model.TreeMenu { return n.Children }),
		itree.WithChildrenSetter[*model.TreeMenu](func(n *model.TreeMenu, children []*model.TreeMenu) { n.Children = children }),
	)
}

// 方案4的简化版本（提取为辅助函数）
func getMenuId(n *model.TreeMenu) any { return n.Id }
func getMenuPid(n *model.TreeMenu) any { return n.Pid }
func getMenuChildren(n *model.TreeMenu) []*model.TreeMenu { return n.Children }
func setMenuChildren(n *model.TreeMenu, children []*model.TreeMenu) { n.Children = children }

func Example19_Simplified(ctx context.Context) ([]*model.TreeMenu, error) {
	treeDao := itree.NewTreeDao()
	return itree.GetTreeWithOptions[*model.TreeMenu](ctx, &dao.SysMenu, treeDao, "",
		itree.WithIdGetter[*model.TreeMenu](getMenuId),
		itree.WithPidGetter[*model.TreeMenu](getMenuPid),
		itree.WithChildrenGetter[*model.TreeMenu](getMenuChildren),
		itree.WithChildrenSetter[*model.TreeMenu](setMenuChildren),
	)
}

// ==================== 事务使用示例 ====================

// 示例20: 在事务中使用
func Example20_Transaction(ctx context.Context) error {
	treeDao := itree.NewTreeDao().For(&dao.SysMenu)
	return dao.SysMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		id1, err := treeDao.Create(ctx, &do.SysMenu{Name: "菜单1"}, "")
		if err != nil {
			return err
		}

		_, err = treeDao.Create(ctx, &do.SysMenu{Name: "菜单2"}, id1)
		if err != nil {
			return err
		}

		return treeDao.Move(ctx, id1, "")
	})
}

// ==================== 方案对比 ====================
// 方案1：接口方式
// 优点：性能最好，类型安全
// 缺点：需要实现4个接口方法

// 方案3：嵌入基类
// 优点：减少样板代码，BaseTreeNode 提供基础实现
// 缺点：仍需要实现接口，但代码更少
// 适用：需要多个树结构，可以复用 BaseTreeNode

// 方案4：函数式选项（推荐！）
// 优点：无需修改模型结构、无需实现接口、最灵活、类型安全、高性能
// 缺点：调用时参数稍多（但可以提取为辅助函数）
// 适用：不想修改模型结构，或者需要灵活配置的场景
*/

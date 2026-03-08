package isort

// 使用示例文件
// 本文件仅用于展示如何使用 isort 包，实际使用时请参考以下示例

/*
import (
	"context"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/iorm/isort"
	"iTi-FrameGo/internal/model/do"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// ==================== 基础操作示例 ====================

// 示例1: 手动获取sort值并插入
func Example1_ManualGetSort(ctx context.Context) error {
	// 获取下一个sort值（无条件）
	nextSort, err := isort.GetNextSort(ctx, &dao.SysMenu, nil, nil)
	if err != nil {
		return err
	}

	// 使用获取的sort值插入数据
	_, err = dao.SysMenu.Ctx(ctx).Data(&do.SysMenu{
		Name: "菜单1",
		Sort: nextSort,
	}).Insert()
	return err
}

// 示例2: 手动获取sort值并插入
func Example2_ManualGetSort(ctx context.Context) error {
	// 获取下一个sort值（无条件）
	nextSort, err := isort.GetNextSort(ctx, &dao.SysMenu, nil, nil)
	if err != nil {
		return err
	}

	// 使用获取的sort值插入数据
	_, err = dao.SysMenu.Ctx(ctx).Data(&do.SysMenu{
		Name: "菜单1",
		Sort: nextSort,
	}).Insert()
	return err
}

// 示例2b: 使用Hook自动设置sort值（推荐方式 - 使用默认Hook）
func Example2b_UseHook(ctx context.Context) error {
	// 使用默认Hook（默认配置，无条件），直接使用变量，无需传入dao
	// Hook会自动从 in.Table 获取表名
	_, err := dao.SysMenu.Ctx(ctx).Hook(isort.DefaultSortHook).Data(&do.SysMenu{
		Name: "菜单1",
		Type: "menu",
	}).Insert()
	return err
}

// 示例2b1: 使用Hook自动设置sort值（自定义配置）
func Example2b1_UseHookWithOption(ctx context.Context) error {
	// 需要自定义配置时，使用NewSortHook（无需传入dao）
	hook := isort.NewSortHook(isort.SortHookOption{
		Config:       nil,  // 使用默认配置
		WhereBuilder: nil,  // 无条件
	})

	// 使用带Hook的Model插入数据，sort值会自动设置
	_, err := dao.SysMenu.Ctx(ctx).Hook(hook).Data(&do.SysMenu{
		Name: "菜单1",
		Type: "menu",
	}).Insert()
	return err
}

// 示例2c: 使用Hook自动设置sort值（按pid条件）
func Example2c_UseHookWithPid(ctx context.Context) error {
	// 创建Hook，按pid条件获取sort值
	// 使用 NewSortHookWithDataExtractor 辅助函数，从插入数据中提取pid条件
	hook := isort.NewSortHookWithDataExtractor(nil, func(data any) func(*gdb.Model) *gdb.Model {
		dataMap := gconv.Map(data)
		if pid, ok := dataMap["pid"]; ok && pid != nil {
			return func(m *gdb.Model) *gdb.Model {
				return m.Where("pid", pid)
			}
		}
		return nil
	})

	// 插入数据，会自动根据pid获取sort值
	_, err := dao.SysMenu.Ctx(ctx).Hook(hook).Data(&do.SysMenu{
		Pid:  "1",
		Name: "子菜单",
		Type: "menu",
	}).Insert()
	return err
}

// 示例2d: 使用Hook自动设置sort值（自定义配置）
func Example2d_UseHookWithCustomConfig(ctx context.Context) error {
	// 自定义配置
	config := isort.DefaultSortConfig().WithSortField("sort_order")

	// 创建Hook（无需传入dao）
	hook := isort.NewSortHook(isort.SortHookOption{
		Config:       config,
		WhereBuilder: nil,
	})

	// 插入数据
	_, err := dao.SysMenu.Ctx(ctx).Hook(hook).Data(&do.SysMenu{
		Name: "菜单1",
		Type: "menu",
	}).Insert()
	return err
}

// 示例3: 使用自定义配置
func Example3_CustomConfig(ctx context.Context) error {
	config := isort.DefaultSortConfig().
		WithSortField("sort_order").
		WithIdField("menu_id").
		WithStartValue(1)

	nextSort, err := isort.GetNextSort(ctx, &dao.SysMenu, nil, config)
	if err != nil {
		return err
	}

	_, err = dao.SysMenu.Ctx(ctx).Data(&do.SysMenu{
		Name: "菜单1",
		Sort: nextSort,
	}).Insert()
	return err
}

// ==================== 条件查询示例 ====================

// 示例4: 按pid获取sort值（同一父级下的排序）
func Example4_GetSortWithPid(ctx context.Context, pid any) error {
	// 获取指定pid下的下一个sort值
	// 使用函数构建where条件，保持条件顺序，有利于索引使用
	whereBuilder := func(m *gdb.Model) *gdb.Model {
		return m.Where("pid", pid)
	}
	nextSort, err := isort.GetNextSort(ctx, &dao.SysMenu, whereBuilder, nil)
	if err != nil {
		return err
	}

	// 插入数据
	_, err = dao.SysMenu.Ctx(ctx).Data(&do.SysMenu{
		Pid:  pid,
		Name: "子菜单",
		Sort: nextSort,
	}).Insert()
	return err
}

// 示例5: 按多个条件获取sort值
func Example5_GetSortWithMultipleConditions(ctx context.Context) error {
	// 获取指定pid和status下的下一个sort值
	// 使用函数构建where条件，可以控制条件顺序，优先使用索引字段
	whereBuilder := func(m *gdb.Model) *gdb.Model {
		return m.Where("pid", "1").Where("status", 1)
	}
	nextSort, err := isort.GetNextSort(ctx, &dao.SysMenu, whereBuilder, nil)
	if err != nil {
		return err
	}

	_, err = dao.SysMenu.Ctx(ctx).Data(&do.SysMenu{
		Pid:    "1",
		Status: 1,
		Name:   "菜单",
		Sort:   nextSort,
	}).Insert()
	return err
}

// ==================== 拖拽排序示例 ====================

// 示例6: 交换两个节点的sort值（简单交换模式）
func Example6_SwapSort(ctx context.Context, id1, id2 any) error {
	// 交换两个记录的sort值
	return isort.SwapSort(ctx, &dao.SysMenu, id1, id2, nil)
}

// 示例7: 移动到指定位置（复杂移动模式）
func Example7_MoveToPosition(ctx context.Context, id any, targetSort int) error {
	// 将记录移动到指定的sort位置
	// 其他记录的sort值会自动调整（无条件，全表范围）
	return isort.MoveToPosition(ctx, &dao.SysMenu, id, targetSort, nil, nil)
}

// 示例8: 在同一pid下移动（限制移动范围）
func Example8_MoveToPositionWithPid(ctx context.Context, id any, targetSort int, pid any) error {
	// 只在同一pid下移动，不影响其他pid的记录
	// 使用函数构建where条件，保持条件顺序
	whereBuilder := func(m *gdb.Model) *gdb.Model {
		return m.Where("pid", pid)
	}
	return isort.MoveToPosition(ctx, &dao.SysMenu, id, targetSort, whereBuilder, nil)
}

// ==================== 与itree结合使用示例 ====================

// 示例9: 在创建树节点时自动设置sort值
func Example9_CreateTreeNodeWithSort(ctx context.Context, pid any) error {
	// 使用itree创建节点
	import "iTi-FrameGo/internal/library/iorm/itree"

	treeDao := itree.NewTreeDao().For(&dao.SysMenu)

	// 先获取sort值（按pid条件）
	whereBuilder := func(m *gdb.Model) *gdb.Model {
		return m.Where("pid", pid)
	}
	nextSort, err := isort.GetNextSort(ctx, &dao.SysMenu, whereBuilder, nil)
	if err != nil {
		return err
	}

	// 创建节点（itree会自动设置path和depth）
	data := &do.SysMenu{
		Name: "菜单",
		Sort: nextSort,
	}

	id, err := treeDao.Create(ctx, data, pid)
	if err != nil {
		return err
	}

	// 如果需要，可以更新sort值
	// 注意：itree.Create已经插入了数据，所以这里不需要再插入
	_ = id
	return nil
}

// 示例10: 在更新树节点时保持sort值
func Example10_UpdateTreeNodeWithSort(ctx context.Context, id any, newPid any) error {
	import "iTi-FrameGo/internal/library/iorm/itree"

	treeDao := itree.NewTreeDao().For(&dao.SysMenu)

	// 获取新pid下的sort值
	whereBuilder := func(m *gdb.Model) *gdb.Model {
		return m.Where("pid", newPid)
	}
	nextSort, err := isort.GetNextSort(ctx, &dao.SysMenu, whereBuilder, nil)
	if err != nil {
		return err
	}

	// 更新节点（包括移动和更新sort值）
	return treeDao.Update(ctx, id, g.Map{
		"sort": nextSort,
	}, newPid)
}

// ==================== 完整工作流示例 ====================

// 示例11: 完整的菜单管理流程
func Example11_CompleteMenuWorkflow(ctx context.Context) error {
	// 1. 创建根菜单（使用默认Hook）
	hook := isort.DefaultSortHook(&dao.SysMenu)
	rootId, err := dao.SysMenu.Ctx(ctx).Hook(hook).Data(&do.SysMenu{
		Name: "系统管理",
		Type: "menu",
	}).InsertAndGetId()
	if err != nil {
		return err
	}

	// 2. 创建子菜单（在同一父级下自动排序，使用Hook）
	hook := isort.NewSortHookWithDataExtractor(nil, func(data any) func(*gdb.Model) *gdb.Model {
		dataMap := gconv.Map(data)
		if pid, ok := dataMap["pid"]; ok {
			return func(m *gdb.Model) *gdb.Model {
				return m.Where("pid", pid)
			}
		}
		return nil
	})
	childId, err := dao.SysMenu.Ctx(ctx).Hook(hook).Data(&do.SysMenu{
		Name: "用户管理",
		Type: "menu",
		Pid:  rootId,
	}).InsertAndGetId()
	if err != nil {
		return err
	}

	// 3. 拖拽排序：交换两个菜单的位置
	err = isort.SwapSort(ctx, &dao.SysMenu, rootId, childId, nil)
	if err != nil {
		return err
	}

	// 4. 移动到指定位置
	err = isort.MoveToPosition(ctx, &dao.SysMenu, childId, 0, nil, nil)
	if err != nil {
		return err
	}

	return nil
}

// ==================== 性能优化建议 ====================

// 1. 确保sort字段有索引
// CREATE INDEX idx_sort ON sys_menu(sort);
// CREATE INDEX idx_pid_sort ON sys_menu(pid, sort);  // 如果按pid查询

// 2. 在高并发场景下，使用事务可以保证sort值的唯一性
// 3. 如果数据量很大，考虑使用分区表或分库分表
// 4. 定期清理删除的记录，避免sort值不连续（可选，不影响功能）
*/

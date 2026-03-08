package isort

import (
	"context"
	"iTi-FrameGo/internal/library/iorm"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// GetNextSort 获取下一个可用的 sort 值（缺失的最小值）
// ctx: 上下文
// dao: DAO实例
// whereBuilder: 查询条件构建函数（nil表示无条件）
//   - 函数接收 *gdb.Model，返回构建好条件的 *gdb.Model
//   - 例如：func(m *gdb.Model) *gdb.Model { return m.Where("pid", pid) }
//
// config: 排序配置（nil表示使用默认配置）
// 返回值：下一个可用的sort值
//
// 算法说明：
// - 如果sort值为 1,3,4,5，返回 2（第一个缺失的值）
// - 如果sort值为 1,2,3，返回 4（最大值+1）
// - 如果表为空，返回 startValue
func GetNextSort(ctx context.Context, dao iorm.DaoInstance, whereBuilder func(*gdb.Model) *gdb.Model, config *SortConfig) (int, error) {
	if config == nil {
		config = DefaultSortConfig()
	}

	// 构建基础查询
	m := dao.Ctx(ctx)

	// 应用where条件
	if whereBuilder != nil {
		m = whereBuilder(m)
	}

	// 检查表是否为空
	count, err := m.Count()
	if err != nil {
		return 0, gerror.Wrap(err, "查询记录数失败")
	}

	if count == 0 {
		return config.StartValue, nil
	}

	// 使用事务和锁保证并发安全
	var nextSort int
	err = dao.Ctx(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		txModel := dao.Ctx(ctx).TX(tx)
		sortField := config.SortField

		// 构建基础查询模型
		baseModel := txModel
		if whereBuilder != nil {
			baseModel = whereBuilder(baseModel)
		}

		// 方案：使用二分查找+COUNT（极致性能，O(log n)时间复杂度）
		// 1. 获取数据范围和总数
		var minSort, maxSort gdb.Value

		// 获取最小值（使用索引，极快）
		err := baseModel.
			Fields("COALESCE(MIN("+sortField+"), "+gconv.String(config.StartValue)+")").
			Where(sortField+">=", config.StartValue).
			LockUpdate().
			Scan(&minSort)
		if err != nil {
			return gerror.Wrap(err, "查询最小sort值失败")
		}

		// 获取最大值（使用索引，极快）
		err = baseModel.
			Fields("COALESCE(MAX("+sortField+"), "+gconv.String(config.StartValue-1)+")").
			Where(sortField+">=", config.StartValue).
			LockUpdate().
			Scan(&maxSort)
		if err != nil {
			return gerror.Wrap(err, "查询最大sort值失败")
		}

		// 获取总数（使用索引COUNT，极快）
		total, err := baseModel.
			Where(sortField+">=", config.StartValue).
			LockUpdate().
			Count()
		if err != nil {
			return gerror.Wrap(err, "查询记录数失败")
		}

		minVal := minSort.Int()
		maxVal := maxSort.Int()

		// 如果没有记录，直接返回startValue
		if total == 0 {
			nextSort = config.StartValue
			return nil
		}

		// 2. 二分查找缺失的最小值
		// 如果所有值都连续，应该满足：maxVal - minVal + 1 == total
		expectedRange := maxVal - minVal + 1
		if expectedRange == total {
			// 所有值都连续，返回maxVal + 1
			nextSort = maxVal + 1
			return nil
		}

		// 二分查找第一个缺失的值
		left := minVal
		right := maxVal

		for left <= right {
			mid := (left + right) / 2

			// COUNT查询：统计 <= mid 的记录数（利用索引，极快）
			countModel := baseModel
			count, err := countModel.
				Where(sortField+">=", config.StartValue).
				Where(sortField+"<=", mid).
				LockUpdate().
				Count()
			if err != nil {
				return gerror.Wrap(err, "COUNT查询失败")
			}

			// 计算期望的记录数
			expectedCount := mid - config.StartValue + 1

			if count < expectedCount {
				// 缺失值在左半区间 [left, mid-1]
				right = mid - 1
			} else {
				// 缺失值在右半区间 [mid+1, right]
				left = mid + 1
			}
		}

		// left 就是第一个缺失的值
		nextSort = left
		return nil
	})

	if err != nil {
		return 0, err
	}

	return nextSort, nil
}

// SwapSort 交换两个节点的 sort 值（简单交换模式）
// ctx: 上下文
// dao: DAO实例
// id1: 第一个记录的ID
// id2: 第二个记录的ID
// config: 排序配置（nil表示使用默认配置）
func SwapSort(ctx context.Context, dao iorm.DaoInstance, id1, id2 any, config *SortConfig) error {
	if config == nil {
		config = DefaultSortConfig()
	}

	// 使用事务保证原子性
	return dao.Ctx(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		txModel := dao.Ctx(ctx).TX(tx)

		// 获取两条记录的sort值（使用LockUpdate()锁定）
		var record1, record2 g.Map

		// 使用LockUpdate()方法锁定记录
		err := txModel.Where(config.IdField, id1).LockUpdate().Scan(&record1)
		if err != nil {
			return gerror.Wrapf(err, "查询记录1失败，ID: %v", id1)
		}
		if len(record1) == 0 {
			return gerror.Newf("记录1不存在，ID: %v", id1)
		}

		err = txModel.Where(config.IdField, id2).LockUpdate().Scan(&record2)
		if err != nil {
			return gerror.Wrapf(err, "查询记录2失败，ID: %v", id2)
		}
		if len(record2) == 0 {
			return gerror.Newf("记录2不存在，ID: %v", id2)
		}

		sort1 := gconv.Int(record1[config.SortField])
		sort2 := gconv.Int(record2[config.SortField])

		// 交换sort值
		_, err = txModel.Where(config.IdField, id1).Data(g.Map{config.SortField: sort2}).Update()
		if err != nil {
			return gerror.Wrapf(err, "更新记录1的sort值失败，ID: %v", id1)
		}

		_, err = txModel.Where(config.IdField, id2).Data(g.Map{config.SortField: sort1}).Update()
		if err != nil {
			return gerror.Wrapf(err, "更新记录2的sort值失败，ID: %v", id2)
		}

		return nil
	})
}

// MoveToPosition 将指定记录移动到目标sort位置（复杂移动模式，自动调整其他节点）
// ctx: 上下文
// dao: DAO实例
// id: 要移动的记录ID
// targetSort: 目标sort值
// whereBuilder: 查询条件构建函数（nil表示无条件，用于限制移动范围，如同一个pid下）
//   - 函数接收 *gdb.Model，返回构建好条件的 *gdb.Model
//
// config: 排序配置（nil表示使用默认配置）
func MoveToPosition(ctx context.Context, dao iorm.DaoInstance, id any, targetSort int, whereBuilder func(*gdb.Model) *gdb.Model, config *SortConfig) error {
	if config == nil {
		config = DefaultSortConfig()
	}

	// 使用事务保证原子性
	return dao.Ctx(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		txModel := dao.Ctx(ctx).TX(tx)

		// 获取要移动的记录（使用LockUpdate()锁定）
		var record g.Map
		err := txModel.Where(config.IdField, id).LockUpdate().Scan(&record)
		if err != nil {
			return gerror.Wrapf(err, "查询记录失败，ID: %v", id)
		}
		if len(record) == 0 {
			return gerror.Newf("记录不存在，ID: %v", id)
		}

		currentSort := gconv.Int(record[config.SortField])
		if currentSort == targetSort {
			// 已经在目标位置，无需移动
			return nil
		}

		// 锁定相关记录范围（使用LockUpdate()）
		var affectedRecords []g.Map
		queryModel := txModel

		// 应用where条件
		if whereBuilder != nil {
			queryModel = whereBuilder(queryModel)
		}

		if currentSort < targetSort {
			// 向后移动：需要将 [currentSort+1, targetSort] 范围内的记录sort值减1
			err = queryModel.
				Where(config.SortField+">", currentSort).
				Where(config.SortField+"<=", targetSort).
				LockUpdate().
				OrderAsc(config.SortField).
				Scan(&affectedRecords)
		} else {
			// 向前移动：需要将 [targetSort, currentSort-1] 范围内的记录sort值加1
			err = queryModel.
				Where(config.SortField+">=", targetSort).
				Where(config.SortField+"<", currentSort).
				LockUpdate().
				OrderAsc(config.SortField).
				Scan(&affectedRecords)
		}

		if err != nil {
			return gerror.Wrap(err, "查询受影响记录失败")
		}

		// 批量更新受影响记录的sort值
		for _, rec := range affectedRecords {
			recId := rec[config.IdField]
			newSort := gconv.Int(rec[config.SortField])
			if currentSort < targetSort {
				newSort-- // 向后移动，其他记录sort值减1
			} else {
				newSort++ // 向前移动，其他记录sort值加1
			}

			_, err = txModel.Where(config.IdField, recId).Data(g.Map{config.SortField: newSort}).Update()
			if err != nil {
				return gerror.Wrapf(err, "更新受影响记录的sort值失败，ID: %v", recId)
			}
		}

		// 更新当前记录的sort值
		_, err = txModel.Where(config.IdField, id).Data(g.Map{config.SortField: targetSort}).Update()
		if err != nil {
			return gerror.Wrapf(err, "更新当前记录的sort值失败，ID: %v", id)
		}

		return nil
	})
}

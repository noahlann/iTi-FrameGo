package isort

import (
	"context"
	"database/sql"
	"iTi-FrameGo/internal/library/iorm"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// DefaultSortHook 默认的sort Hook（使用默认配置，无条件）
// 这是一个HookHandler变量，可以直接使用，无需传入任何参数
// Hook会自动从 in.Table 获取表名
//
// 使用示例：
//
//	// 快速使用默认Hook（推荐方式）
//	_, err := dao.SysMenu.Ctx(ctx).Hook(isort.DefaultSortHook).Data(&do.SysMenu{
//	    Name: "菜单1",
//	    Type: "menu",
//	}).Insert()
//
//	// 或者先定义变量
//	hook := isort.DefaultSortHook
//	_, err := dao.SysMenu.Ctx(ctx).Hook(hook).Data(&do.SysMenu{
//	    Name: "菜单1",
//	    Type: "menu",
//	}).Insert()
var Hook = NewSortHook(SortHookOption{
	Config:       nil, // 使用默认配置
	WhereBuilder: nil, // 无条件
})

// modelAdapter 适配器，将HookInput中的信息转换为 DaoInstance
// 用于在Hook中从 in.Model 和 in.Table 获取信息，创建可用的dao适配器
// 支持所有HookInput类型（Insert、Select、Update、Delete）
//
// 设计说明：
//  1. in.Model 是通过 dao.Ctx(ctx) 生成的，已经包含了正确的数据库连接、表名、schema等配置
//  2. in.Model 是一个干净的Model（不包含where条件等状态），可以直接使用
//  3. 使用 in.Table 获取表名（支持分表等场景，in.Table可能已经过处理）
//  4. 使用 in.Schema 获取schema（如果存在）
//  5. 直接使用 in.Model.Ctx(ctx) 即可，无需创建新的Model
type modelAdapter struct {
	model     *gdb.Model // 从HookInput中获取的Model，已经包含了所有必要的配置信息
	tableName string     // 表名（从in.Table获取，可能经过分表处理，用于Table()方法返回）
}

var _ iorm.DaoInstance = (*modelAdapter)(nil) // 确保实现了接口

func (m *modelAdapter) Table() string {
	return m.tableName
}

func (m *modelAdapter) Ctx(ctx context.Context) *gdb.Model {
	// 直接使用 in.Model，它已经包含了正确的数据库连接、表名、schema等配置
	// in.Model 是通过 dao.Ctx(ctx) 生成的，已经包含了所有必要的配置信息
	// 只需要设置新的 context 即可
	//
	// 注意：
	// 1. in.Model 已经包含了正确的数据库连接、表名等信息
	// 2. 虽然 in.Model 可能包含一些 where 条件等状态，但在 GetNextSort 中
	//    我们会通过 whereBuilder 重新构建查询条件，所以不会受到影响
	// 3. 如果 in.Table 与 in.Model 的默认表名不同（例如分表场景），
	//    in.Model 应该已经通过分表逻辑处理过了，所以直接使用即可
	// 4. Schema 信息也应该已经包含在 in.Model 中
	return m.model.Ctx(ctx)
}

// SortHookOption Hook选项
type SortHookOption struct {
	Config       *SortConfig                 // 排序配置（nil表示使用默认配置）
	WhereBuilder func(*gdb.Model) *gdb.Model // 可选的函数，用于构建where条件（用于条件查询sort值）
	// WhereBuilder 与 GetNextSort 中的 whereBuilder 类型一致
	// 如果需要从插入的数据中提取条件（如pid），可以在Hook内部通过闭包捕获数据
	// 例如：在Hook中创建闭包来捕获data中的pid值
}

// NewSortHook 创建sort Hook处理器
// option: Hook选项
// 返回HookHandler，由外部决定是否调用.Hook()注入
// 注意：Hook中会自动从 in.Table 获取表名，无需传入dao
//
// 使用示例：
//
//	// 方式1：无条件Hook
//	hook := isort.NewSortHook(isort.SortHookOption{
//	    Config: nil,  // 使用默认配置
//	    WhereBuilder: nil,  // 无条件
//	})
//	model := dao.SysMenu.Ctx(ctx).Hook(hook)
//	_, err := model.Data(data).Insert()
//
//		//	// 方式2：按pid条件Hook（需要在Hook内部通过闭包捕获data中的pid）
//	// 注意：由于Hook是提前创建的，无法直接访问插入时的data
//	// 如果需要根据data动态构建条件，建议使用辅助函数，见 NewSortHookWithDataExtractor
//
//	// 方式3：自定义配置
//	config := isort.DefaultSortConfig().WithSortField("sort_order")
//	hook := isort.NewSortHook(isort.SortHookOption{
//	    Config: config,
//	    WhereBuilder: nil,
//	})
//	model := dao.SysMenu.Ctx(ctx).Hook(hook)
func NewSortHook(option SortHookOption) gdb.HookHandler {
	config := option.Config
	if config == nil {
		config = DefaultSortConfig()
	}

	whereBuilder := option.WhereBuilder

	// 创建Hook处理器
	return gdb.HookHandler{
		Insert: func(ctx context.Context, in *gdb.HookInsertInput) (result sql.Result, err error) {
			// in.Data是gdb.List类型，需要处理每个元素
			if len(in.Data) == 0 {
				return in.Next(ctx)
			}

			// 处理第一条数据（批量插入时只处理第一条，其他使用递增的sort值）
			firstData := in.Data[0]
			dataMap := gconv.Map(firstData)
			if dataMap == nil {
				dataMap = make(g.Map)
			}

			// 如果sort字段已设置且不为0，不自动设置
			if sortValue, ok := dataMap[config.SortField]; ok {
				sortInt := gconv.Int(sortValue)
				if sortInt != 0 {
					// sort字段已设置，继续执行原操作
					return in.Next(ctx)
				}
			}

			// 从 in.Model 和 in.Table 获取信息，创建dao适配器
			// 使用in.Model可以保留数据库连接、配置等信息，同时使用in.Table获取正确的表名
			// 这样既利用了HookInput中的Model信息，又确保了表名的正确性（支持分表等场景）
			daoAdapter := &modelAdapter{
				model:     in.Model, // 使用in.Model保留数据库连接和配置
				tableName: in.Table, // 使用in.Table获取表名（可能经过分表处理）
			}

			// 获取下一个sort值
			nextSort, err := GetNextSort(ctx, daoAdapter, whereBuilder, config)
			if err != nil {
				return nil, gerror.Wrap(err, "Hook: 获取下一个sort值失败")
			}

			// 设置sort值到所有数据中
			for i, item := range in.Data {
				itemMap := gconv.Map(item)
				if itemMap == nil {
					itemMap = make(g.Map)
				}

				// 如果该项的sort字段未设置，则设置
				if sortValue, ok := itemMap[config.SortField]; !ok || gconv.Int(sortValue) == 0 {
					itemMap[config.SortField] = nextSort
					// 更新in.Data中的项
					in.Data[i] = itemMap
					// 批量插入时，后续项使用递增的sort值
					nextSort++
				}
			}

			// 继续执行原操作
			return in.Next(ctx)
		},
	}
}

// NewSortHookWithDataExtractor 创建sort Hook处理器（支持从插入数据中提取条件）
// 这是一个辅助函数，用于简化需要从插入数据中提取条件的场景
// extractor: 从插入数据中提取条件值的函数，返回一个whereBuilder
//
// 使用示例：
//
//	// 按pid条件Hook
//	hook := isort.NewSortHookWithDataExtractor(nil, func(data any) func(*gdb.Model) *gdb.Model {
//	    dataMap := gconv.Map(data)
//	    if pid, ok := dataMap["pid"]; ok {
//	        return func(m *gdb.Model) *gdb.Model {
//	            return m.Where("pid", pid)
//	        }
//	    }
//	    return nil
//	})
//	_, err := dao.SysMenu.Ctx(ctx).Hook(hook).Data(&do.SysMenu{
//	    Pid:  "1",
//	    Name: "子菜单",
//	}).Insert()
func NewSortHookWithDataExtractor(config *SortConfig, extractor func(data any) func(*gdb.Model) *gdb.Model) gdb.HookHandler {
	if config == nil {
		config = DefaultSortConfig()
	}

	// 创建Hook处理器，在Hook内部调用extractor来获取whereBuilder
	return gdb.HookHandler{
		Insert: func(ctx context.Context, in *gdb.HookInsertInput) (result sql.Result, err error) {
			// in.Data是gdb.List类型，需要处理每个元素
			if len(in.Data) == 0 {
				return in.Next(ctx)
			}

			// 处理第一条数据（批量插入时只处理第一条，其他使用递增的sort值）
			firstData := in.Data[0]
			dataMap := gconv.Map(firstData)
			if dataMap == nil {
				dataMap = make(g.Map)
			}

			// 如果sort字段已设置且不为0，不自动设置
			if sortValue, ok := dataMap[config.SortField]; ok {
				sortInt := gconv.Int(sortValue)
				if sortInt != 0 {
					// sort字段已设置，继续执行原操作
					return in.Next(ctx)
				}
			}

			// 从插入数据中提取where条件构建函数
			var whereBuilder func(*gdb.Model) *gdb.Model
			if extractor != nil {
				whereBuilder = extractor(firstData)
			}

			// 从 in.Model 和 in.Table 获取信息，创建dao适配器
			daoAdapter := &modelAdapter{
				model:     in.Model,
				tableName: in.Table,
			}

			// 获取下一个sort值
			nextSort, err := GetNextSort(ctx, daoAdapter, whereBuilder, config)
			if err != nil {
				return nil, gerror.Wrap(err, "Hook: 获取下一个sort值失败")
			}

			// 设置sort值到所有数据中
			for i, item := range in.Data {
				itemMap := gconv.Map(item)
				if itemMap == nil {
					itemMap = make(g.Map)
				}

				// 如果该项的sort字段未设置，则设置
				if sortValue, ok := itemMap[config.SortField]; !ok || gconv.Int(sortValue) == 0 {
					itemMap[config.SortField] = nextSort
					// 更新in.Data中的项
					in.Data[i] = itemMap
					// 批量插入时，后续项使用递增的sort值
					nextSort++
				}
			}

			// 继续执行原操作
			return in.Next(ctx)
		},
	}
}

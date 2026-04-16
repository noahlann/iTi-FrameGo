// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysResourcesDao is the data access object for the table sys_resources.
type SysResourcesDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  SysResourcesColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// SysResourcesColumns defines and stores column names for the table sys_resources.
type SysResourcesColumns struct {
	Id        string // 主键ID
	Code      string // 权限码，格式：{模块}:{资源}:{操作}
	Module    string // 模块名称（如：system）
	Resource  string // 资源名称（如：user）
	Action    string // 操作名称（如：list, create, update, delete）
	MatchType string // 匹配类型：api/action
	Path      string // 路由路径
	Method    string // HTTP方法
	Summary   string // 接口描述
	Tags      string // 标签
	Status    string // 状态：1-启用，0-禁用
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
	Source    string // 来源：api-接口自动收集，manual-手动维护
}

// sysResourcesColumns holds the columns for the table sys_resources.
var sysResourcesColumns = SysResourcesColumns{
	Id:        "id",
	Code:      "code",
	Module:    "module",
	Resource:  "resource",
	Action:    "action",
	MatchType: "match_type",
	Path:      "path",
	Method:    "method",
	Summary:   "summary",
	Tags:      "tags",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	Source:    "source",
}

// NewSysResourcesDao creates and returns a new DAO object for table data access.
func NewSysResourcesDao(handlers ...gdb.ModelHandler) *SysResourcesDao {
	return &SysResourcesDao{
		group:    "default",
		table:    "sys_resources",
		columns:  sysResourcesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysResourcesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysResourcesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysResourcesDao) Columns() SysResourcesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysResourcesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysResourcesDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *SysResourcesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

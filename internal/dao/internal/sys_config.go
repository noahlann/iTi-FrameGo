// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysConfigDao is the data access object for the table sys_config.
type SysConfigDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysConfigColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysConfigColumns defines and stores column names for the table sys_config.
type SysConfigColumns struct {
	Id           string // 配置ID
	GroupCode    string // 配置分组
	Name         string // 字段名称
	Type         string // 值类型
	FieldPath    string // 字段路径
	Value        string // 当前值，NULL表示回退默认值
	Sort         string // 排序
	Desc         string // 描述
	Remark       string // 备注
	Status       string // 状态：0-禁用 1-启用
	IsSecret     string // 是否敏感字段
	DefaultValue string // 默认值
	CreatedAt    string // 创建时间
	CreatedBy    string // 创建人ID
	UpdatedAt    string // 更新时间
	UpdatedBy    string // 更新人ID
}

// sysConfigColumns holds the columns for the table sys_config.
var sysConfigColumns = SysConfigColumns{
	Id:           "id",
	GroupCode:    "group_code",
	Name:         "name",
	Type:         "type",
	FieldPath:    "field_path",
	Value:        "value",
	Sort:         "sort",
	Desc:         "desc",
	Remark:       "remark",
	Status:       "status",
	IsSecret:     "is_secret",
	DefaultValue: "default_value",
	CreatedAt:    "created_at",
	CreatedBy:    "created_by",
	UpdatedAt:    "updated_at",
	UpdatedBy:    "updated_by",
}

// NewSysConfigDao creates and returns a new DAO object for table data access.
func NewSysConfigDao(handlers ...gdb.ModelHandler) *SysConfigDao {
	return &SysConfigDao{
		group:    "default",
		table:    "sys_config",
		columns:  sysConfigColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysConfigDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysConfigDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysConfigDao) Columns() SysConfigColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysConfigDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysConfigDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysConfigDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// NosShareItemDao is the data access object for the table nos_share_item.
type NosShareItemDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  NosShareItemColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// NosShareItemColumns defines and stores column names for the table nos_share_item.
type NosShareItemColumns struct {
	Id        string // 主键ID
	ShareId   string // nos_share.id
	ObjectId  string // nos_object.id
	CreatedAt string // 创建时间
}

// nosShareItemColumns holds the columns for the table nos_share_item.
var nosShareItemColumns = NosShareItemColumns{
	Id:        "id",
	ShareId:   "share_id",
	ObjectId:  "object_id",
	CreatedAt: "created_at",
}

// NewNosShareItemDao creates and returns a new DAO object for table data access.
func NewNosShareItemDao(handlers ...gdb.ModelHandler) *NosShareItemDao {
	return &NosShareItemDao{
		group:    "default",
		table:    "nos_share_item",
		columns:  nosShareItemColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *NosShareItemDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *NosShareItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *NosShareItemDao) Columns() NosShareItemColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *NosShareItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *NosShareItemDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *NosShareItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysNotifyLogDao is the data access object for the table sys_notify_log.
type SysNotifyLogDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  SysNotifyLogColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// SysNotifyLogColumns defines and stores column names for the table sys_notify_log.
type SysNotifyLogColumns struct {
	Id                string // 主键ID
	Scene             string // 场景
	Channel           string // 渠道 sms/email
	ProviderKey       string // 提供商标识
	TemplateCode      string // 模板编码
	Receiver          string // 接收方
	ReceiverHash      string // 接收方摘要
	PayloadJson       string // 发送载荷
	ProviderMessageId string // 提供商消息ID
	ResponseJson      string // 响应数据
	Status            string // 状态
	RequestIp         string // 请求IP
	SentAt            string // 发送时间
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
}

// sysNotifyLogColumns holds the columns for the table sys_notify_log.
var sysNotifyLogColumns = SysNotifyLogColumns{
	Id:                "id",
	Scene:             "scene",
	Channel:           "channel",
	ProviderKey:       "provider_key",
	TemplateCode:      "template_code",
	Receiver:          "receiver",
	ReceiverHash:      "receiver_hash",
	PayloadJson:       "payload_json",
	ProviderMessageId: "provider_message_id",
	ResponseJson:      "response_json",
	Status:            "status",
	RequestIp:         "request_ip",
	SentAt:            "sent_at",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewSysNotifyLogDao creates and returns a new DAO object for table data access.
func NewSysNotifyLogDao(handlers ...gdb.ModelHandler) *SysNotifyLogDao {
	return &SysNotifyLogDao{
		group:    "default",
		table:    "sys_notify_log",
		columns:  sysNotifyLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysNotifyLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysNotifyLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysNotifyLogDao) Columns() SysNotifyLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysNotifyLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysNotifyLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysNotifyLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

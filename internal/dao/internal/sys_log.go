// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysLogDao is the data access object for the table sys_log.
type SysLogDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysLogColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysLogColumns defines and stores column names for the table sys_log.
type SysLogColumns struct {
	Id              string // 主键ID
	UserId          string // 用户ID
	TraceId         string // 链路ID
	Name            string // 日志名称
	Method          string // 请求方法
	Url             string // 请求路径
	Ip              string // 请求IP
	ProvinceId      string // 省
	CityId          string // 市
	AreaId          string // 区/县
	UserAgent       string // UA
	Headers         string // 请求头
	QueryParams     string // 请求参数
	BodyParams      string // 请求内容
	ResponseCode    string // 返回编码
	ResponseMessage string // 返回消息
	ResponseData    string // 返回数据
	ErrorData       string // 错误数据
	ExecutionTime   string // 执行时间（ms）
	Timestamp       string // 时间戳
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
}

// sysLogColumns holds the columns for the table sys_log.
var sysLogColumns = SysLogColumns{
	Id:              "id",
	UserId:          "user_id",
	TraceId:         "trace_id",
	Name:            "name",
	Method:          "method",
	Url:             "url",
	Ip:              "ip",
	ProvinceId:      "province_id",
	CityId:          "city_id",
	AreaId:          "area_id",
	UserAgent:       "user_agent",
	Headers:         "headers",
	QueryParams:     "query_params",
	BodyParams:      "body_params",
	ResponseCode:    "response_code",
	ResponseMessage: "response_message",
	ResponseData:    "response_data",
	ErrorData:       "error_data",
	ExecutionTime:   "execution_time",
	Timestamp:       "timestamp",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewSysLogDao creates and returns a new DAO object for table data access.
func NewSysLogDao(handlers ...gdb.ModelHandler) *SysLogDao {
	return &SysLogDao{
		group:    "default",
		table:    "sys_log",
		columns:  sysLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysLogDao) Columns() SysLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

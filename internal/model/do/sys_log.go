// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysLog is the golang structure of table sys_log for DAO operations like Where/Data.
type SysLog struct {
	g.Meta          `orm:"table:sys_log, do:true"`
	Id              any         // 主键ID
	UserId          any         // 用户ID
	TraceId         any         // 链路ID
	Name            any         // 日志名称
	Method          any         // 请求方法
	Url             any         // 请求路径
	Ip              any         // 请求IP
	ProvinceId      any         // 省
	CityId          any         // 市
	AreaId          any         // 区/县
	UserAgent       any         // UA
	Headers         *gjson.Json // 请求头
	QueryParams     *gjson.Json // 请求参数
	BodyParams      *gjson.Json // 请求内容
	ResponseCode    any         // 返回编码
	ResponseMessage any         // 返回消息
	ResponseData    *gjson.Json // 返回数据
	ErrorData       *gjson.Json // 错误数据
	ExecutionTime   any         // 执行时间（ms）
	Timestamp       any         // 时间戳
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
}

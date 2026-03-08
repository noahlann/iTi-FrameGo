// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysEventHandleLog is the golang structure for table sys_event_handle_log.
type SysEventHandleLog struct {
	Id            string      `json:"id"            orm:"id"             description:"主键ID"`
	EventLogId    string      `json:"eventLogId"    orm:"event_log_id"   description:"事件日志ID"`
	HandlerName   string      `json:"handlerName"   orm:"handler_name"   description:"处理器名称"`
	Status        int         `json:"status"        orm:"status"         description:"状态：0-成功 1-失败 2-超时"`
	RetryTimes    int         `json:"retryTimes"    orm:"retry_times"    description:"重试次数"`
	ExecutionTime int64       `json:"executionTime" orm:"execution_time" description:"执行时间（毫秒）"`
	ErrorMsg      string      `json:"errorMsg"      orm:"error_msg"      description:"错误信息"`
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`
}

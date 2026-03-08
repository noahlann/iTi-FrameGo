// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysEventHandleLog is the golang structure of table sys_event_handle_log for DAO operations like Where/Data.
type SysEventHandleLog struct {
	g.Meta        `orm:"table:sys_event_handle_log, do:true"`
	Id            any         // 主键ID
	EventLogId    any         // 事件日志ID
	HandlerName   any         // 处理器名称
	Status        any         // 状态：0-成功 1-失败 2-超时
	RetryTimes    any         // 重试次数
	ExecutionTime any         // 执行时间（毫秒）
	ErrorMsg      any         // 错误信息
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
}

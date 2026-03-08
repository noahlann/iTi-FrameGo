// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysEventLog is the golang structure of table sys_event_log for DAO operations like Where/Data.
type SysEventLog struct {
	g.Meta    `orm:"table:sys_event_log, do:true"`
	Id        any         // 主键ID
	EventName any         // 事件名称
	EventData *gjson.Json // 事件数据（JSON格式）
	Source    any         // 事件来源
	Tags      any         // 事件标签（逗号分隔）
	Metadata  *gjson.Json // 元数据（JSON格式）
	TraceId   any         // 追踪ID
	Status    any         // 状态：0-成功 1-部分失败 2-全部失败
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}

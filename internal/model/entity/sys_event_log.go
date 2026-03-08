// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysEventLog is the golang structure for table sys_event_log.
type SysEventLog struct {
	Id        string      `json:"id"        orm:"id"         description:"主键ID"`
	EventName string      `json:"eventName" orm:"event_name" description:"事件名称"`
	EventData *gjson.Json `json:"eventData" orm:"event_data" description:"事件数据（JSON格式）"`
	Source    string      `json:"source"    orm:"source"     description:"事件来源"`
	Tags      string      `json:"tags"      orm:"tags"       description:"事件标签（逗号分隔）"`
	Metadata  *gjson.Json `json:"metadata"  orm:"metadata"   description:"元数据（JSON格式）"`
	TraceId   string      `json:"traceId"   orm:"trace_id"   description:"追踪ID"`
	Status    int         `json:"status"    orm:"status"     description:"状态：0-成功 1-部分失败 2-全部失败"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`
}

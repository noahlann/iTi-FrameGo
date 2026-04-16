// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysNotifyLog is the golang structure of table sys_notify_log for DAO operations like Where/Data.
type SysNotifyLog struct {
	g.Meta            `orm:"table:sys_notify_log, do:true"`
	Id                any         // 主键ID
	Scene             any         // 场景
	Channel           any         // 渠道 sms/email
	ProviderKey       any         // 提供商标识
	TemplateCode      any         // 模板编码
	Receiver          any         // 接收方
	ReceiverHash      any         // 接收方摘要
	PayloadJson       *gjson.Json // 发送载荷
	ProviderMessageId any         // 提供商消息ID
	ResponseJson      *gjson.Json // 响应数据
	Status            any         // 状态
	RequestIp         any         // 请求IP
	SentAt            *gtime.Time // 发送时间
	CreatedAt         *gtime.Time // 创建时间
	UpdatedAt         *gtime.Time // 更新时间
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysNotifyLog is the golang structure for table sys_notify_log.
type SysNotifyLog struct {
	Id                string      `json:"id"                orm:"id"                  description:"主键ID"`
	Scene             string      `json:"scene"             orm:"scene"               description:"场景"`
	Channel           string      `json:"channel"           orm:"channel"             description:"渠道 sms/email"`
	ProviderKey       string      `json:"providerKey"       orm:"provider_key"        description:"提供商标识"`
	TemplateCode      string      `json:"templateCode"      orm:"template_code"       description:"模板编码"`
	Receiver          string      `json:"receiver"          orm:"receiver"            description:"接收方"`
	ReceiverHash      string      `json:"receiverHash"      orm:"receiver_hash"       description:"接收方摘要"`
	PayloadJson       *gjson.Json `json:"payloadJson"       orm:"payload_json"        description:"发送载荷"`
	ProviderMessageId string      `json:"providerMessageId" orm:"provider_message_id" description:"提供商消息ID"`
	ResponseJson      *gjson.Json `json:"responseJson"      orm:"response_json"       description:"响应数据"`
	Status            string      `json:"status"            orm:"status"              description:"状态"`
	RequestIp         string      `json:"requestIp"         orm:"request_ip"          description:"请求IP"`
	SentAt            *gtime.Time `json:"sentAt"            orm:"sent_at"             description:"发送时间"`
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          description:"创建时间"`
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          description:"更新时间"`
}

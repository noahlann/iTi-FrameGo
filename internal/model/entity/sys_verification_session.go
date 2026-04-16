// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysVerificationSession is the golang structure for table sys_verification_session.
type SysVerificationSession struct {
	Id                string      `json:"id"                orm:"id"                 description:"主键ID"`
	Scene             string      `json:"scene"             orm:"scene"              description:"场景"`
	Category          string      `json:"category"          orm:"category"           description:"类别 bot/proof/stepup/operation"`
	UserId            string      `json:"userId"            orm:"user_id"            description:"用户ID"`
	SubjectKey        string      `json:"subjectKey"        orm:"subject_key"        description:"主体键"`
	RiskLevel         string      `json:"riskLevel"         orm:"risk_level"         description:"风险等级"`
	MethodsJson       *gjson.Json `json:"methodsJson"       orm:"methods_json"       description:"候选验证方法"`
	StateJson         *gjson.Json `json:"stateJson"         orm:"state_json"         description:"会话状态"`
	ProviderKey       string      `json:"providerKey"       orm:"provider_key"       description:"验证提供商"`
	RequestIp         string      `json:"requestIp"         orm:"request_ip"         description:"请求IP"`
	DeviceFingerprint string      `json:"deviceFingerprint" orm:"device_fingerprint" description:"设备指纹"`
	Ua                string      `json:"ua"                orm:"ua"                 description:"客户端UA"`
	Status            string      `json:"status"            orm:"status"             description:"状态"`
	ExpiresAt         *gtime.Time `json:"expiresAt"         orm:"expires_at"         description:"过期时间"`
	VerifiedAt        *gtime.Time `json:"verifiedAt"        orm:"verified_at"        description:"通过时间"`
	ConsumedAt        *gtime.Time `json:"consumedAt"        orm:"consumed_at"        description:"消费时间"`
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"         description:"创建时间"`
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"         description:"更新时间"`
}

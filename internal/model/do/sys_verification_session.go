// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysVerificationSession is the golang structure of table sys_verification_session for DAO operations like Where/Data.
type SysVerificationSession struct {
	g.Meta            `orm:"table:sys_verification_session, do:true"`
	Id                any         // 主键ID
	Scene             any         // 场景
	Category          any         // 类别 bot/proof/stepup/operation
	UserId            any         // 用户ID
	SubjectKey        any         // 主体键
	RiskLevel         any         // 风险等级
	MethodsJson       *gjson.Json // 候选验证方法
	StateJson         *gjson.Json // 会话状态
	ProviderKey       any         // 验证提供商
	RequestIp         any         // 请求IP
	DeviceFingerprint any         // 设备指纹
	Ua                any         // 客户端UA
	Status            any         // 状态
	ExpiresAt         *gtime.Time // 过期时间
	VerifiedAt        *gtime.Time // 通过时间
	ConsumedAt        *gtime.Time // 消费时间
	CreatedAt         *gtime.Time // 创建时间
	UpdatedAt         *gtime.Time // 更新时间
}

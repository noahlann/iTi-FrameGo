// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysLoginLog is the golang structure of table sys_login_log for DAO operations like Where/Data.
type SysLoginLog struct {
	g.Meta          `orm:"table:sys_login_log, do:true"`
	Id              any         // 主键ID
	UserId          any         // 用户ID
	TraceId         any         // 链路ID
	LoginIp         any         // 登录IP
	LoginAt         *gtime.Time // 登录时间
	Subject         any         // 登录主体（用户名、手机号、邮箱等）
	LoginMethod     any         // 登录方式
	PrimaryFactor   any         // 主认证因子
	ProviderKey     any         // 社交提供商标识
	Device          any         // 登录设备
	RiskLevel       any         // 风险等级
	ChallengeResult any         // 挑战结果
	ProvinceId      any         // 省
	CityId          any         // 市
	AreaId          any         // 区/县
	UserAgent       any         // UA
	ResponseMessage any         // 返回消息
	ResponseData    *gjson.Json // 返回数据
	ErrorData       *gjson.Json // 错误数据
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysLoginLog is the golang structure for table sys_login_log.
type SysLoginLog struct {
	Id              string      `json:"id"              orm:"id"               description:"主键ID"`
	UserId          string      `json:"userId"          orm:"user_id"          description:"用户ID"`
	TraceId         string      `json:"traceId"         orm:"trace_id"         description:"链路ID"`
	LoginIp         string      `json:"loginIp"         orm:"login_ip"         description:"登录IP"`
	LoginAt         *gtime.Time `json:"loginAt"         orm:"login_at"         description:"登录时间"`
	Subject         string      `json:"subject"         orm:"subject"          description:"登录主体（用户名、手机号、邮箱等）"`
	LoginMethod     string      `json:"loginMethod"     orm:"login_method"     description:"登录方式"`
	PrimaryFactor   string      `json:"primaryFactor"   orm:"primary_factor"   description:"主认证因子"`
	ProviderKey     string      `json:"providerKey"     orm:"provider_key"     description:"社交提供商标识"`
	Device          string      `json:"device"          orm:"device"           description:"登录设备"`
	RiskLevel       string      `json:"riskLevel"       orm:"risk_level"       description:"风险等级"`
	ChallengeResult string      `json:"challengeResult" orm:"challenge_result" description:"挑战结果"`
	ProvinceId      int64       `json:"provinceId"      orm:"province_id"      description:"省"`
	CityId          int64       `json:"cityId"          orm:"city_id"          description:"市"`
	AreaId          int64       `json:"areaId"          orm:"area_id"          description:"区/县"`
	UserAgent       string      `json:"userAgent"       orm:"user_agent"       description:"UA"`
	ResponseMessage string      `json:"responseMessage" orm:"response_message" description:"返回消息"`
	ResponseData    *gjson.Json `json:"responseData"    orm:"response_data"    description:"返回数据"`
	ErrorData       *gjson.Json `json:"errorData"       orm:"error_data"       description:"错误数据"`
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"       description:"创建时间"`
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"       description:"更新时间"`
}

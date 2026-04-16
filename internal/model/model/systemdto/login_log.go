package systemdto

import (
	"context"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/authdto"
	"iTi-FrameGo/internal/model/model/basedto"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// 登录日志查询参数
type LoginLogQueryInp struct {
	*basedto.PageReq
	Subject string        `json:"subject"  dc:"登录主体"`
	LoginAt []*gtime.Time `json:"loginAt"   dc:"登录时间"`
	LoginIp string        `json:"loginIp"   dc:"登录IP"`
}

func (in *LoginLogQueryInp) Filter(ctx context.Context) (err error) {
	return
}

// 登录日志返回模型
type LoginLogModel struct {
	entity.SysLoginLog
	Os        string    `json:"os"`
	Browser   string    `json:"browser"`
	CityLabel string    `json:"cityLabel"`
	SysLogId  gdb.Value `json:"sysLogId"`
}

// 导出登录日志
type LoginLogExportModel struct {
	Id      string `json:"id"         orm:"id"          description:"日志ID"`
	TraceId string `json:"traceId"      orm:"trace_id"      description:"请求ID"`
	UserId  int64  `json:"userId"   orm:"user_id"   description:"用户ID"`
	Subject string `json:"subject"   orm:"subject"    description:"登录主体"`

	LoginAt         *gtime.Time `json:"loginAt"    orm:"login_at"    description:"登录时间"`
	LoginIp         string      `json:"loginIp"    orm:"login_ip"    description:"登录IP"`
	ProvinceId      int64       `json:"provinceId" orm:"province_id" description:"省编码"`
	CityId          int64       `json:"cityId"     orm:"city_id"     description:"市编码"`
	AreaId          int64       `json:"areaId"     orm:"area_id"     description:"区/县编码"`
	UserAgent       string      `json:"userAgent"  orm:"user_agent"  description:"UA信息"`
	ResponseCode    int         `json:"responseCode" orm:"response_code" description:"返回编码"`
	ResponseMessage string      `json:"responseMessage"     orm:"response_message"     description:"返回消息"`
	ResponseData    *gjson.Json `json:"responseData"   orm:"response"    description:"响应数据"`
	ErrorData       *gjson.Json `json:"errorData" orm:"error_data" description:"错误数据"`
	ExecutionTime   int         `json:"executionTime" orm:"execution_time" description:"执行时间(ms)"`
	Status          string      `json:"status"     orm:"status"      description:"状态"`
	CreatedAt       *gtime.Time `json:"createdAt"  orm:"created_at"  description:"创建时间"`
	UpdatedAt       *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:"修改时间"`
	Os              string      `json:"os"`
	Browser         string      `json:"browser"`
}

// 推送登录日志
type LoginLogPushInp struct {
	UserId          string              // 登录用户ID
	Subject         string              // 登录主体
	Method          string              // 登录方式
	PrimaryFactor   string              // 主认证因子
	ProviderKey     string              // 社交提供商
	Device          string              // 设备
	RiskLevel       string              // 风险等级
	ChallengeResult string              // 挑战结果
	Response        *authdto.TokenModel // 返回Token
	Err             error
}

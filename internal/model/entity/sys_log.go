// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysLog is the golang structure for table sys_log.
type SysLog struct {
	Id              string      `json:"id"              orm:"id"               description:"主键ID"`
	UserId          string      `json:"userId"          orm:"user_id"          description:"用户ID"`
	TraceId         string      `json:"traceId"         orm:"trace_id"         description:"链路ID"`
	Name            string      `json:"name"            orm:"name"             description:"日志名称"`
	Method          string      `json:"method"          orm:"method"           description:"请求方法"`
	Url             string      `json:"url"             orm:"url"              description:"请求路径"`
	Ip              string      `json:"ip"              orm:"ip"               description:"请求IP"`
	ProvinceId      int64       `json:"provinceId"      orm:"province_id"      description:"省"`
	CityId          int64       `json:"cityId"          orm:"city_id"          description:"市"`
	AreaId          int64       `json:"areaId"          orm:"area_id"          description:"区/县"`
	UserAgent       string      `json:"userAgent"       orm:"user_agent"       description:"UA"`
	Headers         *gjson.Json `json:"headers"         orm:"headers"          description:"请求头"`
	QueryParams     *gjson.Json `json:"queryParams"     orm:"query_params"     description:"请求参数"`
	BodyParams      *gjson.Json `json:"bodyParams"      orm:"body_params"      description:"请求内容"`
	ResponseCode    int         `json:"responseCode"    orm:"response_code"    description:"返回编码"`
	ResponseMessage string      `json:"responseMessage" orm:"response_message" description:"返回消息"`
	ResponseData    *gjson.Json `json:"responseData"    orm:"response_data"    description:"返回数据"`
	ErrorData       *gjson.Json `json:"errorData"       orm:"error_data"       description:"错误数据"`
	ExecutionTime   int64       `json:"executionTime"   orm:"execution_time"   description:"执行时间（ms）"`
	Timestamp       int64       `json:"timestamp"       orm:"timestamp"        description:"时间戳"`
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"       description:"创建时间"`
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"       description:"更新时间"`
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysEmsLog is the golang structure for table sys_ems_log.
type SysEmsLog struct {
	Id         string      `json:"id"         orm:"id"          description:"主键ID"`
	Event      string      `json:"event"      orm:"event"       description:"事件"`
	Email      string      `json:"email"      orm:"email"       description:"邮箱，多个用;分割"`
	Code       string      `json:"code"       orm:"code"        description:"验证码"`
	Content    string      `json:"content"    orm:"content"     description:"内容，富文本"`
	Times      int         `json:"times"      orm:"times"       description:"验证次数"`
	Ip         string      `json:"ip"         orm:"ip"          description:"IP地址"`
	ProvinceId int64       `json:"provinceId" orm:"province_id" description:"省"`
	CityId     int64       `json:"cityId"     orm:"city_id"     description:"市"`
	DistrictId int64       `json:"districtId" orm:"district_id" description:"区/县"`
	Status     int         `json:"status"     orm:"status"      description:"状态：0-未使用 1-已使用"`
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:"创建时间"`
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:"更新时间"`
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysEmsLog is the golang structure of table sys_ems_log for DAO operations like Where/Data.
type SysEmsLog struct {
	g.Meta     `orm:"table:sys_ems_log, do:true"`
	Id         any         // 主键ID
	Event      any         // 事件
	Email      any         // 邮箱，多个用;分割
	Code       any         // 验证码
	Content    any         // 内容，富文本
	Times      any         // 验证次数
	Ip         any         // IP地址
	ProvinceId any         // 省
	CityId     any         // 市
	DistrictId any         // 区/县
	Status     any         // 状态：0-未使用 1-已使用
	CreatedAt  *gtime.Time // 创建时间
	UpdatedAt  *gtime.Time // 更新时间
}

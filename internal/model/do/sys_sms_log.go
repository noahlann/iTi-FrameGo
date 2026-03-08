// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysSmsLog is the golang structure of table sys_sms_log for DAO operations like Where/Data.
type SysSmsLog struct {
	g.Meta     `orm:"table:sys_sms_log, do:true"`
	Id         any         // 主键ID
	Event      any         // 事件
	Phone      any         // 手机号码
	Content    any         // 内容
	Code       any         // 验证码
	Times      any         // 验证次数
	Ip         any         // IP地址
	ProvinceId any         // 省
	CityId     any         // 市
	DistrictId any         // 区/县
	Status     any         // 状态：0-未使用 1-已使用
	CreatedAt  *gtime.Time // 创建时间
	UpdatedAt  *gtime.Time // 更新时间
}

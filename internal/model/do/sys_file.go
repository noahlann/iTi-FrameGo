// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysFile is the golang structure of table sys_file for DAO operations like Where/Data.
type SysFile struct {
	g.Meta     `orm:"table:sys_file, do:true"`
	Id         any         // 主键ID
	Filename   any         // 原始文件名
	FilePath   any         // 文件路径
	Url        any         // 文件访问地址
	FileHash   any         // Hash值
	FileKey    any         // 文件Key（hash+扩展名）
	MimeType   any         // 扩展类型
	FileSize   any         // 文件大小(bytes)
	Extension  any         // 扩展名
	Kind       any         // 上传类型
	Driver     any         // 存储驱动 local:本地 aliyun:阿里云oss tencent:腾讯云oss等
	DriverInfo *gjson.Json // 驱动数据
	Metadata   *gjson.Json // 元数据
	Status     any         // 状态：0-禁用 1-启用
	CreatedBy  any         // 创建人ID
	CreatedAt  *gtime.Time // 创建时间
	UpdatedAt  *gtime.Time // 更新时间
	UpdatedBy  any         // 更新人ID
	Remark     any         // 备注
}

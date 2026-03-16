// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosUploadSession is the golang structure of table nos_upload_session for DAO operations like Where/Data.
type NosUploadSession struct {
	g.Meta         `orm:"table:nos_upload_session, do:true"`
	Id             any         // 主键ID
	UploadId       any         // 分片上传会话ID
	Mode           any         // create/overwrite
	TargetObjectId any         // 目标对象ID，overwrite时必填
	OwnerId        any         // 所属用户ID，游客为guest
	VirtualPath    any         // 虚拟路径
	Name           any         // 逻辑文件名(不含扩展名)
	Ext            any         // 扩展名
	Driver         any         // 目标驱动
	Sha256         any         // 完成后计算出的SHA256
	ObjectKey      any         // 目标对象键
	Filename       any         // 原始文件名
	FileSize       any         // 文件大小
	TotalParts     any         // 总分片数
	Status         any         // pending/running/success/failed/canceled
	CreatedBy      any         // 创建人ID
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
}

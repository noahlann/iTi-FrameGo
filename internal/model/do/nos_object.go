// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosObject is the golang structure of table nos_object for DAO operations like Where/Data.
type NosObject struct {
	g.Meta            `orm:"table:nos_object, do:true"`
	Id                any         // 主键ID
	OwnerId           any         // 所属用户ID，游客为guest
	Name              any         // 逻辑文件名(不含扩展名)
	Ext               any         // 扩展名
	Kind              any         // 文件类型 image/doc/audio/video/zip/other
	VirtualPath       any         // 虚拟路径
	SlotKey           any         // 逻辑槽位键(owner/path/name/ext sha256)
	Tags              *gjson.Json // 标签(JSON数组)
	Visibility        any         // 可见性 private/internal/public
	CurrentRevisionId any         // 当前版本ID
	CurrentVersionNo  any         // 当前版本号
	CurrentBlobId     any         // 当前Blob ID
	CurrentSize       any         // 当前文件大小
	CurrentMimeType   any         // 当前MIME类型
	DeleteToken       any         // 删除令牌，活动对象固定为0
	DeletedAt         *gtime.Time // 软删除时间
	CreatedBy         any         // 创建人ID
	CreatedAt         *gtime.Time // 创建时间
	UpdatedBy         any         // 更新人ID
	UpdatedAt         *gtime.Time // 更新时间
}

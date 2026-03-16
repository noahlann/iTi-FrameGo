// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosObjectRevision is the golang structure of table nos_object_revision for DAO operations like Where/Data.
type NosObjectRevision struct {
	g.Meta           `orm:"table:nos_object_revision, do:true"`
	Id               any         // 主键ID
	ObjectId         any         // nos_object.id
	VersionNo        any         // 版本号，从1递增
	BlobId           any         // nos_blob.id，delete版本可为空
	OpType           any         // 操作类型 create/overwrite/restore/delete
	SourceRevisionId any         // 来源版本ID，restore时记录
	SnapshotName     any         // 快照名称(不含扩展名)
	SnapshotExt      any         // 快照扩展名
	SnapshotKind     any         // 快照文件类型
	SnapshotSize     any         // 快照大小
	SnapshotMimeType any         // 快照MIME类型
	Remark           any         // 备注
	CreatedBy        any         // 创建人ID
	CreatedAt        *gtime.Time // 创建时间
}

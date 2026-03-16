// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosBlobStorage is the golang structure of table nos_blob_storage for DAO operations like Where/Data.
type NosBlobStorage struct {
	g.Meta      `orm:"table:nos_blob_storage, do:true"`
	Id          any         // 主键ID
	BlobId      any         // nos_blob.id
	Driver      any         // 存储驱动 local/oss/cos/minio/qiniu/ucloud
	Bucket      any         // 桶/容器/域标识
	StorageKey  any         // 对象键
	RealPath    any         // 本地真实路径，云驱动为空
	StorageMeta *gjson.Json // 存储元数据
	IsPrimary   any         // 是否主落点 0否 1是
	Status      any         // 状态 0禁用 1启用
	VerifiedAt  *gtime.Time // 验证时间
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
}

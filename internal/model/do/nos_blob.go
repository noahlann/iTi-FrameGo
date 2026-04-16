// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosBlob is the golang structure of table nos_blob for DAO operations like Where/Data.
type NosBlob struct {
	g.Meta       `orm:"table:nos_blob, do:true"`
	Id           any         // 主键ID
	Sha256       any         // 内容SHA256
	HashVerified any         // 哈希是否已服务端校验 0未校验 1已校验
	Size         any         // 内容大小(bytes)
	Ext          any         // 扩展名
	Kind         any         // 文件类型 image/doc/audio/video/zip/other
	MimeType     any         // MIME类型
	Status       any         // 状态 0禁用 1启用
	CreatedBy    any         // 创建人ID
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
}

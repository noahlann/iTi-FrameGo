// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosShareItem is the golang structure of table nos_share_item for DAO operations like Where/Data.
type NosShareItem struct {
	g.Meta    `orm:"table:nos_share_item, do:true"`
	Id        any         // 主键ID
	ShareId   any         // nos_share.id
	ObjectId  any         // nos_object.id
	CreatedAt *gtime.Time // 创建时间
}

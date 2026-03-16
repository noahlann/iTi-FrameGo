// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// NosShareItem is the golang structure for table nos_share_item.
type NosShareItem struct {
	Id        string      `json:"id"        orm:"id"         description:"主键ID"`
	ShareId   string      `json:"shareId"   orm:"share_id"   description:"nos_share.id"`
	ObjectId  string      `json:"objectId"  orm:"object_id"  description:"nos_object.id"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
}

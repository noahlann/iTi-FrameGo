package user

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ============ 用户属性管理 API ============

type AttributeListReq struct {
	g.Meta `path:"/user/attribute/list" tags:"Sys-User-Attribute" method:"get" perm:"system.user.attribute.list" summary:"查询用户属性列表"`
	systemdto.UserAttributeQueryInp
}

type AttributeListRes struct {
	g.Meta `mime:"application/json"`
	List   []*entity.SysUserAttribute `json:"list" dc:"属性列表"`
}

type AttributePageReq struct {
	g.Meta `path:"/user/attribute/page" tags:"Sys-User-Attribute" method:"get" perm:"system.user.attribute.list" summary:"分页查询用户属性"`
	systemdto.UserAttributeQueryInp
}

type AttributePageRes struct {
	g.Meta `mime:"application/json"`
	List   []*entity.SysUserAttribute `json:"list" dc:"属性列表"`
	basedto.PageRes
}

type AttributeCreateReq struct {
	g.Meta `path:"/user/attribute" tags:"Sys-User-Attribute" method:"post" perm:"system.user.attribute.add" summary:"创建用户属性"`
	systemdto.UserAttributeCreateInp
}

type AttributeCreateRes struct {
	g.Meta `mime:"application/json"`
}

type AttributeUpdateReq struct {
	g.Meta `path:"/user/attribute/{id}" tags:"Sys-User-Attribute" method:"put" perm:"system.user.attribute.update" summary:"更新用户属性"`
	systemdto.UserAttributeUpdateInp
}

type AttributeUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type AttributeDeleteReq struct {
	g.Meta `path:"/user/attribute" tags:"Sys-User-Attribute" method:"delete" perm:"system.user.attribute.delete" summary:"删除用户属性"`
	basedto.IdsInp
}

type AttributeDeleteRes struct {
	g.Meta `mime:"application/json"`
}

type AttributeGetByUserReq struct {
	g.Meta `path:"/user/attribute/user/{userId}" tags:"Sys-User-Attribute" method:"get" perm:"system.user.attribute.list" summary:"获取用户的所有属性"`
	UserId string `json:"userId" p:"userId" dc:"用户ID" v:"required"`
}

type AttributeGetByUserRes struct {
	g.Meta     `mime:"application/json"`
	Attributes map[string]map[string]interface{} `json:"attributes" dc:"属性数据 {group: {key: value}}，value已根据类型转换"`
}

type AttributeGetByGroupReq struct {
	g.Meta    `path:"/user/attribute/user/{userId}/group/{attrGroup}" tags:"Sys-User-Attribute" method:"get" perm:"system.user.attribute.list" summary:"获取用户指定分组的属性"`
	UserId    string `json:"userId" dc:"用户ID" v:"required"`
	AttrGroup string `json:"attrGroup" p:"attrGroup" dc:"属性分组" v:"required"`
}

type AttributeGetByGroupRes struct {
	g.Meta     `mime:"application/json"`
	Attributes map[string]interface{} `json:"attributes" dc:"属性数据 {key: value}，value已根据类型转换"`
}

type AttributeGetGroupsReq struct {
	g.Meta `path:"/user/attribute/user/{userId}/groups" tags:"Sys-User-Attribute" method:"get" perm:"system.user.attribute.list" summary:"获取用户的所有属性分组"`
	UserId string `json:"userId" p:"userId" dc:"用户ID" v:"required"`
}

type AttributeGetGroupsRes struct {
	g.Meta `mime:"application/json"`
	Groups []string `json:"groups" dc:"分组列表"`
}

type AttributeBatchSetReq struct {
	g.Meta `path:"/user/attribute/batch" tags:"Sys-User-Attribute" method:"post" perm:"system.user.attribute.update" summary:"批量设置用户属性"`
	systemdto.UserAttributeBatchSetInp
}

type AttributeBatchSetRes struct {
	g.Meta `mime:"application/json"`
}

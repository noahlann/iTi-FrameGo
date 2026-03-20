package user

import (
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

type DetailReq struct {
	g.Meta `path:"/user/{id}" tags:"Sys-User" method:"get" perm:"system.user.info" summary:"查询用户详情"`
	Id     string `p:"id" dc:"用户ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*model.FullUserModel
}

type ListReq struct {
	g.Meta `path:"/user/list" tags:"Sys-User" method:"get" perm:"system.user.list" summary:"查询用户列表，最大限制1000"`
	systemdto.SysUserQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.UserListModel
}

type PageReq struct {
	g.Meta `path:"/user/page" tags:"Sys-User" method:"get" perm:"system.user.list" summary:"分页查询用户列表"`
	systemdto.SysUserQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.UserListModel
	basedto.PageRes
}

type CreateReq struct {
	g.Meta `path:"/user" tags:"Sys-User" method:"post" perm:"system.user.add" summary:"新增用户"`
	systemdto.UserCreateInp
}

type CreateRes struct {
	g.Meta `mime:"application/json"`
}

type UpdateReq struct {
	g.Meta `path:"/user/{id}" tags:"Sys-User" method:"put" perm:"system.user.update" summary:"更新用户"`
	systemdto.UserUpdateInp
}

type UpdateRes struct {
	g.Meta `mime:"application/json"`
}

type DeleteReq struct {
	g.Meta `path:"/user" tags:"Sys-User" method:"delete" perm:"system.user.delete" summary:"删除用户"`
	basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

type DeleteByIdReq struct {
	g.Meta `path:"/user/{id}" tags:"Sys-User" method:"delete" perm:"system.user.delete" summary:"删除单个用户"`
	Id     string `json:"id" p:"id" dc:"用户ID"`
}

type DeleteByIdRes struct {
	g.Meta `mime:"application/json"`
}

type CheckDuplicatedReq struct {
	g.Meta `path:"/user/check" tags:"Sys-User" method:"get" summary:"检查用户存在性"`
	systemdto.UserCheckDuplicatedInp
}

type CheckDuplicatedRes struct {
	g.Meta `mime:"application/json"`
}

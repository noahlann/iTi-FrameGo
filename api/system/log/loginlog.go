package log

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 登录日志列表 ==========

type LoginLogListReq struct {
	g.Meta `path:"/log/login/list" method:"get" tags:"Sys-LoginLog" perm:"system.loginlog.list" summary:"查询登录日志列表"`
	*systemdto.LoginLogQueryInp
}

type LoginLogListRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.LoginLogModel `json:"list"`
}

// ========== 登录日志分页 ==========

type LoginLogPageReq struct {
	g.Meta `path:"/log/login/page" method:"get" tags:"Sys-LoginLog" perm:"system.loginlog.list" summary:"分页查询登录日志列表"`
	*systemdto.LoginLogQueryInp
}

type LoginLogPageRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.LoginLogModel `json:"list"`
	basedto.PageRes
}

// ========== 删除登录日志 ==========

type LoginLogDeleteReq struct {
	g.Meta `path:"/log/login" method:"delete" tags:"Sys-LoginLog" perm:"system.loginlog.delete" summary:"删除登录日志"`
	*basedto.IdsInp
}

type LoginLogDeleteRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 导出登录日志 ==========

type LoginLogExportReq struct {
	g.Meta `path:"/log/login/export" method:"post" tags:"Sys-LoginLog" perm:"system.loginlog.export" summary:"导出登录日志"`
	*systemdto.LoginLogQueryInp
}

type LoginLogExportRes struct {
	g.Meta `mime:"application/json"`
}

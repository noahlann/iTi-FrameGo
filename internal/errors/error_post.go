package errors

import "github.com/gogf/gf/v2/errors/gcode"

// SysPost异常
var (
	ErrSysPostCheckFailed        = gcode.New(CodeSysPostCheckFailed, "sys.post.check.failed", nil)
	ErrSysPostCreateFailed       = gcode.New(CodeSysPostCreateFailed, "sys.post.create.failed", nil)
	ErrSysPostDeleteFailed       = gcode.New(CodeSysPostDeleteFailed, "sys.post.delete.failed", nil)
	ErrSysPostDeleteSelectionReq = gcode.New(CodeSysPostDeleteSelectionReq, "sys.post.delete.selection.required", nil)
	ErrSysPostNameCheckFailed    = gcode.New(CodeSysPostNameCheckFailed, "sys.post.name.check.failed", nil)
	ErrSysPostNameExists         = gcode.New(CodeSysPostNameExists, "sys.post.name.exists", nil)
	ErrSysPostNotFound           = gcode.New(CodeSysPostNotFound, "sys.post.notfound", nil)
	ErrSysPostQueryFailed        = gcode.New(CodeSysPostQueryFailed, "sys.post.query.failed", nil)
	ErrSysPostStatusUpdateFailed = gcode.New(CodeSysPostStatusUpdateFailed, "sys.post.status.update.failed", nil)
	ErrSysPostUpdateFailed       = gcode.New(CodeSysPostUpdateFailed, "sys.post.update.failed", nil)
	ErrSysPostUsersCheckFailed   = gcode.New(CodeSysPostUsersCheckFailed, "sys.post.users.check.failed", nil)
	ErrSysPostUsersExists        = gcode.New(CodeSysPostUsersExists, "sys.post.users.exists", nil)
)

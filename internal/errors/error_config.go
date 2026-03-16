package errors

import "github.com/gogf/gf/v2/errors/gcode"

// SysConfig异常
var (
	ErrSysConfigCreateFailed          = gcode.New(CodeSysConfigCreateFailed, "sys.config.create.failed", nil)
	ErrSysConfigDeleteFailed          = gcode.New(CodeSysConfigDeleteFailed, "sys.config.delete.failed", nil)
	ErrSysConfigDefaultProtected      = gcode.New(CodeSysConfigDefaultProtected, "sys.config.default.protected", nil)
	ErrSysConfigDetailQueryFailed     = gcode.New(CodeSysConfigDetailQueryFailed, "sys.config.detail.query.failed", nil)
	ErrSysConfigGroupItemCreateFailed = gcode.New(CodeSysConfigGroupItemCreateFailed, "sys.config.group.item.create.failed", nil)
	ErrSysConfigGroupItemUpdateFailed = gcode.New(CodeSysConfigGroupItemUpdateFailed, "sys.config.group.item.update.failed", nil)
	ErrSysConfigGroupQueryFailed      = gcode.New(CodeSysConfigGroupQueryFailed, "sys.config.group.query.failed", nil)
	ErrSysConfigGroupRequired         = gcode.New(CodeSysConfigGroupRequired, "sys.config.group.required", nil)
	ErrSysConfigGroupUpdateFailed     = gcode.New(CodeSysConfigGroupUpdateFailed, "sys.config.group.update.failed", nil)
	ErrSysConfigGroupsQueryFailed     = gcode.New(CodeSysConfigGroupsQueryFailed, "sys.config.groups.query.failed", nil)
	ErrSysConfigKeyCheckFailed        = gcode.New(CodeSysConfigKeyCheckFailed, "sys.config.key.check.failed", nil)
	ErrSysConfigKeyExists             = gcode.New(CodeSysConfigKeyExists, "sys.config.key.exists", nil)
	ErrSysConfigListQueryFailed       = gcode.New(CodeSysConfigListQueryFailed, "sys.config.list.query.failed", nil)
	ErrSysConfigNotFound              = gcode.New(CodeSysConfigNotFound, "sys.config.notfound", nil)
	ErrSysConfigQueryFailed           = gcode.New(CodeSysConfigQueryFailed, "sys.config.query.failed", nil)
	ErrSysConfigResetFailed           = gcode.New(CodeSysConfigResetFailed, "sys.config.reset.failed", nil)
	ErrSysConfigUpdateFailed          = gcode.New(CodeSysConfigUpdateFailed, "sys.config.update.failed", nil)
)

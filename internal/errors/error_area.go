package errors

import "github.com/gogf/gf/v2/errors/gcode"

// SysArea异常
var (
	ErrSysAreaNotFound    = gcode.New(CodeSysAreaNotFound, "sys.area.notfound", nil)
	ErrSysAreaQueryFailed = gcode.New(CodeSysAreaQueryFailed, "sys.area.query.failed", nil)
)

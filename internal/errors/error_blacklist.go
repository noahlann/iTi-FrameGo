package errors

import "github.com/gogf/gf/v2/errors/gcode"

// Blacklist异常
var (
	ErrSysBlacklistNotFound = gcode.New(CodeSysBlacklistNotFound, "sys.blacklist.notfound", nil)
	ErrSysBlacklistBlocked  = gcode.New(CodeSysBlacklistBlocked, "common.blacklist.blocked", nil)
)

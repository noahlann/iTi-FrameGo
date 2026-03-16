package errors

import "github.com/gogf/gf/v2/errors/gcode"

// Auth异常
var (
	ErrAuthConfigGetFailed  = gcode.New(CodeAuthConfigGetFailed, "auth.config.get.failed", nil)
	ErrAuthLoginFailed      = gcode.New(CodeAuthLoginFailed, "auth.login.failed", nil)
	ErrAuthSessionGetFailed = gcode.New(CodeAuthSessionGetFailed, "auth.session.get.failed", nil)
	ErrAuthUserLoadFailed   = gcode.New(CodeAuthUserLoadFailed, "auth.user.load.failed", nil)
)

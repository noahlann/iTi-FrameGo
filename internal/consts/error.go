package consts

import (
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/text/gstr"
)

// 数据异常
var (
	ErrDB            = gcode.New(gcode.CodeDbOperationError.Code(), "", nil)
	ErrorRotaPointer = gcode.New(9999, "", nil)
)

// 需要隐藏真实错误的Wrap，开启访问日志后仍然会将真实错误记录
var concealErrorSlice = []gcode.Code{ErrDB, ErrorRotaPointer}

// ErrorMessage 错误显示信息，非debug模式有效
func ErrorMessage(err error) (message string) {
	if err == nil {
		return "操作失败！~"
	}

	message = err.Error()
	for _, e := range concealErrorSlice {
		if gstr.Contains(message, e.Message()) {
			return "操作失败，请稍后重试！~"
		}
	}
	return
}

// User异常 1001~1100
var (
	ErrUserNotFound        = gcode.New(1001, "user.notfound", nil)
	ErrUserExists          = gcode.New(1002, "user.exists", nil)
	ErrUserDisabled        = gcode.New(1003, "user.disabled", nil)
	ErrUserDescryptErr     = gcode.New(1004, "user.descrypt.err", nil)
	ErrUserPasswordErr     = gcode.New(1005, "user.password.err", nil)
	ErrUserCodeErr         = gcode.New(1006, "user.code.err", nil)
	ErrUserUsernameExists  = gcode.New(1007, "user.username.exists", nil)
	ErrUserPhoneBindExists = gcode.New(1008, "user.phone.bind.exists", nil)
	ErrUserPhoneDuplicated = gcode.New(1009, "user.phone.duplicated", nil)
	ErrUserEmailBindExists = gcode.New(1010, "user.email.exists", nil)
	ErrUserEmailDuplicated = gcode.New(1011, "user.email.duplicated", nil)
	ErrUserSocialExists    = gcode.New(1012, "user.social.exists", nil)
)

// Common异常 1101~1200
var (
	ErrCommonSendSmsErr = gcode.New(1101, "common.sendsms.err", nil)
)

// UserAttribute异常 1201~1220
var (
	ErrUserAttributeExists   = gcode.New(1201, "user.attribute.exists", nil)
	ErrUserAttributeNotFound = gcode.New(1202, "user.attribute.notfound", nil)
)

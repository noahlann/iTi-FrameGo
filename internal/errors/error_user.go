package errors

import "github.com/gogf/gf/v2/errors/gcode"

// User异常
var (
	ErrUserNotFound          = gcode.New(CodeUserNotFound, "user.notfound", nil)
	ErrUserExists            = gcode.New(CodeUserExists, "user.exists", nil)
	ErrUserDisabled          = gcode.New(CodeUserDisabled, "user.disabled", nil)
	ErrUserDescryptErr       = gcode.New(CodeUserDescryptErr, "user.descrypt.err", nil)
	ErrUserPasswordErr       = gcode.New(CodeUserPasswordErr, "user.password.err", nil)
	ErrUserUsernameExists    = gcode.New(CodeUserUsernameExists, "user.username.exists", nil)
	ErrUserPhoneBindExists   = gcode.New(CodeUserPhoneBindExists, "user.phone.bind.exists", nil)
	ErrUserPhoneDuplicated   = gcode.New(CodeUserPhoneDuplicated, "user.phone.duplicated", nil)
	ErrUserEmailBindExists   = gcode.New(CodeUserEmailBindExists, "user.email.bind.exists", nil)
	ErrUserEmailDuplicated   = gcode.New(CodeUserEmailDuplicated, "user.email.duplicated", nil)
	ErrUserSocialExists      = gcode.New(CodeUserSocialExists, "user.social.exists", nil)
	ErrUserAttributeExists   = gcode.New(CodeUserAttributeExists, "sys.user_attribute.exists", nil)
	ErrUserAttributeNotFound = gcode.New(CodeUserAttributeNotFound, "sys.user_attribute.notfound", nil)
	ErrUserIdRequired        = gcode.New(CodeUserIdRequired, "user.id.required", nil)
	ErrUserPasswordVerifyReq = gcode.New(CodeUserPasswordVerifyReq, "user.password.verify.required", nil)
)

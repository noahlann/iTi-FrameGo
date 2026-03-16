package errors

import "github.com/gogf/gf/v2/errors/gcode"

// Ems异常
var (
	ErrSysEmsTemplatesEmpty         = gcode.New(CodeSysEmsTemplatesEmpty, "sys.ems.templates.empty", nil)
	ErrSysEmsTemplateNotFound       = gcode.New(CodeSysEmsTemplateNotFound, "sys.ems.template.notfound", nil)
	ErrSysEmsSendTooFrequent        = gcode.New(CodeSysEmsSendTooFrequent, "sys.ems.send.too_frequent", nil)
	ErrSysEmsSendDailyLimit         = gcode.New(CodeSysEmsSendDailyLimit, "sys.ems.send.daily.limit", nil)
	ErrSysEmsEventVerifyUnnecessary = gcode.New(CodeSysEmsEventVerifyUnnecessary, "sys.ems.event.verify.unnecessary", nil)
	ErrSysEmsCodeInvalid            = gcode.New(CodeSysEmsCodeInvalid, "sys.ems.code.invalid", nil)
	ErrSysEmsCodeRetryLimit         = gcode.New(CodeSysEmsCodeRetryLimit, "sys.ems.code.retry.limit", nil)
	ErrSysEmsCodeUsed               = gcode.New(CodeSysEmsCodeUsed, "sys.ems.code.used", nil)
	ErrSysEmsCodeExpired            = gcode.New(CodeSysEmsCodeExpired, "sys.ems.code.expired", nil)
	ErrSysEmsCodeMismatch           = gcode.New(CodeSysEmsCodeMismatch, "sys.ems.code.mismatch", nil)
)

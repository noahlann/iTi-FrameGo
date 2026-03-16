package errors

import "github.com/gogf/gf/v2/errors/gcode"

// Sms异常
var (
	ErrSysSmsContentOrCodeRequired       = gcode.New(CodeSysSmsContentOrCodeRequired, "sys.sms.content_or_code.required", nil)
	ErrSysSmsSendTooFrequent             = gcode.New(CodeSysSmsSendTooFrequent, "sys.sms.send.too_frequent", nil)
	ErrSysSmsSendDailyLimit              = gcode.New(CodeSysSmsSendDailyLimit, "sys.sms.send.daily.limit", nil)
	ErrSysSmsTemplateAliyunUnconfigured  = gcode.New(CodeSysSmsTemplateAliyunUnconfigured, "sys.sms.template.aliyun.unconfigured", nil)
	ErrSysSmsTemplateTencentUnconfigured = gcode.New(CodeSysSmsTemplateTencentUnconfigured, "sys.sms.template.tencent.unconfigured", nil)
	ErrSysSmsTemplateNotFound            = gcode.New(CodeSysSmsTemplateNotFound, "sys.sms.template.notfound", nil)
	ErrSysSmsDriverUnsupported           = gcode.New(CodeSysSmsDriverUnsupported, "sys.sms.driver.unsupported", nil)
	ErrSysSmsCodeSendFirst               = gcode.New(CodeSysSmsCodeSendFirst, "sys.sms.code.send.first", nil)
	ErrSysSmsCodeRetryLimit              = gcode.New(CodeSysSmsCodeRetryLimit, "sys.sms.code.retry.limit", nil)
	ErrSysSmsCodeUsed                    = gcode.New(CodeSysSmsCodeUsed, "sys.sms.code.used", nil)
	ErrSysSmsCodeExpired                 = gcode.New(CodeSysSmsCodeExpired, "sys.sms.code.expired", nil)
	ErrSysSmsCodeInvalid                 = gcode.New(CodeSysSmsCodeInvalid, "sys.sms.code.invalid", nil)
)

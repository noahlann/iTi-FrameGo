package errors

import (
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/text/gstr"
)

// 数据异常
var (
	ErrDB            = gcode.New(gcode.CodeDbOperationError.Code(), "", nil)
	ErrorRotaPointer = gcode.New(CodePointerConvertFailed, "", nil)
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

// Generic异常 1000~2000
var (
	ErrGenericOperationFailed    = gcode.New(CodeGenericOperationFailed, "generic.operation.failed", nil)
	ErrGenericCreateFailed       = gcode.New(CodeGenericCreateFailed, "generic.create.failed", nil)
	ErrGenericUpdateFailed       = gcode.New(CodeGenericUpdateFailed, "generic.update.failed", nil)
	ErrGenericDeleteFailed       = gcode.New(CodeGenericDeleteFailed, "generic.delete.failed", nil)
	ErrGenericValidationFailed   = gcode.New(CodeGenericValidationFailed, "generic.validation.failed", nil)
	ErrGenericParameterRequired  = gcode.New(CodeGenericParameterRequired, "generic.parameter.required", nil)
	ErrGenericQueryFailed        = gcode.New(CodeGenericQueryFailed, "generic.query.failed", nil)
	ErrGenericConvertFailed      = gcode.New(CodeGenericConvertFailed, "generic.convert.failed", nil)
	ErrGenericConfigurationError = gcode.New(CodeGenericConfigurationError, "generic.configuration.error", nil)
	ErrGenericWriteFailed        = gcode.New(CodeGenericWriteFailed, "generic.write.failed", nil)
)

func GenericOperationFailed(target string) gcode.Code {
	return gcode.WithCode(ErrGenericOperationFailed, target)
}

func GenericCreateFailed(target string) gcode.Code {
	return gcode.WithCode(ErrGenericCreateFailed, target)
}

func GenericUpdateFailed(target string) gcode.Code {
	return gcode.WithCode(ErrGenericUpdateFailed, target)
}

func GenericDeleteFailed(target string) gcode.Code {
	return gcode.WithCode(ErrGenericDeleteFailed, target)
}

func GenericValidationFailed(target string) gcode.Code {
	return gcode.WithCode(ErrGenericValidationFailed, target)
}

func GenericParameterRequired(param string) gcode.Code {
	return gcode.WithCode(ErrGenericParameterRequired, param)
}

func GenericQueryFailed(target string) gcode.Code {
	return gcode.WithCode(ErrGenericQueryFailed, target)
}

func GenericConvertFailed(target string) gcode.Code {
	return gcode.WithCode(ErrGenericConvertFailed, target)
}

func GenericConfigurationError(target string) gcode.Code {
	return gcode.WithCode(ErrGenericConfigurationError, target)
}

func GenericWriteFailed(target string) gcode.Code {
	return gcode.WithCode(ErrGenericWriteFailed, target)
}

package errs

import (
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

func Code(code int, key string, detail ...any) gcode.Code {
	if len(detail) == 0 {
		return gcode.New(code, key, nil)
	}
	if len(detail) == 1 {
		return gcode.New(code, key, detail[0])
	}
	return gcode.New(code, key, detail)
}

func New(source any, detail ...any) error {
	code := codeOf(source)
	if code == nil {
		return gerror.NewCode(gcode.CodeInternalError)
	}
	if len(detail) == 0 {
		return gerror.NewCode(code)
	}
	return gerror.NewCode(gcode.WithCode(code, detail))
}

func Wrap(source any, err error, detail ...any) error {
	if err == nil {
		return nil
	}
	code := codeOf(source)
	if code == nil {
		return gerror.WrapCode(gcode.CodeInternalError, err)
	}
	if len(detail) == 0 {
		return gerror.WrapCode(code, err)
	}
	return gerror.WrapCode(gcode.WithCode(code, detail), err)
}

func WrapIfNoCode(source any, err error, detail ...any) error {
	if err == nil {
		return nil
	}
	if gerror.Code(err).Code() != gcode.CodeNil.Code() {
		return err
	}
	return Wrap(source, err, detail...)
}

func codeOf(source any) gcode.Code {
	switch v := source.(type) {
	case nil:
		return nil
	case gcode.Code:
		return v
	case error:
		return gerror.Code(v)
	default:
		return nil
	}
}

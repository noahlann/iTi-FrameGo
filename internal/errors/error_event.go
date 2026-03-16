package errors

import "github.com/gogf/gf/v2/errors/gcode"

// Event异常
var (
	ErrSysEventPayloadInvalid = gcode.New(CodeSysEventPayloadInvalid, "sys.event.payload.invalid", nil)
	ErrSysEventLogNotFound    = gcode.New(CodeSysEventLogNotFound, "sys.event.log.notfound", nil)
)

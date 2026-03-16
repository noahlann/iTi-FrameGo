package errors

import "github.com/gogf/gf/v2/errors/gcode"

// Audit异常
var (
	ErrSysAuditNotFound = gcode.New(CodeSysAuditNotFound, "sys.audit.notfound", nil)
)

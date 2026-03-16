package errors

import "github.com/gogf/gf/v2/errors/gcode"

// SysDept异常
var (
	ErrSysDeptCheckFailed           = gcode.New(CodeSysDeptCheckFailed, "sys.dept.check.failed", nil)
	ErrSysDeptChildrenCheckFailed   = gcode.New(CodeSysDeptChildrenCheckFailed, "sys.dept.children.check.failed", nil)
	ErrSysDeptChildrenExists        = gcode.New(CodeSysDeptChildrenExists, "sys.dept.children.exists", nil)
	ErrSysDeptCreateFailed          = gcode.New(CodeSysDeptCreateFailed, "sys.dept.create.failed", nil)
	ErrSysDeptDeleteFailed          = gcode.New(CodeSysDeptDeleteFailed, "sys.dept.delete.failed", nil)
	ErrSysDeptDeleteSelectionReq    = gcode.New(CodeSysDeptDeleteSelectionReq, "sys.dept.delete.selection.required", nil)
	ErrSysDeptDescendantCheckFailed = gcode.New(CodeSysDeptDescendantCheckFailed, "sys.dept.descendant.check.failed", nil)
	ErrSysDeptMoveDescendant        = gcode.New(CodeSysDeptMoveDescendant, "sys.dept.move.descendant", nil)
	ErrSysDeptMoveSelf              = gcode.New(CodeSysDeptMoveSelf, "sys.dept.move.self", nil)
	ErrSysDeptNameCheckFailed       = gcode.New(CodeSysDeptNameCheckFailed, "sys.dept.name.check.failed", nil)
	ErrSysDeptNameExists            = gcode.New(CodeSysDeptNameExists, "sys.dept.name.exists", nil)
	ErrSysDeptNotFound              = gcode.New(CodeSysDeptNotFound, "sys.dept.notfound", nil)
	ErrSysDeptParentNotFound        = gcode.New(CodeSysDeptParentNotFound, "sys.dept.parent.notfound", nil)
	ErrSysDeptParentCheckFailed     = gcode.New(CodeSysDeptParentCheckFailed, "sys.dept.parent.check.failed", nil)
	ErrSysDeptQueryFailed           = gcode.New(CodeSysDeptQueryFailed, "sys.dept.query.failed", nil)
	ErrSysDeptStatusUpdateFailed    = gcode.New(CodeSysDeptStatusUpdateFailed, "sys.dept.status.update.failed", nil)
	ErrSysDeptUpdateFailed          = gcode.New(CodeSysDeptUpdateFailed, "sys.dept.update.failed", nil)
	ErrSysDeptUsersCheckFailed      = gcode.New(CodeSysDeptUsersCheckFailed, "sys.dept.users.check.failed", nil)
	ErrSysDeptUsersExists           = gcode.New(CodeSysDeptUsersExists, "sys.dept.users.exists", nil)
)

package errors

import "github.com/gogf/gf/v2/errors/gcode"

// SysMenu异常
var (
	ErrSysMenuAuthCodeCheckFailed      = gcode.New(CodeSysMenuAuthCodeCheckFailed, "sys.menu.auth_code.check.failed", nil)
	ErrSysMenuAuthCodeExists           = gcode.New(CodeSysMenuAuthCodeExists, "sys.menu.auth_code.exists", nil)
	ErrSysMenuCheckFailed              = gcode.New(CodeSysMenuCheckFailed, "sys.menu.check.failed", nil)
	ErrSysMenuChildrenCheckFailed      = gcode.New(CodeSysMenuChildrenCheckFailed, "sys.menu.children.check.failed", nil)
	ErrSysMenuChildrenExists           = gcode.New(CodeSysMenuChildrenExists, "sys.menu.children.exists", nil)
	ErrSysMenuCreateFailed             = gcode.New(CodeSysMenuCreateFailed, "sys.menu.create.failed", nil)
	ErrSysMenuDeleteFailed             = gcode.New(CodeSysMenuDeleteFailed, "sys.menu.delete.failed", nil)
	ErrSysMenuDeleteSelectionRequired  = gcode.New(CodeSysMenuDeleteSelectionRequired, "sys.menu.delete.selection.required", nil)
	ErrSysMenuDescendantCheckFailed    = gcode.New(CodeSysMenuDescendantCheckFailed, "sys.menu.descendant.check.failed", nil)
	ErrSysMenuMoveDescendant           = gcode.New(CodeSysMenuMoveDescendant, "sys.menu.move.descendant", nil)
	ErrSysMenuMoveSelf                 = gcode.New(CodeSysMenuMoveSelf, "sys.menu.move.self", nil)
	ErrSysMenuNotFound                 = gcode.New(CodeSysMenuNotFound, "sys.menu.notfound", nil)
	ErrSysMenuParentNotFound           = gcode.New(CodeSysMenuParentNotFound, "sys.menu.parent.notfound", nil)
	ErrSysMenuParentCheckFailed        = gcode.New(CodeSysMenuParentCheckFailed, "sys.menu.parent.check.failed", nil)
	ErrSysMenuQueryFailed              = gcode.New(CodeSysMenuQueryFailed, "sys.menu.query.failed", nil)
	ErrSysMenuRoleMenusQueryFailed     = gcode.New(CodeSysMenuRoleMenusQueryFailed, "sys.menu.role_menus.query.failed", nil)
	ErrSysMenuRoleRelationDeleteFailed = gcode.New(CodeSysMenuRoleRelationDeleteFailed, "sys.menu.role_relation.delete.failed", nil)
	ErrSysMenuStatusUpdateFailed       = gcode.New(CodeSysMenuStatusUpdateFailed, "sys.menu.status.update.failed", nil)
	ErrSysMenuUpdateFailed             = gcode.New(CodeSysMenuUpdateFailed, "sys.menu.update.failed", nil)
	ErrSysMenuUserRolesQueryFailed     = gcode.New(CodeSysMenuUserRolesQueryFailed, "sys.menu.user_roles.query.failed", nil)
)

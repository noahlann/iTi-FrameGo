package errors

import "github.com/gogf/gf/v2/errors/gcode"

// SysResource异常
var (
	ErrSysResourceCheckFailed              = gcode.New(CodeSysResourceCheckFailed, "sys.resource.check.failed", nil)
	ErrSysResourceCodeCheckFailed          = gcode.New(CodeSysResourceCodeCheckFailed, "sys.resource.code.check.failed", nil)
	ErrSysResourceCodeExists               = gcode.New(CodeSysResourceCodeExists, "sys.resource.code.exists", nil)
	ErrSysResourceCreateFailed             = gcode.New(CodeSysResourceCreateFailed, "sys.resource.create.failed", nil)
	ErrSysResourceDeleteFailed             = gcode.New(CodeSysResourceDeleteFailed, "sys.resource.delete.failed", nil)
	ErrSysResourceDeleteSelectionReq       = gcode.New(CodeSysResourceDeleteSelectionReq, "sys.resource.delete.selection.required", nil)
	ErrSysResourceNotFound                 = gcode.New(CodeSysResourceNotFound, "sys.resource.notfound", nil)
	ErrSysResourceQueryFailed              = gcode.New(CodeSysResourceQueryFailed, "sys.resource.query.failed", nil)
	ErrSysResourceRoleRelationDeleteFailed = gcode.New(CodeSysResourceRoleRelationDeleteFailed, "sys.resource.role_relation.delete.failed", nil)
	ErrSysResourceRoleRelationSyncFailed   = gcode.New(CodeSysResourceRoleRelationSyncFailed, "sys.resource.role_relation.sync.failed", nil)
	ErrSysResourceStatusUpdateFailed       = gcode.New(CodeSysResourceStatusUpdateFailed, "sys.resource.status.update.failed", nil)
	ErrSysResourceUpdateFailed             = gcode.New(CodeSysResourceUpdateFailed, "sys.resource.update.failed", nil)
)

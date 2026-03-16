package errors

import "github.com/gogf/gf/v2/errors/gcode"

// SysDict异常
var (
	ErrSysDictDataCheckFailed        = gcode.New(CodeSysDictDataCheckFailed, "sys.dict.data.check.failed", nil)
	ErrSysDictDataCreateFailed       = gcode.New(CodeSysDictDataCreateFailed, "sys.dict.data.create.failed", nil)
	ErrSysDictDataDeleteSelectionReq = gcode.New(CodeSysDictDataDeleteSelectionReq, "sys.dict.data.delete.selection.required", nil)
	ErrSysDictDataDeleteFailed       = gcode.New(CodeSysDictDataDeleteFailed, "sys.dict.data.delete.failed", nil)
	ErrSysDictDataNotFound           = gcode.New(CodeSysDictDataNotFound, "sys.dict.data.notfound", nil)
	ErrSysDictDataQueryFailed        = gcode.New(CodeSysDictDataQueryFailed, "sys.dict.data.query.failed", nil)
	ErrSysDictDataStatusUpdateFailed = gcode.New(CodeSysDictDataStatusUpdateFailed, "sys.dict.data.status.update.failed", nil)
	ErrSysDictDataTypeCheckFailed    = gcode.New(CodeSysDictDataTypeCheckFailed, "sys.dict.data.type.check.failed", nil)
	ErrSysDictDataUpdateFailed       = gcode.New(CodeSysDictDataUpdateFailed, "sys.dict.data.update.failed", nil)
	ErrSysDictDataValueCheckFailed   = gcode.New(CodeSysDictDataValueCheckFailed, "sys.dict.data.value.check.failed", nil)
	ErrSysDictDataValueExists        = gcode.New(CodeSysDictDataValueExists, "sys.dict.data.value.exists", nil)
	ErrSysDictTypeCheckFailed        = gcode.New(CodeSysDictTypeCheckFailed, "sys.dict.type.check.failed", nil)
	ErrSysDictTypeCodeCheckFailed    = gcode.New(CodeSysDictTypeCodeCheckFailed, "sys.dict.type.code.check.failed", nil)
	ErrSysDictTypeCodeExists         = gcode.New(CodeSysDictTypeCodeExists, "sys.dict.type.code.exists", nil)
	ErrSysDictTypeCodeSyncFailed     = gcode.New(CodeSysDictTypeCodeSyncFailed, "sys.dict.type.code.sync.failed", nil)
	ErrSysDictTypeCreateFailed       = gcode.New(CodeSysDictTypeCreateFailed, "sys.dict.type.create.failed", nil)
	ErrSysDictTypeDataCheckFailed    = gcode.New(CodeSysDictTypeDataCheckFailed, "sys.dict.type.data.check.failed", nil)
	ErrSysDictTypeDataExists         = gcode.New(CodeSysDictTypeDataExists, "sys.dict.type.data.exists", nil)
	ErrSysDictTypeDeleteSelectionReq = gcode.New(CodeSysDictTypeDeleteSelectionReq, "sys.dict.type.delete.selection.required", nil)
	ErrSysDictTypeDeleteFailed       = gcode.New(CodeSysDictTypeDeleteFailed, "sys.dict.type.delete.failed", nil)
	ErrSysDictTypeNotFound           = gcode.New(CodeSysDictTypeNotFound, "sys.dict.type.notfound", nil)
	ErrSysDictTypeQueryFailed        = gcode.New(CodeSysDictTypeQueryFailed, "sys.dict.type.query.failed", nil)
	ErrSysDictTypeStatusUpdateFailed = gcode.New(CodeSysDictTypeStatusUpdateFailed, "sys.dict.type.status.update.failed", nil)
	ErrSysDictTypeUpdateFailed       = gcode.New(CodeSysDictTypeUpdateFailed, "sys.dict.type.update.failed", nil)
)

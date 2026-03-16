package errors_test

import (
	ierrs "iTi-FrameGo/internal/errors"
	"testing"
)

func TestGenericCodes(t *testing.T) {
	if ierrs.ErrGenericOperationFailed.Code() < 1000 || ierrs.ErrGenericOperationFailed.Code() > 2000 {
		t.Fatalf("generic code out of range: %d", ierrs.ErrGenericOperationFailed.Code())
	}

	if ierrs.GenericCreateFailed("用户").Code() != ierrs.CodeGenericCreateFailed {
		t.Fatalf("unexpected generic create code: got=%d want=%d", ierrs.GenericCreateFailed("用户").Code(), ierrs.CodeGenericCreateFailed)
	}
	if ierrs.GenericWriteFailed("日志").Code() != ierrs.CodeGenericWriteFailed {
		t.Fatalf("unexpected generic write code: got=%d want=%d", ierrs.GenericWriteFailed("日志").Code(), ierrs.CodeGenericWriteFailed)
	}
}

func TestBusinessCodes(t *testing.T) {
	if ierrs.ErrUserNotFound.Code() != ierrs.CodeUserNotFound {
		t.Fatalf("unexpected user code: got=%d want=%d", ierrs.ErrUserNotFound.Code(), ierrs.CodeUserNotFound)
	}
	if ierrs.ErrUserAttributeExists.Code() != ierrs.CodeUserAttributeExists {
		t.Fatalf("unexpected user-attribute exists code: got=%d want=%d", ierrs.ErrUserAttributeExists.Code(), ierrs.CodeUserAttributeExists)
	}
	if ierrs.ErrUserAttributeNotFound.Code() != ierrs.CodeUserAttributeNotFound {
		t.Fatalf("unexpected user-attribute notfound code: got=%d want=%d", ierrs.ErrUserAttributeNotFound.Code(), ierrs.CodeUserAttributeNotFound)
	}
	if ierrs.ErrNosObjectNotFound.Code() != ierrs.CodeNosObjectNotFound {
		t.Fatalf("unexpected nos object code: got=%d want=%d", ierrs.ErrNosObjectNotFound.Code(), ierrs.CodeNosObjectNotFound)
	}
	if ierrs.ErrNosBlobNotFound.Code() != ierrs.CodeNosBlobNotFound {
		t.Fatalf("unexpected nos blob code: got=%d want=%d", ierrs.ErrNosBlobNotFound.Code(), ierrs.CodeNosBlobNotFound)
	}
	if ierrs.ErrSysAreaNotFound.Code() != ierrs.CodeSysAreaNotFound {
		t.Fatalf("unexpected area-notfound code: got=%d want=%d", ierrs.ErrSysAreaNotFound.Code(), ierrs.CodeSysAreaNotFound)
	}
	if ierrs.ErrSysAreaQueryFailed.Code() != ierrs.CodeSysAreaQueryFailed {
		t.Fatalf("unexpected area-query code: got=%d want=%d", ierrs.ErrSysAreaQueryFailed.Code(), ierrs.CodeSysAreaQueryFailed)
	}
	if ierrs.ErrSysMenuNotFound.Code() != ierrs.CodeSysMenuNotFound {
		t.Fatalf("unexpected menu-notfound code: got=%d want=%d", ierrs.ErrSysMenuNotFound.Code(), ierrs.CodeSysMenuNotFound)
	}
	if ierrs.ErrSysRoleCodeExists.Code() != ierrs.CodeSysRoleCodeExists {
		t.Fatalf("unexpected role-code-exists code: got=%d want=%d", ierrs.ErrSysRoleCodeExists.Code(), ierrs.CodeSysRoleCodeExists)
	}
	if ierrs.ErrSysDeptNotFound.Code() != ierrs.CodeSysDeptNotFound {
		t.Fatalf("unexpected dept-notfound code: got=%d want=%d", ierrs.ErrSysDeptNotFound.Code(), ierrs.CodeSysDeptNotFound)
	}
	if ierrs.ErrSysPostNotFound.Code() != ierrs.CodeSysPostNotFound {
		t.Fatalf("unexpected post-notfound code: got=%d want=%d", ierrs.ErrSysPostNotFound.Code(), ierrs.CodeSysPostNotFound)
	}
	if ierrs.ErrSysResourceNotFound.Code() != ierrs.CodeSysResourceNotFound {
		t.Fatalf("unexpected resource-notfound code: got=%d want=%d", ierrs.ErrSysResourceNotFound.Code(), ierrs.CodeSysResourceNotFound)
	}
	if ierrs.ErrSysConfigNotFound.Code() != ierrs.CodeSysConfigNotFound {
		t.Fatalf("unexpected config-notfound code: got=%d want=%d", ierrs.ErrSysConfigNotFound.Code(), ierrs.CodeSysConfigNotFound)
	}
	if ierrs.ErrSysDictTypeNotFound.Code() != ierrs.CodeSysDictTypeNotFound {
		t.Fatalf("unexpected dict-type-notfound code: got=%d want=%d", ierrs.ErrSysDictTypeNotFound.Code(), ierrs.CodeSysDictTypeNotFound)
	}
	if ierrs.ErrSysDictDataNotFound.Code() != ierrs.CodeSysDictDataNotFound {
		t.Fatalf("unexpected dict-data-notfound code: got=%d want=%d", ierrs.ErrSysDictDataNotFound.Code(), ierrs.CodeSysDictDataNotFound)
	}
	if ierrs.ErrSysSmsCodeInvalid.Code() != ierrs.CodeSysSmsCodeInvalid {
		t.Fatalf("unexpected sms code: got=%d want=%d", ierrs.ErrSysSmsCodeInvalid.Code(), ierrs.CodeSysSmsCodeInvalid)
	}
	if ierrs.ErrSysEmsCodeInvalid.Code() != ierrs.CodeSysEmsCodeInvalid {
		t.Fatalf("unexpected ems code: got=%d want=%d", ierrs.ErrSysEmsCodeInvalid.Code(), ierrs.CodeSysEmsCodeInvalid)
	}
	if ierrs.ErrSysEventPayloadInvalid.Code() != ierrs.CodeSysEventPayloadInvalid {
		t.Fatalf("unexpected event code: got=%d want=%d", ierrs.ErrSysEventPayloadInvalid.Code(), ierrs.CodeSysEventPayloadInvalid)
	}
	if ierrs.ErrSysBlacklistNotFound.Code() != ierrs.CodeSysBlacklistNotFound {
		t.Fatalf("unexpected blacklist code: got=%d want=%d", ierrs.ErrSysBlacklistNotFound.Code(), ierrs.CodeSysBlacklistNotFound)
	}
	if ierrs.ErrSysAuditNotFound.Code() != ierrs.CodeSysAuditNotFound {
		t.Fatalf("unexpected audit code: got=%d want=%d", ierrs.ErrSysAuditNotFound.Code(), ierrs.CodeSysAuditNotFound)
	}
}

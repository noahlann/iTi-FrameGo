package errors

import "github.com/gogf/gf/v2/errors/gcode"

// Nos异常 10201~10300
var (
	ErrNosObjectIdentifierRequired = gcode.New(CodeNosObjectIdentifierRequired, "nos.object.identifier.required", nil)
	ErrNosObjectInfoRequired       = gcode.New(CodeNosObjectInfoRequired, "nos.object.info.required", nil)
	ErrNosObjectNotFound           = gcode.New(CodeNosObjectNotFound, "nos.object.notfound", nil)
	ErrNosFileRequired             = gcode.New(CodeNosFileRequired, "nos.file.required", nil)
	ErrNosBlobNotFound             = gcode.New(CodeNosBlobNotFound, "nos.blob.notfound", nil)
	ErrNosThumbnailUnsupported     = gcode.New(CodeNosThumbnailUnsupported, "nos.thumbnail.unsupported", nil)
	ErrNosThumbnailGenerateFail    = gcode.New(CodeNosThumbnailGenerateFail, "nos.thumbnail.generate.failed", nil)
	ErrNosShareNotFound            = gcode.New(CodeNosShareNotFound, "nos.share.notfound", nil)
	ErrNosSharePasswordInvalid     = gcode.New(CodeNosSharePasswordInvalid, "nos.share.password.invalid", nil)
	ErrNosShareExpired             = gcode.New(CodeNosShareExpired, "nos.share.expired", nil)
	ErrNosShareAccessLimit         = gcode.New(CodeNosShareAccessLimit, "nos.share.access.limit", nil)
	ErrNosVersionNotFound          = gcode.New(CodeNosVersionNotFound, "nos.version.notfound", nil)
	ErrNosTaskDuplicate            = gcode.New(CodeNosTaskDuplicate, "nos.task.duplicate", nil)
	ErrNosTaskNotFound             = gcode.New(CodeNosTaskNotFound, "nos.task.notfound", nil)
	ErrNosDriverNotFound           = gcode.New(CodeNosDriverNotFound, "nos.driver.notfound", nil)
	ErrNosThumbnailStatusInvalid   = gcode.New(CodeNosThumbnailStatusInvalid, "nos.thumbnail.status.invalid", nil)
	ErrNosStorageUploadFailed      = gcode.New(CodeNosStorageUploadFailed, "nos.storage.upload.failed", nil)
	ErrNosStorageDownloadFailed    = gcode.New(CodeNosStorageDownloadFailed, "nos.storage.download.failed", nil)
	ErrNosStorageMergeFailed       = gcode.New(CodeNosStorageMergeFailed, "nos.storage.merge.failed", nil)
	ErrNosStorageOperationFailed   = gcode.New(CodeNosStorageOperationFailed, "nos.storage.operation.failed", nil)
	ErrNosParameterInvalid         = gcode.New(CodeNosParameterInvalid, "nos.parameter.invalid", nil)
	ErrNosAccessDenied             = gcode.New(CodeNosAccessDenied, "nos.access.denied", nil)
	ErrNosHashMismatch             = gcode.New(CodeNosHashMismatch, "nos.hash.mismatch", nil)
)

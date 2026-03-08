package storager

import (
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

// Storager 错误码 (50001-50100)
// Message 使用 i18n key，与 i18n/zh-CN/storager.toml 对应
const (
	CodeDriverNotFound      = 50001 // 驱动不存在
	CodeObjectNotFound      = 50002 // 对象不存在
	CodeUploadFailed        = 50003 // 上传失败
	CodeDownloadFailed      = 50004 // 下载失败
	CodeDeleteFailed        = 50005 // 删除失败
	CodeInvalidObjectKey    = 50006 // 无效的对象键
	CodeMultipartNotFound   = 50007 // 分片上传进度不存在
	CodePartAlreadyUploaded = 50008 // 分片已上传
	CodeInvalidFileType     = 50009 // 文件类型不允许
	CodeFileTooLarge        = 50010 // 文件过大
	CodeDriverInitFailed    = 50011 // 驱动初始化失败
	CodeInvalidConfig       = 50012 // 配置无效
	CodeMergeFailed         = 50013 // 分片合并失败
	CodeStorageError        = 50099 // 通用存储错误
)

// i18n key 定义
const (
	I18nDriverNotFound      = "storager.driver.notfound"
	I18nObjectNotFound      = "storager.object.notfound"
	I18nUploadFailed        = "storager.upload.failed"
	I18nDownloadFailed      = "storager.download.failed"
	I18nDeleteFailed        = "storager.delete.failed"
	I18nInvalidObjectKey    = "storager.objectkey.invalid"
	I18nMultipartNotFound   = "storager.multipart.notfound"
	I18nPartAlreadyUploaded = "storager.part.uploaded"
	I18nInvalidFileType     = "storager.filetype.invalid"
	I18nFileTooLarge        = "storager.file.toolarge"
	I18nDriverInitFailed    = "storager.driver.initfailed"
	I18nInvalidConfig       = "storager.config.invalid"
	I18nMergeFailed         = "storager.merge.failed"
	I18nStorageError        = "storager.storage.error"
)

// 预定义错误（所有错误都预先定义，不动态创建）
var (
	ErrDriverNotFound      = gerror.NewCode(gcode.New(CodeDriverNotFound, I18nDriverNotFound, nil))
	ErrObjectNotFound      = gerror.NewCode(gcode.New(CodeObjectNotFound, I18nObjectNotFound, nil))
	ErrUploadFailed        = gerror.NewCode(gcode.New(CodeUploadFailed, I18nUploadFailed, nil))
	ErrDownloadFailed      = gerror.NewCode(gcode.New(CodeDownloadFailed, I18nDownloadFailed, nil))
	ErrDeleteFailed        = gerror.NewCode(gcode.New(CodeDeleteFailed, I18nDeleteFailed, nil))
	ErrInvalidObjectKey    = gerror.NewCode(gcode.New(CodeInvalidObjectKey, I18nInvalidObjectKey, nil))
	ErrMultipartNotFound   = gerror.NewCode(gcode.New(CodeMultipartNotFound, I18nMultipartNotFound, nil))
	ErrPartAlreadyUploaded = gerror.NewCode(gcode.New(CodePartAlreadyUploaded, I18nPartAlreadyUploaded, nil))
	ErrInvalidFileType     = gerror.NewCode(gcode.New(CodeInvalidFileType, I18nInvalidFileType, nil))
	ErrFileTooLarge        = gerror.NewCode(gcode.New(CodeFileTooLarge, I18nFileTooLarge, nil))
	ErrDriverInitFailed    = gerror.NewCode(gcode.New(CodeDriverInitFailed, I18nDriverInitFailed, nil))
	ErrInvalidConfig       = gerror.NewCode(gcode.New(CodeInvalidConfig, I18nInvalidConfig, nil))
	ErrMergeFailed         = gerror.NewCode(gcode.New(CodeMergeFailed, I18nMergeFailed, nil))
	ErrStorageError        = gerror.NewCode(gcode.New(CodeStorageError, I18nStorageError, nil))
)

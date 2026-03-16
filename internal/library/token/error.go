package token

import (
	"errors"
	"iTi-FrameGo/utility/errs"

	"github.com/click33/sa-token-go/core"
	"github.com/click33/sa-token-go/core/manager"
	"github.com/click33/sa-token-go/core/security"
	"github.com/gogf/gf/v2/errors/gerror"
)

// Token 错误码 (10001-10100)
// Message 使用 i18n key，与 i18n/zh-CN/token.toml 对应
// 注意：HTTP 状态码由 token/middleware.go 中的 exitUnauthorized 显式设置为 401
const (
	CodeNotLogin        = 10001 // 未登录
	CodeTokenInvalid    = 10002 // 凭证无效
	CodeTokenExpired    = 10003 // 凭证已过期
	CodeAccountDisabled = 10004 // 账号已被禁用
	CodeKickedOut       = 10005 // 已被踢下线
	CodeActivityTimeout = 10006 // 活跃超时
	CodeTokenReplaced   = 10007 // Token被替换（其他设备登录）
	CodePluginNotFound  = 10008 // Plugin未找到
	CodeContextNotInit  = 10009 // 上下文未初始化
	CodeStorageError    = 10010 // 存储错误
	CodeInvalidParam    = 10011 // 无效的参数
	CodeSessionError    = 10012 // Session操作错误
	CodeRefreshDisabled = 10013 // refresh 功能未启用
	CodeRefreshInvalid  = 10014 // refresh token 无效
	CodeRefreshExpired  = 10015 // refresh token 已过期
	CodeRefreshFailed   = 10016 // refresh 处理失败
)

// i18n key 定义
const (
	I18nTokenInvalid    = "token.invalid"
	I18nTokenExpired    = "token.expired"
	I18nAccountDisabled = "token.account.disabled"
	I18nKickedOut       = "token.kickedout"
	I18nActivityTimeout = "token.activity.timeout"
	I18nTokenReplaced   = "token.replaced"
	I18nStorageError    = "token.storage.error"
	I18nInvalidParam    = "token.invalid.param"
	I18nSessionError    = "token.session.error"
	I18nPluginNotFound  = "token.plugin.notfound"
	I18nContextNotInit  = "token.context.notinit"
	I18nNotLogin        = "token.notlogin"
	I18nRefreshDisabled = "token.refresh.disabled"
	I18nRefreshInvalid  = "token.refresh.invalid"
	I18nRefreshExpired  = "token.refresh.expired"
	I18nRefreshFailed   = "token.refresh.failed"
)

// 错误定义
var (
	ErrPluginNotFound  = errs.New(errs.Code(CodePluginNotFound, I18nPluginNotFound))
	ErrContextNotInit  = errs.New(errs.Code(CodeContextNotInit, I18nContextNotInit))
	ErrNotLogin        = errs.New(errs.Code(CodeNotLogin, I18nNotLogin))
	ErrRefreshDisabled = errs.New(errs.Code(CodeRefreshDisabled, I18nRefreshDisabled))
)

// 错误码到 i18n key 的映射
var codeToI18nKey = map[int]string{
	CodeTokenInvalid:    I18nTokenInvalid,
	CodeTokenExpired:    I18nTokenExpired,
	CodeAccountDisabled: I18nAccountDisabled,
	CodeKickedOut:       I18nKickedOut,
	CodeActivityTimeout: I18nActivityTimeout,
	CodeTokenReplaced:   I18nTokenReplaced,
	CodeStorageError:    I18nStorageError,
	CodeInvalidParam:    I18nInvalidParam,
	CodeSessionError:    I18nSessionError,
	CodePluginNotFound:  I18nPluginNotFound,
	CodeContextNotInit:  I18nContextNotInit,
	CodeNotLogin:        I18nNotLogin,
	CodeRefreshDisabled: I18nRefreshDisabled,
	CodeRefreshInvalid:  I18nRefreshInvalid,
	CodeRefreshExpired:  I18nRefreshExpired,
	CodeRefreshFailed:   I18nRefreshFailed,
}

// saTokenCodeMap Sa-Token 错误码映射
var saTokenCodeMap = map[int]int{
	core.CodeTokenInvalid:     CodeTokenInvalid,
	core.CodeTokenExpired:     CodeTokenExpired,
	core.CodeAccountDisabled:  CodeAccountDisabled,
	core.CodeKickedOut:        CodeKickedOut,
	core.CodeActiveTimeout:    CodeActivityTimeout,
	core.CodeMaxLoginCount:    CodeTokenReplaced,
	core.CodeStorageError:     CodeStorageError,
	core.CodeInvalidParameter: CodeInvalidParam,
	core.CodeSessionError:     CodeSessionError,
	core.CodeNotLogin:         CodeNotLogin,
	core.CodeNotFound:         CodeTokenInvalid,
	core.CodeServerError:      CodeStorageError,
}

// saManagerErrMap Sa-Token Manager 错误映射
var saManagerErrMap = map[error]int{
	manager.ErrAccountDisabled:      CodeAccountDisabled,
	manager.ErrNotLogin:             CodeNotLogin,
	manager.ErrTokenNotFound:        CodeTokenInvalid,
	manager.ErrInvalidTokenData:     CodeTokenInvalid,
	manager.ErrLoginLimitExceeded:   CodeTokenReplaced,
	manager.ErrTokenKickout:         CodeKickedOut,
	manager.ErrTokenReplaced:        CodeTokenReplaced,
	security.ErrInvalidRefreshToken: CodeRefreshInvalid,
	security.ErrInvalidRefreshData:  CodeRefreshInvalid,
	security.ErrRefreshTokenExpired: CodeRefreshExpired,
}

// WrapSaError 将 Sa-Token 错误转换为带错误码的 gerror
// 返回的 gerror 的 Code.Message() 为 i18n key，可用于国际化翻译
func WrapSaError(err error) error {
	if err == nil {
		return nil
	}

	var code int

	var saErr *core.SaTokenError
	if errors.As(err, &saErr) {
		if c, ok := saTokenCodeMap[saErr.Code]; ok {
			code = c
		} else {
			code = CodeStorageError
		}
		return newCodeError(code, err.Error())
	}

	for e, c := range saManagerErrMap {
		if errors.Is(err, e) {
			code = c
			return newCodeError(code, err.Error())
		}
	}

	return newCodeError(CodeStorageError, err.Error())
}

// newCodeError 创建带 i18n key 的错误
func newCodeError(code int, message string) error {
	i18nKey := codeToI18nKey[code]
	if i18nKey == "" {
		i18nKey = I18nStorageError
	}
	return gerror.NewCode(errs.Code(code, i18nKey), message)
}

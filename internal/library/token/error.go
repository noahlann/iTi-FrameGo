package token

import (
	"errors"

	"github.com/click33/sa-token-go/core"
	"github.com/click33/sa-token-go/core/manager"
	"github.com/gogf/gf/v2/errors/gcode"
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
)

// 错误定义
var (
	ErrPluginNotFound = gerror.NewCode(gcode.New(CodePluginNotFound, I18nPluginNotFound, nil))
	ErrContextNotInit = gerror.NewCode(gcode.New(CodeContextNotInit, I18nContextNotInit, nil))
	ErrNotLogin       = gerror.NewCode(gcode.New(CodeNotLogin, I18nNotLogin, nil))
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
	manager.ErrAccountDisabled:    CodeAccountDisabled,
	manager.ErrNotLogin:           CodeNotLogin,
	manager.ErrTokenNotFound:      CodeTokenInvalid,
	manager.ErrInvalidTokenData:   CodeTokenInvalid,
	manager.ErrLoginLimitExceeded: CodeTokenReplaced,
	manager.ErrTokenKickout:       CodeKickedOut,
	manager.ErrTokenReplaced:      CodeTokenReplaced,
}

// WrapSaError 将 Sa-Token 错误转换为带错误码的 gerror
// 返回的 gerror 的 Code.Message() 为 i18n key，可用于国际化翻译
func WrapSaError(err error) error {
	if err == nil {
		return nil
	}

	var code int

	// 1. 尝试解析 SaTokenError
	var saErr *core.SaTokenError
	if errors.As(err, &saErr) {
		if c, ok := saTokenCodeMap[saErr.Code]; ok {
			code = c
		} else {
			code = CodeStorageError
		}
		return newCodeError(code, err.Error())
	}

	// 2. 尝试匹配 Manager 错误
	for e, c := range saManagerErrMap {
		if errors.Is(err, e) {
			code = c
			return newCodeError(code, err.Error())
		}
	}

	// 3. 默认错误
	return newCodeError(CodeStorageError, err.Error())
}

// newCodeError 创建带 i18n key 的错误
func newCodeError(code int, message string) error {
	i18nKey := codeToI18nKey[code]
	if i18nKey == "" {
		i18nKey = I18nStorageError
	}
	return gerror.NewCode(gcode.New(code, i18nKey, nil), message)
}

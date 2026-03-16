package token

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/utility/errs"

	"github.com/click33/sa-token-go/core"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"
)

// 默认用户类型
const defaultUserType = consts.DefaultUserType

// FullUserLoader 用户信息加载器函数类型
// 用于从数据库加载完整用户信息（懒加载机制）
type FullUserLoader func(ctx context.Context, userId string) (*model.FullUserModel, error)

// fullUserLoader 用户加载器（由 service 层注册）
var fullUserLoader FullUserLoader

// SetFullUserLoader 设置用户加载器
// 在 service 层 init 时调用，用于解耦 token 包和 service 包
func SetFullUserLoader(loader FullUserLoader) {
	fullUserLoader = loader
}

// ============ SaContext API ============

// GetSaContext 获取 SaTokenContext
func GetSaContext(ctx context.Context, userType ...string) *core.SaTokenContext {
	ut := resolveUserType(ctx, userType...)
	if p := GetPlugin(ut); p != nil {
		return p.GetSaContext(ctx)
	}
	return nil
}

// ============ 用户信息 API ============

// FullUser 获取完整用户信息
// 支持懒加载：当 Session 中没有用户数据时，自动从数据库加载
func FullUser(ctx context.Context, userType ...string) (*model.FullUserModel, error) {
	ut := resolveUserType(ctx, userType...)
	p := GetPlugin(ut)
	if p == nil {
		return nil, ErrPluginNotFound
	}

	saCtx := p.GetSaContext(ctx)
	if saCtx == nil {
		return nil, ErrContextNotInit
	}

	// 检查登录状态
	if err := saCtx.CheckLogin(); err != nil {
		return nil, WrapSaError(err)
	}

	// 获取 Token
	tk := saCtx.GetTokenValue()
	if tk == "" {
		return nil, ErrNotLogin
	}

	// 获取 Session
	mgr := saCtx.GetManager()
	sess, err := mgr.GetSessionByToken(tk)
	if err != nil {
		return nil, WrapSaError(err)
	}

	// 尝试从 Session 获取缓存的用户信息
	if v, _ := sess.Get(consts.TokenCacheUserKey); v != nil {
		var fu *model.FullUserModel
		if err := gconv.Struct(v, &fu); err != nil {
			return nil, errs.Wrap(errs.Code(CodeStorageError, "token.user.cache.decode.failed"), err)
		}
		return fu, nil
	}

	// Session 中没有数据，尝试懒加载
	loginId, err := saCtx.GetLoginID()
	if err != nil {
		return nil, errs.Wrap(errs.Code(CodeInvalidParam, "token.loginid.unavailable"), err)
	}
	if loginId == "" {
		return nil, errs.New(errs.Code(CodeInvalidParam, "token.loginid.unavailable"))
	}

	// 检查是否设置了加载器
	if fullUserLoader == nil {
		return nil, errs.New(errs.Code(CodeInvalidParam, "token.user.loader.unset"))
	}

	// 从数据库加载用户信息
	fu, err := fullUserLoader(ctx, loginId)
	if err != nil {
		return nil, errs.Wrap(errs.Code(CodeStorageError, "token.user.load.failed"), err)
	}
	if fu == nil {
		return nil, errs.New(errs.Code(gcode.CodeNotFound.Code(), "token.user.notfound"))
	}

	// 缓存到 Session
	sess.Set(consts.TokenCacheUserKey, fu)

	return fu, nil
}

// GetFullUser 获取完整用户信息（忽略错误）
func GetFullUser(ctx context.Context) *model.FullUserModel {
	user, _ := FullUser(ctx)
	return user
}

// UserId 获取用户ID
func UserId(ctx context.Context, userType ...string) string {
	fu, err := FullUser(ctx, userType...)
	if err != nil {
		return ""
	}
	return fu.Id
}

// RoleCodes 获取角色编码列表
func RoleCodes(ctx context.Context, userType ...string) []string {
	fu, err := FullUser(ctx, userType...)
	if err != nil {
		return nil
	}
	return fu.RoleCodes
}

// ============ Session 管理 API ============

// ClearUserSession 清理用户的 Session 缓存（不踢出登录）
// 下次访问时会自动从数据库重新加载（懒加载机制）
func ClearUserSession(ctx context.Context, userId string) error {
	for _, plugin := range GetAllPlugins() {
		mgr := plugin.GetManager()
		sess, err := mgr.GetSession(userId)
		if err != nil {
			continue
		}
		if sess != nil {
			sess.Delete(consts.TokenCacheUserKey)
		}
	}
	return nil
}

// KickOut 踢用户下线
// device 为空时踢出所有设备
func KickOut(ctx context.Context, userId string, device ...string) error {
	for _, plugin := range GetAllPlugins() {
		mgr := plugin.GetManager()
		if len(device) > 0 && device[0] != "" {
			// 踢指定设备
			_ = mgr.Kickout(userId, device[0])
		} else {
			// 踢所有设备（不传 device 参数）
			_ = mgr.Kickout(userId)
		}
	}
	return nil
}

// ClearUserSessionByRoleCode 清理指定角色所有用户的 Session
// 用于角色权限变更时，配合懒加载机制使用
func ClearUserSessionByRoleCode(ctx context.Context, roleCode string, getUserIdsByRoleCode func(ctx context.Context, roleCode string) ([]string, error)) error {
	if getUserIdsByRoleCode == nil {
		return errs.New(errs.Code(CodeInvalidParam, "token.role.users_loader.unset"))
	}

	userIds, err := getUserIdsByRoleCode(ctx, roleCode)
	if err != nil {
		return err
	}

	for _, userId := range userIds {
		_ = ClearUserSession(ctx, userId)
	}

	return nil
}

// ============ 内部辅助函数 ============

// resolveUserType 解析 userType
// 优先使用传入的参数，否则从请求中检测
func resolveUserType(ctx context.Context, userType ...string) string {
	if len(userType) > 0 && userType[0] != "" {
		return userType[0]
	}

	// 尝试从请求中检测
	if r := ghttp.RequestFromCtx(ctx); r != nil {
		return detectUserType(r)
	}

	return defaultUserType
}

package middleware

import (
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/library/casbin"
	"iTi-FrameGo/internal/library/response"
	"iTi-FrameGo/internal/library/routemeta"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"slices"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

const (
	CodeUnauthorized     = 40101
	CodeForbidden        = 40301
	CodePermissionFailed = 50001
)

const (
	I18nUnauthorized     = "auth.unauthorized"
	I18nForbidden        = "auth.forbidden"
	I18nPermissionFailed = "auth.permission.failed"
)

// PermissionFilter 权限过滤中间件
func (s *sMiddleware) PermissionFilter(r *ghttp.Request) {
	ctx := r.GetCtx()
	route := routemeta.GetRequestRoute(r)

	permCode := ""
	if route != nil {
		permCode = route.Permission
	}

	if permCode == "" {
		r.Middleware.Next()
		return
	}

	user := token.GetFullUser(ctx)
	if user == nil {
		response.ExitUnauthorized(r, CodeUnauthorized, I18nUnauthorized)
		return
	}

	if s.isSuperAdmin(user) {
		r.Middleware.Next()
		return
	}

	allowed, err := casbin.CheckPermission(ctx, permCode)
	if err != nil {
		g.Log().Errorf(ctx, "权限检查异常: %v", err)
		response.ExitWithCode(r, CodePermissionFailed, I18nPermissionFailed)
		return
	}

	if !allowed {
		response.ExitForbidden(r, CodeForbidden, I18nForbidden)
		return
	}

	r.Middleware.Next()
}

func (s *sMiddleware) isSuperAdmin(user *model.FullUserModel) bool {
	if user == nil || len(user.RoleCodes) == 0 {
		return false
	}
	return slices.Contains(user.RoleCodes, consts.SuperAdminRoleCode)
}

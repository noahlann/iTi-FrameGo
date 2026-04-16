package middleware

import (
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/library/authorizer"
	"iTi-FrameGo/internal/library/response"
	"iTi-FrameGo/internal/library/routemeta"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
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

	subject, err := authorizer.BuildSubject(ctx)
	if err != nil {
		g.Log().Errorf(ctx, "构建权限主体失败: %v", err)
		response.ExitWithCode(r, CodePermissionFailed, I18nPermissionFailed)
		return
	}

	decision, err := authorizer.Authorize(ctx, subject, &model.AuthRequest{
		PermissionCode: permCode,
		EnvAttrs:       buildPermissionEnv(r),
	})
	if err != nil {
		g.Log().Errorf(ctx, "权限检查异常: %v", err)
		response.ExitWithCode(r, CodePermissionFailed, I18nPermissionFailed)
		return
	}

	if !decision.Allowed {
		s.recordPermissionDenied(r, subject, authorizer.NormalizePermissionCode(permCode), decision.Reason)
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

func buildPermissionEnv(r *ghttp.Request) map[string]any {
	return map[string]any{
		"ip":       r.GetClientIp(),
		"method":   r.Method,
		"path":     r.URL.Path,
		"userType": r.Header.Get(token.TokenNameHeader),
	}
}

func (s *sMiddleware) recordPermissionDenied(r *ghttp.Request, subject *model.SubjectContext, permissionCode, reason string) {
	if subject == nil {
		return
	}
	_ = service.SysAuditLog().Record(r.GetCtx(), &systemdto.AuditLogCreateInp{
		Module:        consts.AuditModulePermission,
		Action:        consts.AuditActionView,
		Level:         consts.AuditLevelSecurity,
		OperatorId:    subject.UserID,
		OperatorIp:    r.GetClientIp(),
		TargetType:    "permission",
		TargetId:      permissionCode,
		TargetName:    permissionCode,
		OperationDesc: "permission denied",
		Reason:        reason,
		ExtraData: map[string]any{
			"method":    r.Method,
			"path":      r.URL.Path,
			"roleCodes": subject.RoleCodes,
		},
		Status:   consts.AuditStatusFail,
		ErrorMsg: I18nForbidden,
	})
}

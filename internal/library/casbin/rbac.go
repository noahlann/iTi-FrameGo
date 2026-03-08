package casbin

import (
	"context"
	"encoding/json"
	"iTi-FrameGo/internal/global"
	"iTi-FrameGo/internal/library/token"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// CheckPermission 检查权限（基于权限码，支持条件）
// 直接从 Casbin 查询，业务表不参与权限检查
// permissionCode: 权限码（从路由的 g.Meta 中提取）
// conditions: 可选的条件参数（用于条件权限判断）
func CheckPermission(ctx context.Context, permissionCode string, conditions ...map[string]any) (bool, error) {
	if Enforcer == nil {
		return false, gerror.New("Casbin Enforcer未初始化")
	}

	if permissionCode == "" {
		// 如果没有权限码，默认允许（向后兼容）
		return true, nil
	}

	// 获取当前用户信息
	user := token.GetFullUser(ctx)
	if user == nil {
		return false, gerror.New("用户未登录")
	}

	// 操作默认为 "*"（匹配所有操作）
	act := "*"

	// 构建条件JSON字符串
	var condStr string
	if len(conditions) > 0 && conditions[0] != nil {
		condBytes, err := json.Marshal(conditions[0])
		if err != nil {
			return false, gerror.Wrap(err, "条件序列化失败")
		}
		condStr = string(condBytes)
	} else {
		condStr = "{}"
	}

	// 遍历用户的所有角色进行检查
	for _, roleCode := range user.RoleCodes {
		allowed, err := Enforcer.Enforce(roleCode, permissionCode, act, condStr)
		if err != nil {
			continue
		}
		if allowed {
			return true, nil
		}
	}

	return false, nil
}

// CheckPerm 简化的权限检查（返回 bool）
// 用于在 Controller/Logic 中手动检查权限
func CheckPerm(ctx context.Context, permCode string, conditions ...map[string]any) bool {
	allowed, _ := CheckPermission(ctx, permCode, conditions...)
	return allowed
}

// CheckPermissionWithRequest 从请求中提取权限码并检查权限（自动构建条件）
func CheckPermissionWithRequest(ctx context.Context, r *ghttp.Request) (bool, error) {
	// 从路由中提取权限码
	route := global.GetRequestRoute(r)
	if route == nil {
		// 如果没有路由信息，默认允许（向后兼容）
		return true, nil
	}

	permissionCode := route.Permission
	if permissionCode == "" {
		// 如果没有定义权限码，默认允许
		return true, nil
	}

	// 构建条件（仅从服务端获取安全数据）
	conditions := buildSecureConditions(ctx, r)

	return CheckPermission(ctx, permissionCode, conditions)
}

// buildSecureConditions 构建安全的条件参数
// 只包含服务端可信数据，不从请求参数中获取敏感字段
func buildSecureConditions(ctx context.Context, r *ghttp.Request) map[string]any {
	conditions := make(map[string]any)

	// ========== 用户相关信息（服务端获取，不可伪造）==========
	user := token.GetFullUser(ctx)
	if user != nil {
		conditions["userId"] = user.Id
		conditions["userType"] = user.Type
		conditions["deptIds"] = user.DeptIds
		conditions["postIds"] = user.PostIds
		conditions["roleCodes"] = user.RoleCodes
	}

	// ========== 请求相关信息（服务端获取）==========
	conditions["ip"] = r.GetClientIp()
	conditions["path"] = r.URL.Path
	conditions["method"] = r.Method

	// ========== 安全的业务参数（白名单控制）==========
	// 只允许特定的、非敏感的参数
	safeParams := []string{"status", "type", "category"}
	for _, param := range safeParams {
		if val := r.Get(param); !val.IsEmpty() {
			conditions[param] = val.String()
		}
	}

	// 注意：不再从请求中获取 deptId、ownerId、resourceId 等敏感参数
	// 这些应该在具体业务逻辑中根据实际数据判断

	return conditions
}

// CheckDataPermission 检查对特定数据的操作权限
// 用于：只能编辑自己的数据、只能删除草稿状态等场景
// data: 数据属性（如 ownerId, status 等）
func CheckDataPermission(ctx context.Context, permCode string, data map[string]any) (bool, error) {
	user := token.GetFullUser(ctx)
	if user == nil {
		return false, gerror.New("用户未登录")
	}

	// 构建条件：合并用户信息和数据信息
	conditions := map[string]any{
		"userId":    user.Id,
		"userType":  user.Type,
		"deptIds":   user.DeptIds,
		"roleCodes": user.RoleCodes,
	}

	// 合并数据属性
	for k, v := range data {
		conditions[k] = v
	}

	return CheckPermission(ctx, permCode, conditions)
}

// CheckOwnerOrPerm 检查是否为所有者或有权限
// 常用场景：用户可以编辑自己的数据，管理员可以编辑所有数据
func CheckOwnerOrPerm(ctx context.Context, permCode string, ownerId string) bool {
	user := token.GetFullUser(ctx)
	if user == nil {
		return false
	}

	// 是所有者
	if user.Id == ownerId {
		return true
	}

	// 有权限
	return CheckPerm(ctx, permCode)
}

// CheckPermissionWithAction 检查权限（带操作）
func CheckPermissionWithAction(ctx context.Context, permissionCode, action string, conditions ...map[string]any) (bool, error) {
	if Enforcer == nil {
		return false, gerror.New("Casbin Enforcer未初始化")
	}

	if permissionCode == "" {
		return true, nil
	}

	user := token.GetFullUser(ctx)
	if user == nil {
		return false, gerror.New("用户未登录")
	}

	// 构建条件JSON字符串
	var condStr string
	if len(conditions) > 0 && conditions[0] != nil {
		condBytes, err := json.Marshal(conditions[0])
		if err != nil {
			return false, gerror.Wrap(err, "条件序列化失败")
		}
		condStr = string(condBytes)
	} else {
		condStr = "{}"
	}

	// 遍历用户的所有角色进行检查
	for _, roleCode := range user.RoleCodes {
		allowed, err := Enforcer.Enforce(roleCode, permissionCode, action, condStr)
		if err != nil {
			continue
		}
		if allowed {
			return true, nil
		}
	}

	return false, nil
}


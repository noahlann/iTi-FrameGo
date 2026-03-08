package handler

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"slices"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DataScopeHandler 数据权限过滤 Handler（自动检测 created_by 字段）
// 注意：此 Handler 无法获取表名，建议使用 DataScopeHandlerFor 指定表名
// 使用方式：
//   - dao.SysXxx.Ctx(ctx).Handler(handler.DataScopeHandler).Scan(&result)
func DataScopeHandler(m *gdb.Model) *gdb.Model {
	ctx := m.GetCtx()
	user := token.GetFullUser(ctx)

	// 未登录不过滤
	if user == nil {
		return m
	}

	// 超级管理员不过滤
	if slices.Contains(user.RoleCodes, consts.SuperAdminRoleCode) {
		return m
	}

	// 获取用户最高数据权限
	dataScope := getHighestDataScope(ctx, user.RoleCodes)

	// 根据数据权限添加过滤条件（使用 created_by 字段，不带表名前缀）
	return applyDataScopeFilterWithField(m, user, dataScope, "", "created_by")
}

// DataScopeHandlerFor 为指定表创建数据权限过滤 Handler
// 使用方式：
//   - dao.SysXxx.Ctx(ctx).Handler(handler.DataScopeHandlerFor("sys_xxx")).Scan(&result)
func DataScopeHandlerFor(tableName string) gdb.ModelHandler {
	return func(m *gdb.Model) *gdb.Model {
		ctx := m.GetCtx()
		user := token.GetFullUser(ctx)

		if user == nil {
			return m
		}

		if slices.Contains(user.RoleCodes, consts.SuperAdminRoleCode) {
			return m
		}

		dataScope := getHighestDataScope(ctx, user.RoleCodes)
		return applyDataScopeFilterWithField(m, user, dataScope, tableName, "created_by")
	}
}

// DataScopeHandlerWithField 指定字段的数据权限过滤 Handler
// 用于表中使用其他字段名（如 user_id）作为所有者标识
func DataScopeHandlerWithField(tableName, fieldName string) gdb.ModelHandler {
	return func(m *gdb.Model) *gdb.Model {
		ctx := m.GetCtx()
		user := token.GetFullUser(ctx)

		if user == nil {
			return m
		}

		if slices.Contains(user.RoleCodes, consts.SuperAdminRoleCode) {
			return m
		}

		dataScope := getHighestDataScope(ctx, user.RoleCodes)
		return applyDataScopeFilterWithField(m, user, dataScope, tableName, fieldName)
	}
}

// applyDataScopeFilterWithField 应用数据权限过滤（指定字段）
func applyDataScopeFilterWithField(m *gdb.Model, user *model.FullUserModel, dataScope, tableName, fieldName string) *gdb.Model {
	ctx := m.GetCtx()

	// 构建完整字段名（带表名前缀，避免联表查询时字段冲突）
	fullFieldName := fieldName
	if tableName != "" {
		fullFieldName = tableName + "." + fieldName
	}

	switch dataScope {
	case consts.DataScopeAll:
		// 全部数据，不过滤
		return m

	case consts.DataScopeSelf:
		// 仅本人数据
		return m.Where(fullFieldName, user.Id)

	case consts.DataScopeDept:
		// 本部门数据
		userIds := getDeptUserIds(ctx, user.DeptIds)
		if len(userIds) == 0 {
			return m.Where(fullFieldName, user.Id)
		}
		return m.WhereIn(fullFieldName, userIds)

	case consts.DataScopeDeptAndSub:
		// 本部门及下级部门
		deptIds := getDeptAndSubIds(ctx, user.DeptIds)
		userIds := getDeptUserIds(ctx, deptIds)
		if len(userIds) == 0 {
			return m.Where(fullFieldName, user.Id)
		}
		return m.WhereIn(fullFieldName, userIds)

	case consts.DataScopeCustom:
		// 自定义部门
		customDeptIds := getCustomDeptIds(ctx, user.RoleCodes)
		if len(customDeptIds) == 0 {
			return m.Where(fullFieldName, user.Id)
		}
		userIds := getDeptUserIds(ctx, customDeptIds)
		if len(userIds) == 0 {
			return m.Where(fullFieldName, user.Id)
		}
		return m.WhereIn(fullFieldName, userIds)

	default:
		// 默认只能看自己的
		return m.Where(fullFieldName, user.Id)
	}
}

// getHighestDataScope 获取用户角色中最高的数据权限
func getHighestDataScope(ctx context.Context, roleCodes []string) string {
	if len(roleCodes) == 0 {
		return consts.DataScopeSelf
	}

	// 权限优先级: all > dept_and_sub > dept > custom > self
	priority := map[string]int{
		consts.DataScopeAll:        5,
		consts.DataScopeDeptAndSub: 4,
		consts.DataScopeDept:       3,
		consts.DataScopeCustom:     2,
		consts.DataScopeSelf:       1,
	}

	highest := consts.DataScopeSelf
	highestPriority := 0

	var roles []entity.SysRole
	err := dao.SysRole.Ctx(ctx).
		WhereIn(dao.SysRole.Columns().Code, roleCodes).
		Fields(dao.SysRole.Columns().Code, dao.SysRole.Columns().DataScope).
		Scan(&roles)

	if err != nil {
		g.Log().Warningf(ctx, "获取角色数据权限失败: %v", err)
		return consts.DataScopeSelf
	}

	for _, role := range roles {
		if p, ok := priority[role.DataScope]; ok && p > highestPriority {
			highest = role.DataScope
			highestPriority = p
		}
	}

	return highest
}

// getDeptUserIds 获取指定部门的所有用户ID
func getDeptUserIds(ctx context.Context, deptIds []string) []string {
	if len(deptIds) == 0 {
		return nil
	}

	var userDepts []entity.SysUserDept
	err := dao.SysUserDept.Ctx(ctx).
		WhereIn(dao.SysUserDept.Columns().DeptId, deptIds).
		Fields(dao.SysUserDept.Columns().UserId).
		Scan(&userDepts)

	if err != nil {
		g.Log().Warningf(ctx, "获取部门用户失败: %v", err)
		return nil
	}

	// 去重
	userIdMap := make(map[string]bool)
	for _, ud := range userDepts {
		userIdMap[ud.UserId] = true
	}

	userIds := make([]string, 0, len(userIdMap))
	for userId := range userIdMap {
		userIds = append(userIds, userId)
	}

	return userIds
}

// getDeptAndSubIds 获取部门及其所有下级部门ID
func getDeptAndSubIds(ctx context.Context, deptIds []string) []string {
	if len(deptIds) == 0 {
		return nil
	}

	result := make([]string, 0)
	result = append(result, deptIds...)

	// 递归查询下级部门
	var subDepts []entity.SysDept
	err := dao.SysDept.Ctx(ctx).
		WhereIn(dao.SysDept.Columns().Pid, deptIds).
		Fields(dao.SysDept.Columns().Id).
		Scan(&subDepts)

	if err != nil {
		g.Log().Warningf(ctx, "获取下级部门失败: %v", err)
		return result
	}

	if len(subDepts) > 0 {
		subDeptIds := make([]string, 0, len(subDepts))
		for _, dept := range subDepts {
			subDeptIds = append(subDeptIds, dept.Id)
		}
		// 递归获取更下级
		subSubIds := getDeptAndSubIds(ctx, subDeptIds)
		result = append(result, subSubIds...)
	}

	return result
}

// getCustomDeptIds 获取角色自定义的部门ID列表
// 注意：需要在 sys_role 表中添加 custom_dept_ids 字段（JSON数组）才能使用
// 当前简化实现，返回空
func getCustomDeptIds(ctx context.Context, roleCodes []string) []string {
	// TODO: 从角色配置中获取自定义部门
	// 需要在 sys_role 表中添加 custom_dept_ids 字段
	return nil
}

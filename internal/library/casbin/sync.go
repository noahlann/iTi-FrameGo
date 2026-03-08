package casbin

import (
	"context"
	"encoding/json"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// SyncRoleResourcesToCasbin 同步到Casbin策略表
func SyncRoleResourcesToCasbin(ctx context.Context) error {
	if Enforcer == nil {
		return gerror.New("Casbin Enforcer未初始化")
	}

	// 查询所有角色-权限码关系
	var roleResources []entity.SysRoleResource
	err := dao.SysRoleResource.Ctx(ctx).Scan(&roleResources)
	if err != nil {
		// 如果表不存在，记录警告但不中断
		g.Log().Warning(ctx, "查询角色权限关系失败，可能表尚未创建:", err)
		return nil
	}

	// 按角色分组
	rolePolicyMap := make(map[string][][]string) // roleCode -> policies

	for _, rr := range roleResources {
		if rr.RoleCode == "" || rr.ResourceCode == "" {
			continue
		}

		// 构建策略规则：角色编码, 权限码, 操作, 条件
		act := "*"
		cond := "{}"
		if rr.Condition != nil {
			// condition 是 JSON 类型
			if condBytes, err := json.Marshal(rr.Condition); err == nil {
				cond = string(condBytes)
			}
		}

		policy := []string{rr.RoleCode, rr.ResourceCode, act, cond}
		rolePolicyMap[rr.RoleCode] = append(rolePolicyMap[rr.RoleCode], policy)
	}

	// 清空现有策略
	Enforcer.ClearPolicy()

	// 批量添加策略
	for roleCode, policies := range rolePolicyMap {
		_, err = Enforcer.AddPolicies(policies)
		if err != nil {
			g.Log().Errorf(ctx, "同步角色 [%s] 的策略失败: %v", roleCode, err)
			continue
		}
	}

	// 保存策略到数据库
	err = Enforcer.SavePolicy()
	if err != nil {
		return gerror.Wrap(err, "保存策略到数据库失败")
	}

	g.Log().Infof(ctx, "成功同步 %d 个角色的权限策略", len(rolePolicyMap))
	return nil
}

// SyncRoleToCasbin 同步单个角色的所有权限到 Casbin
func SyncRoleToCasbin(ctx context.Context, roleCode string) error {
	if Enforcer == nil {
		return gerror.New("Casbin Enforcer未初始化")
	}

	// 查询该角色的所有权限
	// TODO: 需要先创建 sys_role_resource 表并运行 gf gen dao 生成代码
	var roleResources []entity.SysRoleResource
	err := dao.SysRoleResource.Ctx(ctx).
		Where(dao.SysRoleResource.Columns().RoleCode, roleCode).
		Scan(&roleResources)

	if err != nil {
		return gerror.Wrap(err, "查询角色权限失败")
	}

	// 先删除该角色的所有现有策略
	_, _ = Enforcer.RemoveFilteredPolicy(0, roleCode)

	// 添加新策略
	var policies [][]string
	for _, rr := range roleResources {
		act := "*"
		cond := "{}"
		if rr.Condition != nil {
			if condBytes, err := json.Marshal(rr.Condition); err == nil {
				cond = string(condBytes)
			}
		}
		policies = append(policies, []string{rr.RoleCode, rr.ResourceCode, act, cond})
	}

	if len(policies) > 0 {
		_, err = Enforcer.AddPolicies(policies)
		if err != nil {
			return gerror.Wrap(err, "添加策略失败")
		}
	}

	// 保存到数据库
	err = Enforcer.SavePolicy()
	if err != nil {
		return gerror.Wrap(err, "保存策略失败")
	}

	return nil
}

// SyncRoleResourceToCasbin 同步单个角色-权限码关系到 Casbin
func SyncRoleResourceToCasbin(ctx context.Context, roleCode, resourceCode string, condition map[string]any) error {
	if Enforcer == nil {
		return gerror.New("Casbin Enforcer未初始化")
	}

	act := "*"
	cond := "{}"
	if condition != nil {
		if condBytes, err := json.Marshal(condition); err == nil {
			cond = string(condBytes)
		}
	}

	// 先删除该策略（如果存在）
	_, _ = Enforcer.RemoveFilteredPolicy(0, roleCode, resourceCode)

	// 添加新策略
	_, err := Enforcer.AddPolicy(roleCode, resourceCode, act, cond)
	if err != nil {
		return gerror.Wrap(err, "添加策略失败")
	}

	// 保存到数据库
	err = Enforcer.SavePolicy()
	if err != nil {
		return gerror.Wrap(err, "保存策略失败")
	}

	return nil
}

// RemoveRoleResourceFromCasbin 从 Casbin 中移除角色-权限码关系
func RemoveRoleResourceFromCasbin(ctx context.Context, roleCode, resourceCode string) error {
	if Enforcer == nil {
		return gerror.New("Casbin Enforcer未初始化")
	}

	// 删除策略
	_, err := Enforcer.RemoveFilteredPolicy(0, roleCode, resourceCode)
	if err != nil {
		return gerror.Wrap(err, "删除策略失败")
	}

	// 保存到数据库
	err = Enforcer.SavePolicy()
	if err != nil {
		return gerror.Wrap(err, "保存策略失败")
	}

	return nil
}

// RemoveRoleFromCasbin 从 Casbin 中删除角色的所有策略
func RemoveRoleFromCasbin(ctx context.Context, roleCode string) error {
	if Enforcer == nil {
		return gerror.New("Casbin Enforcer未初始化")
	}

	g.Log().Infof(ctx, "从Casbin删除角色策略: roleCode=%s", roleCode)

	// 删除该角色的所有策略
	_, err := Enforcer.RemoveFilteredPolicy(0, roleCode)
	if err != nil {
		return gerror.Wrap(err, "删除角色策略失败")
	}

	// 保存到数据库
	err = Enforcer.SavePolicy()
	if err != nil {
		return gerror.Wrap(err, "保存策略失败")
	}

	g.Log().Infof(ctx, "从Casbin删除角色策略成功: roleCode=%s", roleCode)
	return nil
}
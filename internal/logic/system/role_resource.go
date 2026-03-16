package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/eventdto"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

// UpdateRoleResources 更新角色权限（业务表）
// 通过事件驱动机制同步到 Casbin 策略表
// 注意：需要先创建 sys_role_resource 表并运行 gf gen dao 生成代码
func (s *sSysUser) UpdateRoleResources(ctx context.Context, roleId string, resources []struct {
	ResourceCode string         `json:"resourceCode"`
	Condition    map[string]any `json:"condition"`
}) error {
	// 查询角色信息
	var role entity.SysRole
	err := dao.SysRole.Ctx(ctx).WherePri(roleId).Scan(&role)
	if err != nil {
		return errs.Wrap(ierrs.ErrSysRoleQueryFailed, err)
	}

	if role.Code == "" {
		return errs.New(ierrs.ErrSysRoleCodeEmpty)
	}

	// 查询旧的权限列表（用于审计）
	oldResources, err := s.GetRoleResources(ctx, roleId)
	if err != nil {
		g.Log().Warningf(ctx, "查询旧权限列表失败: %v", err)
	}

	// 转换为事件载荷格式
	var oldResourceItems []eventdto.RoleResourceItem
	for _, old := range oldResources {
		var condition map[string]any
		if old.Condition != nil {
			_ = gconv.Struct(old.Condition, &condition)
		}
		oldResourceItems = append(oldResourceItems, eventdto.RoleResourceItem{
			ResourceCode: old.ResourceCode,
			Condition:    condition,
		})
	}

	var newResourceItems []eventdto.RoleResourceItem
	for _, res := range resources {
		newResourceItems = append(newResourceItems, eventdto.RoleResourceItem{
			ResourceCode: res.ResourceCode,
			Condition:    res.Condition,
		})
	}

	// 使用事务
	err = dao.SysRoleResource.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除该角色的所有现有权限
		_, err = dao.SysRoleResource.Ctx(ctx).TX(tx).
			Where(dao.SysRoleResource.Columns().RoleId, roleId).
			Delete()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysRolePermissionCurrentDeleteFailed, err)
		}

		// 添加新权限
		now := gtime.Now()
		var roleResources []do.SysRoleResource
		for _, res := range resources {
			if res.ResourceCode == "" {
				continue
			}

			roleResource := do.SysRoleResource{
				Id:           guid.S(),
				RoleId:       roleId,
				RoleCode:     role.Code, // 冗余字段
				ResourceCode: res.ResourceCode,
				Condition:    gjson.New(res.Condition), // JSON 格式
				CreatedAt:    now,
				UpdatedAt:    now,
			}
			roleResources = append(roleResources, roleResource)
		}

		if len(roleResources) > 0 {
			_, err = dao.SysRoleResource.Ctx(ctx).TX(tx).Data(roleResources).Insert()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysRolePermissionAddFailed, err)
			}
		}

		return nil
	})

	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRolePermissionAddFailed, err)
	}

	// 事务提交成功后，发布事件
	// 获取操作人信息（使用 token 包）
	operatorId := ""
	operatorName := ""
	if user := token.GetFullUser(ctx); user != nil {
		operatorId = user.Id
		operatorName = user.Username
	}

	// 构建事件载荷
	payload := &eventdto.RolePermissionPayload{
		RoleId:       roleId,
		RoleCode:     role.Code,
		RoleName:     role.Name,
		Resources:    newResourceItems,
		OldResources: oldResourceItems,
		OperatorId:   operatorId,
		OperatorName: operatorName,
		Extra:        make(map[string]interface{}),
	}

	// 发布同步事件（阻塞等待处理器完成）
	result, err := event.PublishSync(consts.EventRolePermissionUpdated, payload, event.WithContext(ctx))
	if err != nil {
		g.Log().Errorf(ctx, "发布角色权限更新事件失败: %v", err)
		return errs.Wrap(ierrs.ErrSysRolePermissionUpdateEventPublishFailed, err)
	}

	// 检查事件处理结果
	if !result.Success {
		g.Log().Errorf(ctx, "角色权限更新事件处理失败: roleId=%s", roleId)
		// 记录失败的处理器
		for _, hr := range result.HandlerResults {
			if !hr.Success {
				g.Log().Errorf(ctx, "处理器 %s 执行失败: %v", hr.HandlerName, hr.Error)
			}
		}
		return errs.New(ierrs.ErrSysRolePermissionSyncFailed)
	}

	g.Log().Infof(ctx, "角色权限更新成功: roleId=%s, roleCode=%s", roleId, role.Code)
	return nil
}

// GetRoleResources 获取角色权限列表
// 注意：需要先创建 sys_role_resource 表并运行 gf gen dao 生成代码
func (s *sSysUser) GetRoleResources(ctx context.Context, roleId string) ([]entity.SysRoleResource, error) {
	var roleResources []entity.SysRoleResource
	err := dao.SysRoleResource.Ctx(ctx).
		Where(dao.SysRoleResource.Columns().RoleId, roleId).
		OrderAsc(dao.SysRoleResource.Columns().ResourceCode).
		Scan(&roleResources)

	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysRolePermissionsQueryFailed, err)
	}
	return roleResources, nil
}

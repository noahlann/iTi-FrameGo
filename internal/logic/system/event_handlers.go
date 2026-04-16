package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/authorizer"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/model/eventdto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// init 自动注册权限相关事件处理器
func init() {
	// 延迟注册，确保事件总线已初始化
	// 这里使用 Go 的 init 顺序保证
	RegisterPermissionEventHandlers()
}

// RegisterPermissionEventHandlers 注册权限相关事件处理器
func RegisterPermissionEventHandlers() {
	// 角色权限更新事件
	event.Subscribe(consts.EventRoleResourcesChanged, &event.HandlerConfig{
		Name:       "InvalidateRoleSnapshot",
		Handler:    HandleInvalidateRoleSnapshot,
		Timeout:    10 * time.Second,
		RetryTimes: 3,
		Order:      1,
	})

	event.Subscribe(consts.EventRoleResourcesChanged, &event.HandlerConfig{
		Name:       "WritePermissionAudit",
		Handler:    HandleWritePermissionAudit,
		Timeout:    10 * time.Second,
		RetryTimes: 1,
		Order:      100, // 低优先级，可异步
	})

	event.Subscribe(consts.EventRoleMenusChanged, &event.HandlerConfig{
		Name:       "InvalidateUsersOnRoleMenusChanged",
		Handler:    HandleInvalidateUsersOnRoleMenusChanged,
		Timeout:    10 * time.Second,
		RetryTimes: 2,
		Order:      1,
	})

	event.Subscribe(consts.EventRoleDataScopeChanged, &event.HandlerConfig{
		Name:       "InvalidateRoleSnapshotOnDataScopeChanged",
		Handler:    HandleInvalidateRoleSnapshotOnDataScopeChanged,
		Timeout:    10 * time.Second,
		RetryTimes: 2,
		Order:      1,
	})

	// 角色创建事件
	event.Subscribe(consts.EventRoleCreated, &event.HandlerConfig{
		Name:       "WriteRoleCreatedAudit",
		Handler:    HandleWriteRoleCreatedAudit,
		Timeout:    10 * time.Second,
		RetryTimes: 1,
		Order:      100,
	})

	// 角色删除事件
	event.Subscribe(consts.EventRoleDeleted, &event.HandlerConfig{
		Name:       "CleanupRoleData",
		Handler:    HandleCleanupRoleData,
		Timeout:    10 * time.Second,
		RetryTimes: 3,
		Order:      1, // 高优先级
	})

	event.Subscribe(consts.EventRoleDeleted, &event.HandlerConfig{
		Name:       "InvalidateUserCacheOnRoleDelete",
		Handler:    HandleInvalidateUserCacheOnRoleDelete,
		Timeout:    5 * time.Second,
		RetryTimes: 2,
		Order:      2,
	})

	event.Subscribe(consts.EventRoleDeleted, &event.HandlerConfig{
		Name:       "WriteRoleDeletedAudit",
		Handler:    HandleWriteRoleDeletedAudit,
		Timeout:    10 * time.Second,
		RetryTimes: 1,
		Order:      100,
	})

	// 用户角色变更事件
	event.Subscribe(consts.EventUserRolesChanged, &event.HandlerConfig{
		Name:       "InvalidateUserSession",
		Handler:    HandleInvalidateUserSession,
		Timeout:    5 * time.Second,
		RetryTimes: 2,
		Order:      1, // 高优先级
	})

	event.Subscribe(consts.EventUserRolesChanged, &event.HandlerConfig{
		Name:       "WriteUserRoleChangedAudit",
		Handler:    HandleWriteUserRoleChangedAudit,
		Timeout:    10 * time.Second,
		RetryTimes: 1,
		Order:      100,
	})

	g.Log().Info(context.Background(), "权限事件处理器注册完成")
}

// HandleInvalidateRoleSnapshot 失效角色权限快照
func HandleInvalidateRoleSnapshot(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.RolePermissionPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}

	authorizer.InvalidateRoleSnapshots(ctx, payload.RoleId)
	return nil
}

func HandleInvalidateRoleSnapshotOnDataScopeChanged(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.RoleDataScopeChangedPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}
	authorizer.InvalidateRoleSnapshots(ctx, payload.RoleId)
	return nil
}

// HandleWritePermissionAudit 写入权限审计日志
func HandleWritePermissionAudit(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.RolePermissionPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}

	g.Log().Infof(ctx, "写入权限审计日志: roleId=%s", payload.RoleId)

	// 构建审计日志输入
	auditLog := &systemdto.AuditLogCreateInp{
		Module:       consts.AuditModulePermission,
		Action:       consts.AuditActionUpdate,
		OperatorId:   payload.OperatorId,
		OperatorName: payload.OperatorName,
		TargetType:   "role",
		TargetId:     payload.RoleId,
		TargetName:   payload.RoleName,
		OldValue:     payload.OldResources,
		NewValue:     payload.Resources,
		Tags:         "permission,role",
		Level:        consts.AuditLevelSecurity, // 权限变更是安全级别
	}

	// 写入审计日志（使用 Record 方法，它会自动处理差异计算、脱敏等）
	if err := service.SysAuditLog().Record(ctx, auditLog); err != nil {
		g.Log().Errorf(ctx, "写入权限审计日志失败: %v", err)
		return errs.Wrap(ierrs.GenericWriteFailed("权限变更审计"), err)
	}

	g.Log().Infof(ctx, "写入权限审计日志成功: roleId=%s", payload.RoleId)
	return nil
}

// HandleWriteRoleCreatedAudit 写入角色创建审计日志
func HandleWriteRoleCreatedAudit(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.RoleCreatedPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}

	g.Log().Infof(ctx, "写入角色创建审计日志: roleId=%s", payload.RoleId)

	// 构建审计日志输入
	auditLog := &systemdto.AuditLogCreateInp{
		Module:       consts.AuditModulePermission,
		Action:       consts.AuditActionCreate,
		OperatorId:   payload.OperatorId,
		OperatorName: payload.OperatorName,
		TargetType:   "role",
		TargetId:     payload.RoleId,
		TargetName:   payload.RoleName,
		NewValue:     payload,
		Tags:         "permission,role,create",
		Level:        consts.AuditLevelSecurity,
	}

	// 写入审计日志
	if err := service.SysAuditLog().Record(ctx, auditLog); err != nil {
		g.Log().Errorf(ctx, "写入角色创建审计日志失败: %v", err)
		return errs.Wrap(ierrs.GenericWriteFailed("角色创建审计"), err)
	}

	g.Log().Infof(ctx, "写入角色创建审计日志成功: roleId=%s", payload.RoleId)
	return nil
}

// HandleCleanupRoleData 清理角色数据缓存
func HandleCleanupRoleData(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.RoleDeletedPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}

	authorizer.InvalidateRoleSnapshots(ctx, append([]string{payload.RoleId}, payload.AffectedRoles...)...)
	authorizer.InvalidateUserSnapshots(ctx, payload.AffectedUsers...)
	return nil
}

func HandleInvalidateUsersOnRoleMenusChanged(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.RoleMenusChangedPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}

	var userRoles []struct {
		UserId string `json:"userId"`
	}
	if err := dao.SysUserRole.Ctx(ctx).
		Fields(dao.SysUserRole.Columns().UserId).
		Where(dao.SysUserRole.Columns().RoleId, payload.RoleId).
		Scan(&userRoles); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("角色用户"), err)
	}

	userIDs := make([]string, 0, len(userRoles))
	for _, item := range userRoles {
		if item.UserId != "" {
			userIDs = append(userIDs, item.UserId)
		}
	}
	authorizer.InvalidateUserSnapshots(ctx, userIDs...)
	for _, userID := range userIDs {
		if err := token.ClearUserSession(ctx, userID); err != nil {
			g.Log().Warningf(ctx, "清除角色菜单变更用户会话失败: userId=%s, error=%v", userID, err)
		}
	}
	return nil
}

// HandleInvalidateUserCacheOnRoleDelete 清除受影响用户的缓存（角色删除）
func HandleInvalidateUserCacheOnRoleDelete(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.RoleDeletedPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}

	g.Log().Infof(ctx, "清除受影响用户缓存: roleId=%s, affectedUsers=%d", payload.RoleId, len(payload.AffectedUsers))

	// 清除受影响用户的缓存
	for _, userId := range payload.AffectedUsers {
		if err := token.ClearUserSession(ctx, userId); err != nil {
			g.Log().Warningf(ctx, "清除用户会话失败: userId=%s, error=%v", userId, err)
		}
	}

	g.Log().Infof(ctx, "清除受影响用户缓存完成: affectedUsers=%d", len(payload.AffectedUsers))
	return nil
}

// HandleWriteRoleDeletedAudit 写入角色删除审计日志
func HandleWriteRoleDeletedAudit(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.RoleDeletedPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}

	g.Log().Infof(ctx, "写入角色删除审计日志: roleId=%s", payload.RoleId)

	// 构建审计日志输入
	auditLog := &systemdto.AuditLogCreateInp{
		Module:       consts.AuditModulePermission,
		Action:       consts.AuditActionDelete,
		OperatorId:   payload.OperatorId,
		OperatorName: payload.OperatorName,
		TargetType:   "role",
		TargetId:     payload.RoleId,
		TargetName:   payload.RoleName,
		OldValue:     payload,
		Tags:         "permission,role,delete",
		Level:        consts.AuditLevelSecurity,
	}

	// 写入审计日志
	if err := service.SysAuditLog().Record(ctx, auditLog); err != nil {
		g.Log().Errorf(ctx, "写入角色删除审计日志失败: %v", err)
		return errs.Wrap(ierrs.GenericWriteFailed("角色删除审计"), err)
	}

	g.Log().Infof(ctx, "写入角色删除审计日志成功: roleId=%s", payload.RoleId)
	return nil
}

// HandleInvalidateUserSession 清除用户会话
func HandleInvalidateUserSession(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.UserRoleChangedPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}

	g.Log().Infof(ctx, "清除用户会话: userId=%s", payload.UserId)

	// 清除用户会话缓存
	if err := token.ClearUserSession(ctx, payload.UserId); err != nil {
		g.Log().Warningf(ctx, "清除用户会话失败: userId=%s, error=%v", payload.UserId, err)
		return errs.Wrap(ierrs.GenericOperationFailed("用户会话清理"), err)
	}
	authorizer.InvalidateUserSnapshots(ctx, payload.UserId)

	// 注意：这里可以扩展为强制用户重新登录（清除token等）
	// 目前只清除缓存，用户下次请求时会重新加载权限

	g.Log().Infof(ctx, "清除用户会话成功: userId=%s", payload.UserId)
	return nil
}

// HandleWriteUserRoleChangedAudit 写入用户角色变更审计日志
func HandleWriteUserRoleChangedAudit(ctx context.Context, e *event.Event) error {
	payload, ok := e.Data.(*eventdto.UserRoleChangedPayload)
	if !ok {
		return errs.New(ierrs.ErrSysEventPayloadInvalid)
	}

	g.Log().Infof(ctx, "写入用户角色变更审计日志: userId=%s", payload.UserId)

	// 构建审计日志输入
	auditLog := &systemdto.AuditLogCreateInp{
		Module:       consts.AuditModuleUser,
		Action:       consts.AuditActionUpdate,
		OperatorId:   payload.OperatorId,
		OperatorName: payload.OperatorName,
		TargetType:   "user",
		TargetId:     payload.UserId,
		TargetName:   payload.Username,
		OldValue:     map[string]interface{}{"deletedRoles": payload.DeletedRoles},
		NewValue:     map[string]interface{}{"addedRoles": payload.AddedRoles, "currentRoles": payload.CurrentRoles},
		Tags:         "user,role,change",
		Level:        consts.AuditLevelSecurity,
	}

	// 写入审计日志
	if err := service.SysAuditLog().Record(ctx, auditLog); err != nil {
		g.Log().Errorf(ctx, "写入用户角色变更审计日志失败: %v", err)
		return errs.Wrap(ierrs.GenericWriteFailed("用户角色变更审计"), err)
	}

	g.Log().Infof(ctx, "写入用户角色变更审计日志成功: userId=%s", payload.UserId)
	return nil
}

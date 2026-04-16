package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/eventdto"
	"iTi-FrameGo/utility/db"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

func (s *sSysUser) resolveUserRelationIDs(ctx context.Context, roleIds, deptIds, postIds []string) ([]string, []string, []string) {
	authCfg, err := config.GetAuth(ctx)
	if err != nil {
		return roleIds, deptIds, postIds
	}
	if roleIds == nil {
		roleIds = authCfg.DefaultUserRoleIds
	}
	if deptIds == nil {
		deptIds = authCfg.DefaultUserDepts
	}
	if postIds == nil {
		postIds = authCfg.DefaultUserPosts
	}
	return roleIds, deptIds, postIds
}

func (s *sSysUser) applyUserRelations(ctx context.Context, tx gdb.TX, userId string, roleIds, deptIds, postIds []string) error {
	if err := s.UpdateUserRoles(ctx, tx, userId, roleIds); err != nil {
		return err
	}
	if err := s.UpdateUserDepts(ctx, tx, userId, deptIds); err != nil {
		return err
	}
	if err := s.UpdateUserPosts(ctx, tx, userId, postIds); err != nil {
		return err
	}
	return nil
}

// 更新用户角色关联
func (s *sSysUser) UpdateUserRoles(ctx context.Context, tx gdb.TX, userId string, ids []string) (err error) {
	var oldArr []string
	if tmp, err := dao.SysUserRole.Ctx(ctx).TX(tx).
		Where(dao.SysUserRole.Columns().UserId, userId).
		Distinct().All(); err != nil {
		return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
	} else {
		oldArr = tmp.Array(dao.SysUserRole.Columns().RoleId).Strings()
	}
	deleted, added := db.FindDiffT(oldArr, ids)
	if len(deleted) > 0 {
		if _, err = dao.SysUserRole.Ctx(ctx).TX(tx).
			Where(dao.SysUserRole.Columns().UserId, userId).
			WhereIn(dao.SysUserRole.Columns().RoleId, deleted).
			Delete(); err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
		}
	}
	if len(added) > 0 {
		addedEntities := make([]*do.SysUserRole, 0, len(added))
		for _, id := range added {
			addedEntities = append(addedEntities, &do.SysUserRole{
				UserId: userId,
				RoleId: id,
			})
		}
		if _, err = dao.SysUserRole.Ctx(ctx).TX(tx).Data(addedEntities).Insert(); err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
		}
	}

	// 如果角色有变更，发布事件（异步）
	if len(deleted) > 0 || len(added) > 0 {
		// 查询用户信息
		var user entity.SysUser
		if err := dao.SysUser.Ctx(ctx).TX(tx).WherePri(userId).Scan(&user); err != nil {
			g.Log().Warningf(ctx, "查询用户信息失败: userId=%s, error=%v", userId, err)
		} else {
			// 获取操作人信息（使用 token 包）
			operatorId := ""
			operatorName := ""
			if ctxUser := token.GetFullUser(ctx); ctxUser != nil {
				operatorId = ctxUser.Id
				operatorName = ctxUser.Username
			}

			// 构建事件载荷
			payload := &eventdto.UserRoleChangedPayload{
				UserId:       userId,
				Username:     user.Username,
				AddedRoles:   added,
				DeletedRoles: deleted,
				CurrentRoles: ids,
				OperatorId:   operatorId,
				OperatorName: operatorName,
				Extra:        make(map[string]interface{}),
			}

			// 发布异步事件（不阻塞事务）
			// 注意：这里使用 PublishAsync，事件会在事务提交后异步处理
			go func() {
				// 使用新的上下文，避免事务上下文被取消
				bgCtx := context.Background()
				if err := event.PublishAsync(consts.EventUserRolesChanged, payload, event.WithContext(bgCtx)); err != nil {
					g.Log().Errorf(bgCtx, "发布用户角色变更事件失败: userId=%s, error=%v", userId, err)
				}
			}()
		}
	}

	return nil
}

// 更新用户部门关联
func (s *sSysUser) UpdateUserDepts(ctx context.Context, tx gdb.TX, userId string, ids []string) (err error) {
	var oldArr []string
	if tmp, err := dao.SysUserDept.Ctx(ctx).TX(tx).
		Where(dao.SysUserDept.Columns().UserId, userId).
		Distinct().All(); err != nil {
		return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
	} else {
		oldArr = tmp.Array(dao.SysUserDept.Columns().DeptId).Strings()
	}
	deleted, added := db.FindDiffT(oldArr, ids)
	if len(deleted) > 0 {
		if _, err = dao.SysUserDept.Ctx(ctx).TX(tx).
			Where(dao.SysUserDept.Columns().UserId, userId).
			WhereIn(dao.SysUserDept.Columns().DeptId, deleted).
			Delete(); err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
		}
	}
	if len(added) > 0 {
		addedEntities := make([]*do.SysUserDept, 0, len(added))
		for _, id := range added {
			addedEntities = append(addedEntities, &do.SysUserDept{
				UserId: userId,
				DeptId: id,
			})
		}
		if _, err = dao.SysUserDept.Ctx(ctx).TX(tx).Data(addedEntities).Insert(); err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
		}
	}
	return nil
}

// 更新用户岗位关联
func (s *sSysUser) UpdateUserPosts(ctx context.Context, tx gdb.TX, userId string, ids []string) (err error) {
	var oldArr []string
	if tmp, err := dao.SysUserPost.Ctx(ctx).TX(tx).
		Where(dao.SysUserPost.Columns().UserId, userId).
		Distinct().All(); err != nil {
		return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
	} else {
		oldArr = tmp.Array(dao.SysUserPost.Columns().PostId).Strings()
	}
	deleted, added := db.FindDiffT(oldArr, ids)
	if len(deleted) > 0 {
		if _, err = dao.SysUserPost.Ctx(ctx).TX(tx).
			Where(dao.SysUserPost.Columns().UserId, userId).
			WhereIn(dao.SysUserPost.Columns().PostId, deleted).
			Delete(); err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
		}
	}
	if len(added) > 0 {
		addedEntities := make([]*do.SysUserPost, 0, len(added))
		for _, id := range added {
			addedEntities = append(addedEntities, &do.SysUserPost{
				UserId: userId,
				PostId: id,
			})
		}
		if _, err = dao.SysUserPost.Ctx(ctx).TX(tx).Data(addedEntities).Insert(); err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
		}
	}
	return nil
}

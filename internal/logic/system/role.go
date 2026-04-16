package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/authorizer"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/eventdto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	"strings"

	"github.com/gogf/gf/v2/container/gset"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysRole struct{}

type roleOperator struct {
	ID       string
	Username string
}

func NewSysRole() *sSysRole {
	return &sSysRole{}
}

func init() {
	service.RegisterSysRole(NewSysRole())
}

func currentRoleOperator(ctx context.Context) roleOperator {
	if user := token.GetFullUser(ctx); user != nil {
		return roleOperator{
			ID:       user.Id,
			Username: user.Username,
		}
	}
	return roleOperator{}
}

// ListOrPage 获取角色列表或分页
func (s *sSysRole) ListOrPage(ctx context.Context, in *systemdto.RoleQueryInp) (list []*entity.SysRole, totalCount int, err error) {
	mod := dao.SysRole.Ctx(ctx)
	cols := dao.SysRole.Columns()

	// 关键字搜索
	if in.Keyword != "" {
		mod = mod.WhereOrLike(cols.Name, "%"+in.Keyword+"%").
			WhereOrLike(cols.Code, "%"+in.Keyword+"%")
	}

	// 角色名称
	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, "%"+in.Name+"%")
	}

	// 角色编码
	if in.Code != "" {
		mod = mod.WhereLike(cols.Code, "%"+in.Code+"%")
	}

	// 父角色ID
	if in.ParentId != "" {
		mod = mod.Where(cols.ParentId, in.ParentId)
	}

	// 状态
	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	// 创建时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 排序
	mod = mod.Order(cols.Sort + " ASC," + cols.CreatedAt + " DESC")

	// 分页或列表
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		return nil, 0, errs.Wrap(ierrs.ErrSysRoleListQueryFailed, err)
	}

	return
}

// Detail 获取角色详情
func (s *sSysRole) Detail(ctx context.Context, id string) (res *systemdto.RoleDetailModel, err error) {
	role, err := s.GetRoleById(ctx, id)
	if err != nil {
		return nil, errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	res = &systemdto.RoleDetailModel{
		SysRole: role,
	}

	res.ParentName, _ = s.getRoleParentName(ctx, role.ParentId)

	return
}

// AuthorizationDetail 获取角色授权详情
func (s *sSysRole) AuthorizationDetail(ctx context.Context, id string) (res *systemdto.RoleAuthorizationDetailModel, err error) {
	role, err := s.GetRoleById(ctx, id)
	if err != nil {
		return nil, errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	parentName, _ := s.getRoleParentName(ctx, role.ParentId)
	menuIds, err := s.getRoleMenuIds(ctx, id)
	if err != nil {
		return nil, err
	}
	resourceGrants, err := s.getRoleResourceGrants(ctx, id)
	if err != nil {
		return nil, err
	}

	res = &systemdto.RoleAuthorizationDetailModel{
		RoleId:         role.Id,
		RoleName:       role.Name,
		RoleCode:       role.Code,
		ParentId:       role.ParentId,
		ParentName:     parentName,
		Status:         role.Status,
		UpdatedAt:      "",
		MenuIds:        menuIds,
		DataScope:      role.DataScope,
		DataScopeValue: roleJSONToMap(role.DataScopeValue),
		ResourceGrants: resourceGrants,
	}
	if role.UpdatedAt != nil {
		res.UpdatedAt = role.UpdatedAt.String()
	}
	return res, nil
}

// Create 创建角色
func (s *sSysRole) Create(ctx context.Context, in *systemdto.RoleCreateInp) error {
	// 检查角色编码是否重复
	exists, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().Code, in.Code).
		Exist()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysRoleCodeCheckFailed, err)
	}
	if exists {
		return errs.New(ierrs.ErrSysRoleCodeExists)
	}

	// 构建角色数据
	role := &do.SysRole{
		Id:             guid.S(),
		ParentId:       in.ParentId,
		Name:           in.Name,
		Code:           in.Code,
		DataScope:      consts.DataScopeAll,
		DataScopeValue: nil,
		Sort:           in.Sort,
		Status:         consts.StatusEnabled,
		Desc:           in.Desc,
		Remark:         in.Remark,
	}

	if in.Status != nil {
		role.Status = in.Status
	}

	// 创建角色
	err = s.CreateRole(ctx, role)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleCreateFailed, err)
	}

	return nil
}

// Update 更新角色
func (s *sSysRole) Update(ctx context.Context, in *systemdto.RoleUpdateInp) error {
	// 检查角色编码是否重复
	if in.Code != nil {
		exists, err := dao.SysRole.Ctx(ctx).
			Where(dao.SysRole.Columns().Code, *in.Code).
			WhereNot(dao.SysRole.Columns().Id, in.Id).
			Exist()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysRoleCodeCheckFailed, err)
		}
		if exists {
			return errs.New(ierrs.ErrSysRoleCodeExists)
		}
	}

	// 构建更新数据
	role := &do.SysRole{
		ParentId:       in.ParentId,
		Name:           in.Name,
		Code:           in.Code,
		DataScope:      in.DataScope,
		DataScopeValue: in.DataScopeValue,
		Sort:           in.Sort,
		Status:         in.Status,
		Desc:           in.Desc,
		Remark:         in.Remark,
	}

	// 更新角色
	if err := s.UpdateRole(ctx, in.Id, role); err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleUpdateFailed, err)
	}

	return nil
}

func (s *sSysRole) UpdateMenus(ctx context.Context, in *systemdto.RoleMenusUpdateInp) error {
	if err := s.updateRoleMenus(ctx, in.Id, in.MenuIds); err != nil {
		return errs.Wrap(ierrs.ErrSysRoleMenuRelationUpdateFailed, err)
	}
	return nil
}

func (s *sSysRole) UpdateDataScope(ctx context.Context, in *systemdto.RoleDataScopeUpdateInp) error {
	oldRole, err := s.GetRoleById(ctx, in.Id)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	role := &do.SysRole{
		DataScope:      &in.DataScope,
		DataScopeValue: in.DataScopeValue,
	}
	if err = s.UpdateRole(ctx, in.Id, role); err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleUpdateFailed, err)
	}

	operator := currentRoleOperator(ctx)
	payload := &eventdto.RoleDataScopeChangedPayload{
		RoleId:         in.Id,
		RoleCode:       oldRole.Code,
		RoleName:       oldRole.Name,
		DataScope:      in.DataScope,
		DataScopeValue: roleJSONToMap(in.DataScopeValue),
		OperatorId:     operator.ID,
		OperatorName:   operator.Username,
		Extra:          map[string]interface{}{},
	}
	if _, publishErr := event.PublishSync(consts.EventRoleDataScopeChanged, payload, event.WithContext(ctx)); publishErr != nil {
		return errs.Wrap(ierrs.GenericOperationFailed("角色数据权限变更事件"), publishErr)
	}
	return nil
}

func (s *sSysRole) UpdateResourceGrants(ctx context.Context, in *systemdto.RoleResourceGrantsUpdateInp) error {
	if err := s.updateRoleResources(ctx, in.Id, buildRoleResourceGrants(in.ResourceGrants)); err != nil {
		return errs.Wrap(ierrs.ErrSysRoleResourceRelationUpdateFailed, err)
	}
	return nil
}

// Delete 删除角色
func (s *sSysRole) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return errs.New(ierrs.ErrSysRoleDeleteSelectionRequired)
	}

	for _, id := range ids {
		err := s.DeleteRole(ctx, id)
		if err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
		}
	}

	return nil
}

// Status 更新角色状态
func (s *sSysRole) Status(ctx context.Context, in *systemdto.RoleStatusInp) error {
	_, err := dao.SysRole.Ctx(ctx).
		Data(dao.SysRole.Columns().Status, in.Status).
		WherePri(in.Id).
		Update()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysRoleStatusUpdateFailed, err)
	}
	return nil
}

// CheckCode 检查角色编码是否重复
func (s *sSysRole) CheckCode(ctx context.Context, in *systemdto.RoleCheckCodeInp) error {
	mod := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Code, in.Code)

	// 如果是编辑，排除自己
	if in.Id != "" {
		mod = mod.WhereNot(dao.SysRole.Columns().Id, in.Id)
	}

	exists, err := mod.Exist()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysRoleCodeCheckFailed, err)
	}
	if exists {
		return errs.New(ierrs.ErrSysRoleCodeExists)
	}

	return nil
}

// updateRoleMenus 更新角色菜单关联
func (s *sSysRole) updateRoleMenus(ctx context.Context, roleId string, menuIds []string) error {
	role, err := s.GetRoleById(ctx, roleId)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	err = dao.SysRoleMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除旧的关联
		_, err := dao.SysRoleMenu.Ctx(ctx).TX(tx).
			Where(dao.SysRoleMenu.Columns().RoleId, roleId).
			Delete()
		if err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleRebuildFailed, err)
		}

		// 添加新的关联
		if len(menuIds) > 0 {
			data := make([]map[string]interface{}, 0, len(menuIds))
			for _, menuId := range menuIds {
				data = append(data, map[string]interface{}{
					dao.SysRoleMenu.Columns().RoleId: roleId,
					dao.SysRoleMenu.Columns().MenuId: menuId,
				})
			}
			_, err = dao.SysRoleMenu.Ctx(ctx).TX(tx).Data(data).Insert()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysRoleRebuildFailed, err)
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	operator := currentRoleOperator(ctx)
	payload := &eventdto.RoleMenusChangedPayload{
		RoleId:       roleId,
		RoleCode:     role.Code,
		RoleName:     role.Name,
		MenuIds:      append([]string(nil), menuIds...),
		OperatorId:   operator.ID,
		OperatorName: operator.Username,
		Extra:        map[string]interface{}{},
	}
	if _, publishErr := event.PublishSync(consts.EventRoleMenusChanged, payload, event.WithContext(ctx)); publishErr != nil {
		return errs.Wrap(ierrs.GenericOperationFailed("角色菜单变更事件"), publishErr)
	}
	return nil
}

// updateRoleResources 更新角色资源权限关联
func (s *sSysRole) updateRoleResources(ctx context.Context, roleId string, grants []model.RoleResourceGrant) error {
	role, err := s.GetRoleById(ctx, roleId)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	err = dao.SysRoleResource.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除旧的关联
		_, err = dao.SysRoleResource.Ctx(ctx).TX(tx).
			Where(dao.SysRoleResource.Columns().RoleId, roleId).
			Delete()
		if err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleRebuildFailed, err)
		}

		// 添加新的关联
		if len(grants) > 0 {
			now := gtime.Now()
			data := make([]map[string]interface{}, 0, len(grants))
			for _, grant := range grants {
				code := authorizer.NormalizePermissionCode(grant.ResourceCode)
				if code == "" {
					continue
				}
				data = append(data, map[string]interface{}{
					dao.SysRoleResource.Columns().Id:            guid.S(),
					dao.SysRoleResource.Columns().RoleId:        roleId,
					dao.SysRoleResource.Columns().RoleCode:      role.Code,
					dao.SysRoleResource.Columns().ResourceCode:  code,
					dao.SysRoleResource.Columns().Effect:        normalizeRoleGrantEffect(grant.Effect),
					dao.SysRoleResource.Columns().ConditionExpr: strings.TrimSpace(grant.ConditionExpr),
					dao.SysRoleResource.Columns().ScopeMode:     normalizeRoleGrantScopeMode(grant.ScopeMode),
					dao.SysRoleResource.Columns().ScopeValue:    gjson.New(grant.ScopeValue),
					dao.SysRoleResource.Columns().CreatedAt:     now,
					dao.SysRoleResource.Columns().UpdatedAt:     now,
				})
			}
			if len(data) > 0 {
				_, err = dao.SysRoleResource.Ctx(ctx).TX(tx).Data(data).Insert()
				if err != nil {
					return errs.WrapIfNoCode(ierrs.ErrSysRoleRebuildFailed, err)
				}
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	authorizer.InvalidateRoleSnapshots(ctx, roleId)

	operator := currentRoleOperator(ctx)

	payload := &eventdto.RolePermissionPayload{
		RoleId:       roleId,
		RoleCode:     role.Code,
		RoleName:     role.Name,
		Resources:    toEventRoleResources(grants),
		OperatorId:   operator.ID,
		OperatorName: operator.Username,
		Extra:        map[string]interface{}{},
	}
	if _, publishErr := event.PublishSync(consts.EventRoleResourcesChanged, payload, event.WithContext(ctx)); publishErr != nil {
		return errs.Wrap(ierrs.ErrSysRolePermissionUpdateEventPublishFailed, publishErr)
	}
	return nil
}

func buildRoleResourceGrants(grants []systemdto.RoleResourceGrantDTO) []model.RoleResourceGrant {
	result := make([]model.RoleResourceGrant, 0, len(grants))
	for _, grant := range grants {
		if code := authorizer.NormalizePermissionCode(grant.ResourceCode); code != "" {
			grant.ResourceCode = code
			grant.Effect = normalizeRoleGrantEffect(grant.Effect)
			grant.ScopeMode = normalizeRoleGrantScopeMode(grant.ScopeMode)
			grant.ConditionExpr = strings.TrimSpace(grant.ConditionExpr)
			result = append(result, grant)
		}
	}
	return result
}

func normalizeRoleGrantEffect(effect string) string {
	if strings.TrimSpace(effect) == consts.PermissionEffectDeny {
		return consts.PermissionEffectDeny
	}
	return consts.PermissionEffectAllow
}

func normalizeRoleGrantScopeMode(scopeMode string) string {
	switch strings.TrimSpace(scopeMode) {
	case "", consts.ScopeModeInherit:
		return consts.ScopeModeInherit
	case consts.ScopeModeAll:
		return consts.ScopeModeAll
	case consts.ScopeModeDept:
		return consts.ScopeModeDept
	case consts.ScopeModeDeptAndSub:
		return consts.ScopeModeDeptAndSub
	case consts.ScopeModeSelf:
		return consts.ScopeModeSelf
	case consts.ScopeModeCustom:
		return consts.ScopeModeCustom
	default:
		return consts.ScopeModeInherit
	}
}

func roleJSONToMap(value *gjson.Json) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return value.MapStrAny()
}

func toEventRoleResources(grants []model.RoleResourceGrant) []eventdto.RoleResourceItem {
	result := make([]eventdto.RoleResourceItem, 0, len(grants))
	for _, grant := range grants {
		result = append(result, eventdto.RoleResourceItem{
			ResourceCode:  grant.ResourceCode,
			Effect:        grant.Effect,
			ConditionExpr: grant.ConditionExpr,
			ScopeMode:     grant.ScopeMode,
			ScopeValue:    grant.ScopeValue,
		})
	}
	return result
}

func (s *sSysRole) getRoleParentName(ctx context.Context, parentId string) (string, error) {
	if parentId == "" || parentId == "0" {
		return "", nil
	}
	var parent *entity.SysRole
	if err := dao.SysRole.Ctx(ctx).Fields(dao.SysRole.Columns().Name).WherePri(parentId).Scan(&parent); err != nil {
		return "", err
	}
	if parent == nil {
		return "", nil
	}
	return parent.Name, nil
}

func (s *sSysRole) getRoleMenuIds(ctx context.Context, roleId string) ([]string, error) {
	var roleMenus []*entity.SysRoleMenu
	if err := dao.SysRoleMenu.Ctx(ctx).
		Where(dao.SysRoleMenu.Columns().RoleId, roleId).
		Scan(&roleMenus); err != nil {
		return nil, err
	}
	menuIds := make([]string, 0, len(roleMenus))
	for _, rm := range roleMenus {
		menuIds = append(menuIds, rm.MenuId)
	}
	return menuIds, nil
}

func (s *sSysRole) getRoleResourceGrants(ctx context.Context, roleId string) ([]model.RoleResourceGrant, error) {
	var roleResources []*entity.SysRoleResource
	if err := dao.SysRoleResource.Ctx(ctx).
		Where(dao.SysRoleResource.Columns().RoleId, roleId).
		Scan(&roleResources); err != nil {
		return nil, err
	}
	resourceGrants := make([]model.RoleResourceGrant, 0, len(roleResources))
	for _, rr := range roleResources {
		resourceGrants = append(resourceGrants, model.RoleResourceGrant{
			ResourceCode:  authorizer.NormalizePermissionCode(rr.ResourceCode),
			Effect:        rr.Effect,
			ConditionExpr: strings.TrimSpace(rr.ConditionExpr),
			ScopeMode:     rr.ScopeMode,
			ScopeValue:    roleJSONToMap(rr.ScopeValue),
		})
	}
	return resourceGrants, nil
}

// GetRoleById 根据ID获取角色
func (s *sSysRole) GetRoleById(ctx context.Context, roleId string) (*entity.SysRole, error) {
	var role *entity.SysRole
	err := dao.SysRole.Ctx(ctx).WherePri(roleId).Scan(&role)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysRoleQueryFailed, err)
	}
	if role == nil {
		return nil, errs.New(ierrs.ErrSysRoleNotFound)
	}
	return role, nil
}

// CreateRole 创建角色
func (s *sSysRole) CreateRole(ctx context.Context, role *do.SysRole) error {
	err := dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 验证层级
		if err := s.validateLevel(ctx, gconv.String(role.ParentId)); err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleCreateFailed, err)
		}

		// 计算层级信息
		if err := s.calculateHierarchy(ctx, role); err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleCreateFailed, err)
		}

		// 插入角色
		_, err := dao.SysRole.Ctx(ctx).TX(tx).Data(role).Insert()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysRoleCreateFailed, err)
		}
		return nil
	})
	return errs.WrapIfNoCode(ierrs.ErrSysRoleCreateFailed, err)
}

// UpdateRole 更新角色
func (s *sSysRole) UpdateRole(ctx context.Context, roleId string, role *do.SysRole) error {
	err := dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取原角色信息
		oldRole, err := s.GetRoleById(ctx, roleId)
		if err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleUpdateFailed, err)
		}

		// 如果修改了父角色
		if role.ParentId != nil && gconv.String(role.ParentId) != oldRole.ParentId {
			newParentId := gconv.String(role.ParentId)

			// 检查循环引用
			if err := s.checkCircularReference(ctx, roleId, newParentId); err != nil {
				return errs.WrapIfNoCode(ierrs.ErrSysRoleUpdateFailed, err)
			}

			// 检查子树深度
			if err := s.checkSubtreeDepth(ctx, roleId, newParentId); err != nil {
				return errs.WrapIfNoCode(ierrs.ErrSysRoleUpdateFailed, err)
			}

			// 重新计算层级信息
			if err := s.calculateHierarchy(ctx, role); err != nil {
				return errs.WrapIfNoCode(ierrs.ErrSysRoleUpdateFailed, err)
			}

			// 更新角色
			if _, err := dao.SysRole.Ctx(ctx).TX(tx).Data(role).WherePri(roleId).OmitNil().Update(); err != nil {
				return errs.Wrap(ierrs.ErrSysRoleUpdateFailed, err)
			}

			// 重建子树
			return s.rebuildSubtree(ctx, tx, roleId)
		}

		// 未修改父角色，直接更新
		_, err = dao.SysRole.Ctx(ctx).TX(tx).Data(role).WherePri(roleId).OmitNil().Update()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysRoleUpdateFailed, err)
		}
		return nil
	})
	return errs.WrapIfNoCode(ierrs.ErrSysRoleUpdateFailed, err)
}

// DeleteRole 删除角色
func (s *sSysRole) DeleteRole(ctx context.Context, roleId string) error {
	// 获取角色信息
	role, err := s.GetRoleById(ctx, roleId)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
	}

	// 获取角色配置
	roleCfg, err := config.GetRole(ctx)
	if err != nil {
		return errs.Wrap(ierrs.ErrSysRoleConfigGetFailed, err)
	}

	// 检查是否有子角色
	hasChildren, err := s.hasChildren(ctx, roleId)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
	}

	var affectedRoles []string
	var affectedUsers []string

	// 根据策略执行删除
	if hasChildren {
		switch roleCfg.DeleteStrategy {
		case "forbid":
			return errs.New(ierrs.ErrSysRoleChildrenExists)
		case "cascade":
			// 获取所有子孙角色
			descendants, err := s.getAllDescendants(ctx, roleId)
			if err != nil {
				return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
			}
			for _, desc := range descendants {
				affectedRoles = append(affectedRoles, desc.Id)
			}
			err = s.cascadeDelete(ctx, roleId)
			if err != nil {
				return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
			}
		case "promote":
			// 获取直接子角色
			var children []*entity.SysRole
			err = dao.SysRole.Ctx(ctx).
				Where(dao.SysRole.Columns().ParentId, roleId).
				Scan(&children)
			if err != nil {
				return errs.Wrap(ierrs.ErrSysRolePromoteFailed, err)
			}
			for _, child := range children {
				affectedRoles = append(affectedRoles, child.Id)
			}
			err = s.promoteAndDelete(ctx, roleId)
			if err != nil {
				return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
			}
		default:
			return errs.New(ierrs.ErrSysRoleDeleteStrategyInvalid)
		}
	} else {
		// 没有子角色，直接删除
		err = s.directDelete(ctx, roleId)
		if err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
		}
	}

	// 查询受影响的用户
	var userRoles []struct {
		UserId string `json:"userId"`
	}
	err = dao.SysUserRole.Ctx(ctx).
		Fields(dao.SysUserRole.Columns().UserId).
		Where(dao.SysUserRole.Columns().RoleId, roleId).
		Scan(&userRoles)
	if err == nil {
		for _, ur := range userRoles {
			affectedUsers = append(affectedUsers, ur.UserId)
		}
	}

	// 获取操作人信息（使用 token 包）
	operatorId := ""
	operatorName := ""
	if user := token.GetFullUser(ctx); user != nil {
		operatorId = user.Id
		operatorName = user.Username
	}

	// 构建事件载荷
	payload := &eventdto.RoleDeletedPayload{
		RoleId:         roleId,
		RoleCode:       role.Code,
		RoleName:       role.Name,
		DeleteStrategy: roleCfg.DeleteStrategy,
		AffectedRoles:  affectedRoles,
		AffectedUsers:  affectedUsers,
		OperatorId:     operatorId,
		OperatorName:   operatorName,
		Extra:          make(map[string]interface{}),
	}

	// 发布同步事件
	result, err := event.PublishSync(consts.EventRoleDeleted, payload, event.WithContext(ctx))
	if err != nil {
		g.Log().Errorf(ctx, "发布角色删除事件失败: %v", err)
		return errs.Wrap(ierrs.ErrSysRoleDeleteEventPublishFailed, err)
	}

	// 检查事件处理结果
	if !result.Success {
		g.Log().Errorf(ctx, "角色删除事件处理失败: roleId=%s", roleId)
		for _, hr := range result.HandlerResults {
			if !hr.Success {
				g.Log().Errorf(ctx, "处理器 %s 执行失败: %v", hr.HandlerName, hr.Error)
			}
		}
		// 注意：此时角色已经从数据库删除，但事件处理失败
		// 可以考虑记录到失败队列，稍后重试
	}

	g.Log().Infof(ctx, "角色删除成功: roleId=%s, roleCode=%s", roleId, role.Code)
	return nil
}

// GetAllRolesByIds 获取角色及其所有祖先角色
func (s *sSysRole) GetAllRolesByIds(ctx context.Context, roleIds []string) ([]*entity.SysRole, error) {
	if len(roleIds) == 0 {
		return []*entity.SysRole{}, nil
	}

	// 获取角色配置
	roleCfg, err := config.GetRole(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysRoleConfigGetFailed, err)
	}

	if !roleCfg.InheritEnabled {
		// 未启用继承，只返回直接角色
		var roles []*entity.SysRole
		err = dao.SysRole.Ctx(ctx).
			WhereIn(dao.SysRole.Columns().Id, roleIds).
			Where(dao.SysRole.Columns().Status, consts.StatusEnabled).
			Scan(&roles)
		if err != nil {
			return nil, errs.Wrap(ierrs.ErrSysRoleQueryFailed, err)
		}
		return roles, nil
	}

	// 查询这些角色的信息（包含 ancestors）
	var roles []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).WhereIn(dao.SysRole.Columns().Id, roleIds).Scan(&roles)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysRoleQueryFailed, err)
	}

	// 收集所有角色ID（直接角色 + 祖先角色）
	allRoleIds := gset.NewStrSet()
	for _, role := range roles {
		allRoleIds.Add(role.Id)

		// 添加祖先角色
		if role.Ancestors != "" {
			ancestorIds := gstr.Split(role.Ancestors, ",")
			for _, ancestorId := range ancestorIds {
				if ancestorId != "" {
					allRoleIds.Add(ancestorId)
				}
			}
		}
	}

	// 查询所有角色
	var allRoles []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).
		WhereIn(dao.SysRole.Columns().Id, allRoleIds.Slice()).
		Where(dao.SysRole.Columns().Status, 1). // 只要启用的角色
		Scan(&allRoles)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysRoleQueryFailed, err)
	}

	return allRoles, nil
}

// validateLevel 验证层级是否超限
func (s *sSysRole) validateLevel(ctx context.Context, parentId string) error {
	if parentId == "" {
		return nil // 顶级角色
	}

	// 获取角色配置
	roleCfg, err := config.GetRole(ctx)
	if err != nil {
		return errs.Wrap(ierrs.ErrSysRoleConfigGetFailed, err)
	}

	// 获取父角色信息
	parent, err := s.GetRoleById(ctx, parentId)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	// 检查父角色层级
	if parent.Level >= roleCfg.MaxInheritLevel {
		return errs.New(ierrs.ErrSysRoleMaxLevelReached)
	}

	return nil
}

// checkCircularReference 检查循环引用
func (s *sSysRole) checkCircularReference(ctx context.Context, roleId, parentId string) error {
	if parentId == "" {
		return nil
	}

	if roleId == parentId {
		return errs.New(ierrs.ErrSysRoleSelfParentInvalid)
	}

	// 获取父角色的祖先列表
	parent, err := s.GetRoleById(ctx, parentId)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	// 检查 roleId 是否在父角色的祖先链中
	if parent.Ancestors != "" {
		ancestorIds := gstr.Split(parent.Ancestors, ",")
		for _, ancestorId := range ancestorIds {
			if ancestorId == roleId {
				return errs.New(ierrs.ErrSysRoleCircularInvalid)
			}
		}
	}

	// 检查父角色ID本身
	if parent.Id == roleId {
		return errs.New(ierrs.ErrSysRoleCircularInvalid)
	}

	return nil
}

// checkSubtreeDepth 检查子树深度
func (s *sSysRole) checkSubtreeDepth(ctx context.Context, roleId, newParentId string) error {
	// 获取角色配置
	roleCfg, err := config.GetRole(ctx)
	if err != nil {
		return errs.Wrap(ierrs.ErrSysRoleConfigGetFailed, err)
	}

	// 获取当前角色的子树最大深度
	maxDepth, err := s.getSubtreeMaxDepth(ctx, roleId)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	// 获取新父角色的层级
	newParentLevel := 0
	if newParentId != "" {
		parent, err := s.GetRoleById(ctx, newParentId)
		if err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
		}
		newParentLevel = parent.Level
	}

	// 新层级 = 新父层级 + 1 + 子树深度
	newLevel := newParentLevel + 1 + maxDepth
	if newLevel > roleCfg.MaxInheritLevel {
		return errs.New(ierrs.ErrSysRoleSubtreeDepthExceeded)
	}

	return nil
}

// calculateHierarchy 计算层级信息
func (s *sSysRole) calculateHierarchy(ctx context.Context, role *do.SysRole) error {
	parentId := gconv.String(role.ParentId)

	if parentId == "" {
		// 顶级角色
		role.Level = 1
		role.Path = "/" + gconv.String(role.Id) + "/"
		role.Ancestors = ""
		return nil
	}

	// 获取父角色信息
	parent, err := s.GetRoleById(ctx, parentId)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	// 计算层级
	role.Level = parent.Level + 1

	// 计算路径
	role.Path = parent.Path + gconv.String(role.Id) + "/"

	// 计算祖先列表
	if parent.Ancestors != "" {
		role.Ancestors = parent.Ancestors + "," + parent.Id
	} else {
		role.Ancestors = parent.Id
	}

	return nil
}

// rebuildSubtree 重建子树
func (s *sSysRole) rebuildSubtree(ctx context.Context, tx gdb.TX, roleId string) error {
	// 获取当前角色信息
	currentRole, err := s.GetRoleById(ctx, roleId)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysRoleRebuildFailed, err)
	}

	// 获取所有子角色
	var children []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).TX(tx).
		Where(dao.SysRole.Columns().ParentId, roleId).
		Scan(&children)
	if err != nil {
		return errs.Wrap(ierrs.ErrSysRoleRebuildFailed, err)
	}

	// 递归更新每个子角色
	for _, child := range children {
		// 计算新的层级信息
		newLevel := currentRole.Level + 1
		newPath := currentRole.Path + child.Id + "/"
		var newAncestors string
		if currentRole.Ancestors != "" {
			newAncestors = currentRole.Ancestors + "," + currentRole.Id
		} else {
			newAncestors = currentRole.Id
		}

		// 更新子角色
		_, err = dao.SysRole.Ctx(ctx).TX(tx).
			Data(g.Map{
				dao.SysRole.Columns().Level:     newLevel,
				dao.SysRole.Columns().Path:      newPath,
				dao.SysRole.Columns().Ancestors: newAncestors,
			}).
			WherePri(child.Id).
			Update()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysRoleRebuildFailed, err)
		}

		// 递归更新子角色的子树
		if err = s.rebuildSubtree(ctx, tx, child.Id); err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleRebuildFailed, err)
		}
	}

	return nil
}

// hasChildren 检查是否有子角色
func (s *sSysRole) hasChildren(ctx context.Context, roleId string) (bool, error) {
	count, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().ParentId, roleId).
		Count()
	if err != nil {
		return false, errs.Wrap(ierrs.ErrSysRoleChildrenCheckFailed, err)
	}
	return count > 0, nil
}

// getSubtreeMaxDepth 获取子树最大深度
func (s *sSysRole) getSubtreeMaxDepth(ctx context.Context, roleId string) (int, error) {
	// 获取当前角色
	currentRole, err := s.GetRoleById(ctx, roleId)
	if err != nil {
		return 0, err
	}

	// 查询所有子孙角色
	var descendants []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).
		WhereLike(dao.SysRole.Columns().Path, currentRole.Path+"%").
		WhereNot(dao.SysRole.Columns().Id, roleId).
		Scan(&descendants)
	if err != nil {
		return 0, errs.Wrap(ierrs.ErrSysRoleDescendantsQueryFailed, err)
	}

	if len(descendants) == 0 {
		return 0, nil
	}

	// 找出最大层级
	maxLevel := currentRole.Level
	for _, desc := range descendants {
		if desc.Level > maxLevel {
			maxLevel = desc.Level
		}
	}

	return maxLevel - currentRole.Level, nil
}

// getAllDescendants 获取所有子孙角色
func (s *sSysRole) getAllDescendants(ctx context.Context, roleId string) ([]*entity.SysRole, error) {
	// 获取当前角色
	currentRole, err := s.GetRoleById(ctx, roleId)
	if err != nil {
		return nil, errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	// 查询所有子孙角色
	var descendants []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).
		WhereLike(dao.SysRole.Columns().Path, currentRole.Path+"%").
		WhereNot(dao.SysRole.Columns().Id, roleId).
		Scan(&descendants)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysRoleDescendantsQueryFailed, err)
	}

	return descendants, nil
}

// directDelete 直接删除角色
func (s *sSysRole) directDelete(ctx context.Context, roleId string) error {
	err := dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除角色关联关系
		if _, err := dao.SysUserRole.Ctx(ctx).TX(tx).
			Where(dao.SysUserRole.Columns().RoleId, roleId).
			Delete(); err != nil {
			return errs.Wrap(ierrs.ErrSysRoleUserRelationDeleteFailed, err)
		}

		// 删除角色权限
		if _, err := dao.SysRoleResource.Ctx(ctx).TX(tx).
			Where(dao.SysRoleResource.Columns().RoleId, roleId).
			Delete(); err != nil {
			return errs.Wrap(ierrs.ErrSysRolePermissionDeleteFailed, err)
		}

		// 删除角色
		_, err := dao.SysRole.Ctx(ctx).TX(tx).WherePri(roleId).Delete()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysRoleDeleteFailed, err)
		}
		return nil
	})
	return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
}

// cascadeDelete 级联删除
func (s *sSysRole) cascadeDelete(ctx context.Context, roleId string) error {
	err := dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取所有子孙角色
		descendants, err := s.getAllDescendants(ctx, roleId)
		if err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
		}

		// 收集所有要删除的角色ID
		allRoleIds := []string{roleId}
		for _, desc := range descendants {
			allRoleIds = append(allRoleIds, desc.Id)
		}

		// 删除所有角色的用户关联
		if _, err := dao.SysUserRole.Ctx(ctx).TX(tx).
			WhereIn(dao.SysUserRole.Columns().RoleId, allRoleIds).
			Delete(); err != nil {
			return errs.Wrap(ierrs.ErrSysRoleUserRelationDeleteFailed, err)
		}

		// 删除所有角色的权限
		if _, err := dao.SysRoleResource.Ctx(ctx).TX(tx).
			WhereIn(dao.SysRoleResource.Columns().RoleId, allRoleIds).
			Delete(); err != nil {
			return errs.Wrap(ierrs.ErrSysRolePermissionDeleteFailed, err)
		}

		// 删除所有角色
		_, err = dao.SysRole.Ctx(ctx).TX(tx).WhereIn(dao.SysRole.Columns().Id, allRoleIds).Delete()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysRoleDeleteFailed, err)
		}
		return nil
	})
	return errs.WrapIfNoCode(ierrs.ErrSysRoleDeleteFailed, err)
}

// promoteAndDelete 提升子角色后删除
func (s *sSysRole) promoteAndDelete(ctx context.Context, roleId string) error {
	err := dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取当前角色
		currentRole, err := s.GetRoleById(ctx, roleId)
		if err != nil {
			return errs.WrapIfNoCode(ierrs.ErrSysRolePromoteFailed, err)
		}

		// 获取直接子角色
		var children []*entity.SysRole
		err = dao.SysRole.Ctx(ctx).TX(tx).
			Where(dao.SysRole.Columns().ParentId, roleId).
			Scan(&children)
		if err != nil {
			return errs.Wrap(ierrs.ErrSysRolePromoteFailed, err)
		}

		// 将子角色提升到父级
		for _, child := range children {
			_, err = dao.SysRole.Ctx(ctx).TX(tx).
				Data(dao.SysRole.Columns().ParentId, currentRole.ParentId).
				WherePri(child.Id).
				Update()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysRolePromoteFailed, err)
			}

			// 重建子角色的子树
			if err = s.rebuildSubtree(ctx, tx, child.Id); err != nil {
				return errs.WrapIfNoCode(ierrs.ErrSysRolePromoteFailed, err)
			}
		}

		// 删除当前角色
		return s.directDelete(ctx, roleId)
	})
	return errs.WrapIfNoCode(ierrs.ErrSysRolePromoteFailed, err)
}

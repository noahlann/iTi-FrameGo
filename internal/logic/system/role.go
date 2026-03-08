package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/eventdto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/container/gset"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysRole struct{}

func NewSysRole() *sSysRole {
	return &sSysRole{}
}

func init() {
	service.RegisterSysRole(NewSysRole())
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

	return
}

// Detail 获取角色详情
func (s *sSysRole) Detail(ctx context.Context, id string) (res *systemdto.RoleDetailModel, err error) {
	role, err := s.GetRoleById(ctx, id)
	if err != nil {
		return nil, err
	}

	res = &systemdto.RoleDetailModel{
		SysRole: role,
	}

	// 获取父角色名称
	if role.ParentId != "" && role.ParentId != "0" {
		var parent *entity.SysRole
		err = dao.SysRole.Ctx(ctx).Fields(dao.SysRole.Columns().Name).WherePri(role.ParentId).Scan(&parent)
		if err == nil && parent != nil {
			res.ParentName = parent.Name
		}
	}

	// 获取角色关联的菜单ID
	var roleMenus []*entity.SysRoleMenu
	err = dao.SysRoleMenu.Ctx(ctx).
		Where(dao.SysRoleMenu.Columns().RoleId, id).
		Scan(&roleMenus)
	if err == nil {
		menuIds := make([]string, 0, len(roleMenus))
		for _, rm := range roleMenus {
			menuIds = append(menuIds, rm.MenuId)
		}
		res.MenuIds = menuIds
	}

	// 获取角色关联的资源权限码
	var roleResources []*entity.SysRoleResource
	err = dao.SysRoleResource.Ctx(ctx).
		Where(dao.SysRoleResource.Columns().RoleId, id).
		Scan(&roleResources)
	if err == nil {
		resourceCodes := make([]string, 0, len(roleResources))
		for _, rr := range roleResources {
			resourceCodes = append(resourceCodes, rr.ResourceCode)
		}
		res.ResourceCodes = resourceCodes
	}

	return
}

// Create 创建角色
func (s *sSysRole) Create(ctx context.Context, in *systemdto.RoleCreateInp) error {
	// 检查角色编码是否重复
	exists, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().Code, in.Code).
		Exist()
	if err != nil {
		return gerror.Wrap(err, "检查角色编码失败")
	}
	if exists {
		return gerror.New("角色编码已存在")
	}

	// 构建角色数据
	role := &do.SysRole{
		Id:        guid.S(),
		ParentId:  in.ParentId,
		Name:      in.Name,
		Code:      in.Code,
		DataScope: in.DataScope,
		Sort:      in.Sort,
		Status:    consts.StatusEnabled,
		Desc:      in.Desc,
		Remark:    in.Remark,
	}

	if in.Status != nil {
		role.Status = in.Status
	}

	// 创建角色
	err = s.CreateRole(ctx, role)
	if err != nil {
		return err
	}

	// 关联菜单
	if len(in.MenuIds) > 0 {
		err = s.updateRoleMenus(ctx, gconv.String(role.Id), in.MenuIds)
		if err != nil {
			return gerror.Wrap(err, "关联菜单失败")
		}
	}

	// 关联资源权限
	if len(in.ResourceCodes) > 0 {
		err = s.updateRoleResources(ctx, gconv.String(role.Id), in.ResourceCodes)
		if err != nil {
			return gerror.Wrap(err, "关联资源权限失败")
		}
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
			return gerror.Wrap(err, "检查角色编码失败")
		}
		if exists {
			return gerror.New("角色编码已存在")
		}
	}

	// 构建更新数据
	role := &do.SysRole{
		ParentId:  in.ParentId,
		Name:      in.Name,
		Code:      in.Code,
		DataScope: in.DataScope,
		Sort:      in.Sort,
		Status:    in.Status,
		Desc:      in.Desc,
		Remark:    in.Remark,
	}

	// 更新角色
	err := s.UpdateRole(ctx, in.Id, role)
	if err != nil {
		return err
	}

	// 更新菜单关联
	if in.MenuIds != nil {
		err = s.updateRoleMenus(ctx, in.Id, in.MenuIds)
		if err != nil {
			return gerror.Wrap(err, "更新菜单关联失败")
		}
	}

	// 更新资源权限关联
	if in.ResourceCodes != nil {
		err = s.updateRoleResources(ctx, in.Id, in.ResourceCodes)
		if err != nil {
			return gerror.Wrap(err, "更新资源权限关联失败")
		}
	}

	return nil
}

// Delete 删除角色
func (s *sSysRole) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return gerror.New("请选择要删除的角色")
	}

	for _, id := range ids {
		err := s.DeleteRole(ctx, id)
		if err != nil {
			return err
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
	return err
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
		return gerror.Wrap(err, "检查角色编码失败")
	}
	if exists {
		return gerror.New("角色编码已存在")
	}

	return nil
}

// updateRoleMenus 更新角色菜单关联
func (s *sSysRole) updateRoleMenus(ctx context.Context, roleId string, menuIds []string) error {
	return dao.SysRoleMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除旧的关联
		_, err := dao.SysRoleMenu.Ctx(ctx).TX(tx).
			Where(dao.SysRoleMenu.Columns().RoleId, roleId).
			Delete()
		if err != nil {
			return err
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
				return err
			}
		}

		return nil
	})
}

// updateRoleResources 更新角色资源权限关联
func (s *sSysRole) updateRoleResources(ctx context.Context, roleId string, resourceCodes []string) error {
	return dao.SysRoleResource.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除旧的关联
		_, err := dao.SysRoleResource.Ctx(ctx).TX(tx).
			Where(dao.SysRoleResource.Columns().RoleId, roleId).
			Delete()
		if err != nil {
			return err
		}

		// 添加新的关联
		if len(resourceCodes) > 0 {
			data := make([]map[string]interface{}, 0, len(resourceCodes))
			for _, code := range resourceCodes {
				data = append(data, map[string]interface{}{
					dao.SysRoleResource.Columns().RoleId:       roleId,
					dao.SysRoleResource.Columns().ResourceCode: code,
				})
			}
			_, err = dao.SysRoleResource.Ctx(ctx).TX(tx).Data(data).Insert()
			if err != nil {
				return err
			}
		}

		return nil
	})
}

// GetRoleById 根据ID获取角色
func (s *sSysRole) GetRoleById(ctx context.Context, roleId string) (*entity.SysRole, error) {
	var role *entity.SysRole
	err := dao.SysRole.Ctx(ctx).WherePri(roleId).Scan(&role)
	if err != nil {
		return nil, gerror.Wrap(err, "查询角色失败")
	}
	if role == nil {
		return nil, gerror.New("角色不存在")
	}
	return role, nil
}

// CreateRole 创建角色
func (s *sSysRole) CreateRole(ctx context.Context, role *do.SysRole) error {
	return dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 验证层级
		if err := s.validateLevel(ctx, gconv.String(role.ParentId)); err != nil {
			return err
		}

		// 计算层级信息
		if err := s.calculateHierarchy(ctx, role); err != nil {
			return err
		}

		// 插入角色
		_, err := dao.SysRole.Ctx(ctx).TX(tx).Data(role).Insert()
		return err
	})
}

// UpdateRole 更新角色
func (s *sSysRole) UpdateRole(ctx context.Context, roleId string, role *do.SysRole) error {
	return dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取原角色信息
		oldRole, err := s.GetRoleById(ctx, roleId)
		if err != nil {
			return err
		}

		// 如果修改了父角色
		if role.ParentId != nil && gconv.String(role.ParentId) != oldRole.ParentId {
			newParentId := gconv.String(role.ParentId)

			// 检查循环引用
			if err := s.checkCircularReference(ctx, roleId, newParentId); err != nil {
				return err
			}

			// 检查子树深度
			if err := s.checkSubtreeDepth(ctx, roleId, newParentId); err != nil {
				return err
			}

			// 重新计算层级信息
			if err := s.calculateHierarchy(ctx, role); err != nil {
				return err
			}

			// 更新角色
			if _, err := dao.SysRole.Ctx(ctx).TX(tx).Data(role).WherePri(roleId).OmitNil().Update(); err != nil {
				return err
			}

			// 重建子树
			return s.rebuildSubtree(ctx, tx, roleId)
		}

		// 未修改父角色，直接更新
		_, err = dao.SysRole.Ctx(ctx).TX(tx).Data(role).WherePri(roleId).OmitNil().Update()
		return err
	})
}

// DeleteRole 删除角色
func (s *sSysRole) DeleteRole(ctx context.Context, roleId string) error {
	// 获取角色信息
	role, err := s.GetRoleById(ctx, roleId)
	if err != nil {
		return err
	}

	// 获取角色配置
	roleCfg, err := config.GetRole(ctx)
	if err != nil {
		return gerror.Wrap(err, "获取角色配置失败")
	}

	// 检查是否有子角色
	hasChildren, err := s.hasChildren(ctx, roleId)
	if err != nil {
		return err
	}

	var affectedRoles []string
	var affectedUsers []string

	// 根据策略执行删除
	if hasChildren {
		switch roleCfg.DeleteStrategy {
		case "forbid":
			return gerror.New("该角色存在子角色，无法删除")
		case "cascade":
			// 获取所有子孙角色
			descendants, err := s.getAllDescendants(ctx, roleId)
			if err != nil {
				return err
			}
			for _, desc := range descendants {
				affectedRoles = append(affectedRoles, desc.Id)
			}
			err = s.cascadeDelete(ctx, roleId)
			if err != nil {
				return err
			}
		case "promote":
			// 获取直接子角色
			var children []*entity.SysRole
			err = dao.SysRole.Ctx(ctx).
				Where(dao.SysRole.Columns().ParentId, roleId).
				Scan(&children)
			if err != nil {
				return err
			}
			for _, child := range children {
				affectedRoles = append(affectedRoles, child.Id)
			}
			err = s.promoteAndDelete(ctx, roleId)
			if err != nil {
				return err
			}
		default:
			return gerror.New("未知的删除策略")
		}
	} else {
		// 没有子角色，直接删除
		err = s.directDelete(ctx, roleId)
		if err != nil {
			return err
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
		return gerror.Wrap(err, "发布角色删除事件失败")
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
		return nil, gerror.Wrap(err, "获取角色配置失败")
	}

	if !roleCfg.InheritEnabled {
		// 未启用继承，只返回直接角色
		var roles []*entity.SysRole
		err = dao.SysRole.Ctx(ctx).WhereIn(dao.SysRole.Columns().Id, roleIds).Scan(&roles)
		return roles, err
	}

	// 查询这些角色的信息（包含 ancestors）
	var roles []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).WhereIn(dao.SysRole.Columns().Id, roleIds).Scan(&roles)
	if err != nil {
		return nil, err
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

	return allRoles, err
}

// validateLevel 验证层级是否超限
func (s *sSysRole) validateLevel(ctx context.Context, parentId string) error {
	if parentId == "" {
		return nil // 顶级角色
	}

	// 获取角色配置
	roleCfg, err := config.GetRole(ctx)
	if err != nil {
		return gerror.Wrap(err, "获取角色配置失败")
	}

	// 获取父角色信息
	parent, err := s.GetRoleById(ctx, parentId)
	if err != nil {
		return err
	}

	// 检查父角色层级
	if parent.Level >= roleCfg.MaxInheritLevel {
		return gerror.Newf("父角色已达最大层级 %d，无法添加子角色", roleCfg.MaxInheritLevel)
	}

	return nil
}

// checkCircularReference 检查循环引用
func (s *sSysRole) checkCircularReference(ctx context.Context, roleId, parentId string) error {
	if parentId == "" {
		return nil
	}

	if roleId == parentId {
		return gerror.New("不能将自己设为父角色")
	}

	// 获取父角色的祖先列表
	parent, err := s.GetRoleById(ctx, parentId)
	if err != nil {
		return err
	}

	// 检查 roleId 是否在父角色的祖先链中
	if parent.Ancestors != "" {
		ancestorIds := gstr.Split(parent.Ancestors, ",")
		for _, ancestorId := range ancestorIds {
			if ancestorId == roleId {
				return gerror.New("不能形成循环引用")
			}
		}
	}

	// 检查父角色ID本身
	if parent.Id == roleId {
		return gerror.New("不能形成循环引用")
	}

	return nil
}

// checkSubtreeDepth 检查子树深度
func (s *sSysRole) checkSubtreeDepth(ctx context.Context, roleId, newParentId string) error {
	// 获取角色配置
	roleCfg, err := config.GetRole(ctx)
	if err != nil {
		return gerror.Wrap(err, "获取角色配置失败")
	}

	// 获取当前角色的子树最大深度
	maxDepth, err := s.getSubtreeMaxDepth(ctx, roleId)
	if err != nil {
		return err
	}

	// 获取新父角色的层级
	newParentLevel := 0
	if newParentId != "" {
		parent, err := s.GetRoleById(ctx, newParentId)
		if err != nil {
			return err
		}
		newParentLevel = parent.Level
	}

	// 新层级 = 新父层级 + 1 + 子树深度
	newLevel := newParentLevel + 1 + maxDepth
	if newLevel > roleCfg.MaxInheritLevel {
		return gerror.Newf("修改后将超过最大层级 %d（当前子树深度：%d）", roleCfg.MaxInheritLevel, maxDepth)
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
		return err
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
		return err
	}

	// 获取所有子角色
	var children []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).TX(tx).
		Where(dao.SysRole.Columns().ParentId, roleId).
		Scan(&children)
	if err != nil {
		return err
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
			return err
		}

		// 递归更新子角色的子树
		if err = s.rebuildSubtree(ctx, tx, child.Id); err != nil {
			return err
		}
	}

	return nil
}

// hasChildren 检查是否有子角色
func (s *sSysRole) hasChildren(ctx context.Context, roleId string) (bool, error) {
	count, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().ParentId, roleId).
		Count()
	return count > 0, err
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
		return 0, err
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
		return nil, err
	}

	// 查询所有子孙角色
	var descendants []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).
		WhereLike(dao.SysRole.Columns().Path, currentRole.Path+"%").
		WhereNot(dao.SysRole.Columns().Id, roleId).
		Scan(&descendants)

	return descendants, err
}

// directDelete 直接删除角色
func (s *sSysRole) directDelete(ctx context.Context, roleId string) error {
	return dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除角色关联关系
		if _, err := dao.SysUserRole.Ctx(ctx).TX(tx).
			Where(dao.SysUserRole.Columns().RoleId, roleId).
			Delete(); err != nil {
			return err
		}

		// 删除角色权限
		if _, err := dao.SysRoleResource.Ctx(ctx).TX(tx).
			Where(dao.SysRoleResource.Columns().RoleId, roleId).
			Delete(); err != nil {
			return err
		}

		// 删除角色
		_, err := dao.SysRole.Ctx(ctx).TX(tx).WherePri(roleId).Delete()
		return err
	})
}

// cascadeDelete 级联删除
func (s *sSysRole) cascadeDelete(ctx context.Context, roleId string) error {
	return dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取所有子孙角色
		descendants, err := s.getAllDescendants(ctx, roleId)
		if err != nil {
			return err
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
			return err
		}

		// 删除所有角色的权限
		if _, err := dao.SysRoleResource.Ctx(ctx).TX(tx).
			WhereIn(dao.SysRoleResource.Columns().RoleId, allRoleIds).
			Delete(); err != nil {
			return err
		}

		// 删除所有角色
		_, err = dao.SysRole.Ctx(ctx).TX(tx).WhereIn(dao.SysRole.Columns().Id, allRoleIds).Delete()
		return err
	})
}

// promoteAndDelete 提升子角色后删除
func (s *sSysRole) promoteAndDelete(ctx context.Context, roleId string) error {
	return dao.SysRole.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取当前角色
		currentRole, err := s.GetRoleById(ctx, roleId)
		if err != nil {
			return err
		}

		// 获取直接子角色
		var children []*entity.SysRole
		err = dao.SysRole.Ctx(ctx).TX(tx).
			Where(dao.SysRole.Columns().ParentId, roleId).
			Scan(&children)
		if err != nil {
			return err
		}

		// 将子角色提升到父级
		for _, child := range children {
			_, err = dao.SysRole.Ctx(ctx).TX(tx).
				Data(dao.SysRole.Columns().ParentId, currentRole.ParentId).
				WherePri(child.Id).
				Update()
			if err != nil {
				return err
			}

			// 重建子角色的子树
			if err = s.rebuildSubtree(ctx, tx, child.Id); err != nil {
				return err
			}
		}

		// 删除当前角色
		return s.directDelete(ctx, roleId)
	})
}

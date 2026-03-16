package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/tree"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysMenu struct{}

func NewSysMenu() *sSysMenu {
	return &sSysMenu{}
}

func init() {
	service.RegisterSysMenu(NewSysMenu())
}

// ListOrPage 获取菜单列表或分页
func (s *sSysMenu) ListOrPage(ctx context.Context, in *systemdto.MenuQueryInp) (list []*entity.SysMenu, totalCount int, err error) {
	mod := dao.SysMenu.Ctx(ctx)
	cols := dao.SysMenu.Columns()

	// 关键字搜索
	if in.Keyword != "" {
		mod = mod.WhereLike(cols.Name, iorm.Like(in.Keyword))
	}

	// 菜单名称
	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, iorm.Like(in.Name))
	}

	// 菜单类型
	if in.Type != "" {
		mod = mod.Where(cols.Type, in.Type)
	}

	// 父菜单ID
	if in.Pid != "" {
		mod = mod.Where(cols.Pid, in.Pid)
	}

	// 权限编码
	if in.AuthCode != "" {
		mod = mod.WhereLike(cols.AuthCode, iorm.Like(in.AuthCode))
	}

	// 状态
	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	// 创建时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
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
		return nil, 0, errs.Wrap(ierrs.ErrSysMenuQueryFailed, err)
	}

	return
}

// Detail 获取菜单详情
func (s *sSysMenu) Detail(ctx context.Context, id string) (res *systemdto.MenuDetailModel, err error) {
	var menu *entity.SysMenu
	err = dao.SysMenu.Ctx(ctx).WherePri(id).Scan(&menu)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysMenuQueryFailed, err)
	}
	if menu == nil {
		return nil, errs.New(ierrs.ErrSysMenuNotFound)
	}

	res = &systemdto.MenuDetailModel{
		SysMenu: menu,
	}

	// 获取父菜单名称
	if menu.Pid != "" && menu.Pid != "0" {
		var parent *entity.SysMenu
		err = dao.SysMenu.Ctx(ctx).Fields(dao.SysMenu.Columns().Name).WherePri(menu.Pid).Scan(&parent)
		if err == nil && parent != nil {
			res.ParentName = parent.Name
		}
	}

	return
}

// Create 创建菜单
func (s *sSysMenu) Create(ctx context.Context, in *systemdto.MenuCreateInp) error {
	// 标准化父ID
	pid := tree.NormalizePid(in.Pid)

	// 检查父菜单是否存在
	if pid != "" {
		exists, err := dao.SysMenu.Ctx(ctx).WherePri(pid).Exist()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysMenuParentCheckFailed, err)
		}
		if !exists {
			return errs.New(ierrs.ErrSysMenuParentNotFound)
		}
	}

	// 检查权限编码是否重复
	if in.AuthCode != "" {
		exists, err := dao.SysMenu.Ctx(ctx).
			Where(dao.SysMenu.Columns().AuthCode, in.AuthCode).
			Exist()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysMenuAuthCodeCheckFailed, err)
		}
		if exists {
			return errs.New(ierrs.ErrSysMenuAuthCodeExists)
		}
	}

	// 构建菜单数据
	menu := &do.SysMenu{
		Id:        guid.S(),
		Pid:       pid,
		Name:      in.Name,
		Type:      in.Type,
		Path:      in.Path,
		Component: in.Component,
		Redirect:  in.Redirect,
		AuthCode:  in.AuthCode,
		Sort:      in.Sort,
		Metadata:  in.Metadata,
		Status:    consts.StatusEnabled,
		Remark:    in.Remark,
	}

	if in.Status != nil {
		menu.Status = in.Status
	}

	// 插入数据
	_, err := dao.SysMenu.Ctx(ctx).Data(menu).Insert()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysMenuCreateFailed, err)
	}

	return nil
}

// Update 更新菜单
func (s *sSysMenu) Update(ctx context.Context, in *systemdto.MenuUpdateInp) error {
	// 检查菜单是否存在
	exists, err := dao.SysMenu.Ctx(ctx).WherePri(in.Id).Exist()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysMenuCheckFailed, err)
	}
	if !exists {
		return errs.New(ierrs.ErrSysMenuNotFound)
	}

	err = dao.SysMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 如果修改了父菜单
		if in.Pid != nil {
			newPid := tree.NormalizePid(*in.Pid)

			// 检查是否将菜单移动到自己或子菜单下（循环引用）
			if newPid != "" {
				if newPid == in.Id {
					return errs.New(ierrs.ErrSysMenuMoveSelf)
				}

				// 检查新父菜单是否是当前菜单的子孙菜单
				isDescendant, err := s.isDescendant(ctx, in.Id, newPid)
				if err != nil {
					return errs.WrapIfNoCode(ierrs.ErrSysMenuDescendantCheckFailed, err)
				}
				if isDescendant {
					return errs.New(ierrs.ErrSysMenuMoveDescendant)
				}

				// 检查新父菜单是否存在
				exists, err := dao.SysMenu.Ctx(ctx).WherePri(newPid).Exist()
				if err != nil {
					return errs.Wrap(ierrs.ErrSysMenuParentCheckFailed, err)
				}
				if !exists {
					return errs.New(ierrs.ErrSysMenuParentNotFound)
				}
			}
		}

		// 检查权限编码是否重复
		if in.AuthCode != nil && *in.AuthCode != "" {
			exists, err := dao.SysMenu.Ctx(ctx).
				Where(dao.SysMenu.Columns().AuthCode, *in.AuthCode).
				WhereNot(dao.SysMenu.Columns().Id, in.Id).
				Exist()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysMenuAuthCodeCheckFailed, err)
			}
			if exists {
				return errs.New(ierrs.ErrSysMenuAuthCodeExists)
			}
		}

		// 更新菜单
		_, err := dao.SysMenu.Ctx(ctx).TX(tx).Data(in).WherePri(in.Id).OmitNil().Update()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysMenuUpdateFailed, err)
		}
		return nil
	})
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysMenuUpdateFailed, err)
	}
	return nil
}

// Delete 删除菜单
func (s *sSysMenu) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return errs.New(ierrs.ErrSysMenuDeleteSelectionRequired)
	}

	return dao.SysMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			// 检查是否有子菜单
			hasChildren, err := dao.SysMenu.Ctx(ctx).
				Where(dao.SysMenu.Columns().Pid, id).
				Exist()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysMenuChildrenCheckFailed, err)
			}
			if hasChildren {
				return errs.New(ierrs.ErrSysMenuChildrenExists)
			}

			// 删除角色菜单关联
			_, err = dao.SysRoleMenu.Ctx(ctx).TX(tx).
				Where(dao.SysRoleMenu.Columns().MenuId, id).
				Delete()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysMenuRoleRelationDeleteFailed, err)
			}

			// 删除菜单
			_, err = dao.SysMenu.Ctx(ctx).TX(tx).WherePri(id).Delete()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysMenuDeleteFailed, err)
			}
		}
		return nil
	})
}

// GetMenuTree 获取菜单树
func (s *sSysMenu) GetMenuTree(ctx context.Context, pid string) ([]*systemdto.MenuTreeNode, error) {
	mod := dao.SysMenu.Ctx(ctx).Where(dao.SysMenu.Columns().Status, consts.StatusEnabled)

	// 如果指定了父ID，只查询该父菜单下的子树
	if pid != "" {
		mod = mod.Where(dao.SysMenu.Columns().Pid, pid)
	}

	var menus []*entity.SysMenu
	err := mod.Order(dao.SysMenu.Columns().Sort + " ASC").Scan(&menus)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysMenuQueryFailed, err)
	}

	// 构建树节点
	nodes := make([]*tree.Node, 0, len(menus))
	for _, menu := range menus {
		node := &tree.Node{
			Id:       menu.Id,
			ParentId: tree.NormalizePid(menu.Pid),
			Name:     menu.Name,
			Data: &systemdto.MenuTreeNode{
				Node:      &tree.Node{},
				Type:      menu.Type,
				Path:      menu.Path,
				Component: menu.Component,
				AuthCode:  menu.AuthCode,
				Sort:      menu.Sort,
				Status:    menu.Status,
				Metadata:  menu.Metadata,
			},
		}
		nodes = append(nodes, node)
	}

	// 构建树形结构
	treeNodes := tree.Build(nodes)

	// 转换为菜单树节点
	result := make([]*systemdto.MenuTreeNode, 0, len(treeNodes))
	for _, node := range treeNodes {
		result = append(result, s.convertToMenuTreeNode(node))
	}

	return result, nil
}

// GetUserMenuTree 获取用户菜单树
func (s *sSysMenu) GetUserMenuTree(ctx context.Context, userId string) ([]*systemdto.MenuTreeNode, error) {
	// 如果未指定用户ID，获取当前登录用户
	if userId == "" {
		user := token.GetFullUser(ctx)
		if user == nil {
			return nil, token.ErrNotLogin
		}
		userId = user.Id
	}

	// 获取用户的所有角色
	var userRoles []*entity.SysUserRole
	err := dao.SysUserRole.Ctx(ctx).
		Where(dao.SysUserRole.Columns().UserId, userId).
		Scan(&userRoles)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysMenuUserRolesQueryFailed, err)
	}

	if len(userRoles) == 0 {
		return []*systemdto.MenuTreeNode{}, nil
	}

	// 提取角色ID列表
	roleIds := make([]string, 0, len(userRoles))
	for _, ur := range userRoles {
		roleIds = append(roleIds, ur.RoleId)
	}

	// 获取角色关联的菜单ID
	var roleMenus []*entity.SysRoleMenu
	err = dao.SysRoleMenu.Ctx(ctx).
		WhereIn(dao.SysRoleMenu.Columns().RoleId, roleIds).
		Scan(&roleMenus)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysMenuRoleMenusQueryFailed, err)
	}

	if len(roleMenus) == 0 {
		return []*systemdto.MenuTreeNode{}, nil
	}

	// 提取菜单ID列表（去重）
	menuIdMap := make(map[string]struct{})
	for _, rm := range roleMenus {
		menuIdMap[rm.MenuId] = struct{}{}
	}

	menuIds := make([]string, 0, len(menuIdMap))
	for menuId := range menuIdMap {
		menuIds = append(menuIds, menuId)
	}

	// 查询菜单信息
	var menus []*entity.SysMenu
	err = dao.SysMenu.Ctx(ctx).
		WhereIn(dao.SysMenu.Columns().Id, menuIds).
		Where(dao.SysMenu.Columns().Status, consts.StatusEnabled).
		Where(dao.SysMenu.Columns().Type, "menu"). // 只返回菜单类型，不返回按钮
		Order(dao.SysMenu.Columns().Sort + " ASC").
		Scan(&menus)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysMenuQueryFailed, err)
	}

	// 构建树节点
	nodes := make([]*tree.Node, 0, len(menus))
	for _, menu := range menus {
		node := &tree.Node{
			Id:       menu.Id,
			ParentId: tree.NormalizePid(menu.Pid),
			Name:     menu.Name,
			Data: &systemdto.MenuTreeNode{
				Node:      &tree.Node{},
				Type:      menu.Type,
				Path:      menu.Path,
				Component: menu.Component,
				AuthCode:  menu.AuthCode,
				Sort:      menu.Sort,
				Status:    menu.Status,
				Metadata:  menu.Metadata,
			},
		}
		nodes = append(nodes, node)
	}

	// 构建树形结构
	treeNodes := tree.Build(nodes)

	// 转换为菜单树节点
	result := make([]*systemdto.MenuTreeNode, 0, len(treeNodes))
	for _, node := range treeNodes {
		result = append(result, s.convertToMenuTreeNode(node))
	}

	return result, nil
}

// convertToMenuTreeNode 转换为菜单树节点
func (s *sSysMenu) convertToMenuTreeNode(node *tree.Node) *systemdto.MenuTreeNode {
	menuNode := &systemdto.MenuTreeNode{
		Node:   node,
		Type:   "menu",
		Sort:   0,
		Status: consts.StatusEnabled,
	}

	if node.Data != nil {
		if data, ok := node.Data.(*systemdto.MenuTreeNode); ok {
			menuNode.Type = data.Type
			menuNode.Path = data.Path
			menuNode.Component = data.Component
			menuNode.AuthCode = data.AuthCode
			menuNode.Sort = data.Sort
			menuNode.Status = data.Status
			menuNode.Metadata = data.Metadata
		}
	}

	// 递归转换子节点
	if len(node.Children) > 0 {
		children := make([]*tree.Node, 0, len(node.Children))
		for _, child := range node.Children {
			childNode := s.convertToMenuTreeNode(child)
			children = append(children, childNode.Node)
		}
		menuNode.Node.Children = children
	}

	return menuNode
}

// Status 更新菜单状态
func (s *sSysMenu) Status(ctx context.Context, in *systemdto.MenuStatusInp) error {
	_, err := dao.SysMenu.Ctx(ctx).
		Data(dao.SysMenu.Columns().Status, in.Status).
		WherePri(in.Id).
		Update()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysMenuStatusUpdateFailed, err)
	}
	return nil
}

// isDescendant 检查 targetId 是否是 ancestorId 的子孙菜单
func (s *sSysMenu) isDescendant(ctx context.Context, ancestorId, targetId string) (bool, error) {
	var menu *entity.SysMenu
	err := dao.SysMenu.Ctx(ctx).WherePri(targetId).Scan(&menu)
	if err != nil {
		return false, errs.Wrap(ierrs.ErrSysMenuDescendantCheckFailed, err)
	}
	if menu == nil {
		return false, nil
	}

	// 递归向上查找
	currentPid := menu.Pid
	for currentPid != "" && currentPid != "0" {
		if currentPid == ancestorId {
			return true, nil
		}

		var parent *entity.SysMenu
		err = dao.SysMenu.Ctx(ctx).Fields(dao.SysMenu.Columns().Pid).WherePri(currentPid).Scan(&parent)
		if err != nil {
			return false, errs.Wrap(ierrs.ErrSysMenuDescendantCheckFailed, err)
		}
		if parent == nil {
			break
		}
		currentPid = parent.Pid
	}

	return false, nil
}

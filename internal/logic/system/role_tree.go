package system

import (
	"context"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/tree"

	"github.com/gogf/gf/v2/text/gstr"
)

// GetRoleTree 获取角色树
func (s *sSysRole) GetRoleTree(ctx context.Context) ([]*tree.Node, error) {
	// 查询所有角色
	var roles []*entity.SysRole
	err := dao.SysRole.Ctx(ctx).
		OrderAsc(dao.SysRole.Columns().Level).
		OrderAsc(dao.SysRole.Columns().Sort).
		Scan(&roles)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysRoleListQueryFailed, err)
	}

	// 转换为树节点
	nodes := make([]*tree.Node, 0, len(roles))
	for _, role := range roles {
		nodes = append(nodes, &tree.Node{
			Id:       role.Id,
			ParentId: role.ParentId,
			Name:     role.Name,
			Data:     role,
		})
	}

	// 构建树形结构
	return tree.Build(nodes), nil
}

// GetRoleTreeByParentId 获取指定父角色下的角色树
func (s *sSysRole) GetRoleTreeByParentId(ctx context.Context, parentId string) ([]*tree.Node, error) {
	if parentId == "" {
		return s.GetRoleTree(ctx)
	}

	// 获取父角色
	parent, err := s.GetRoleById(ctx, parentId)
	if err != nil {
		return nil, errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	// 查询所有子孙角色
	var roles []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).
		WhereLike(dao.SysRole.Columns().Path, parent.Path+"%").
		OrderAsc(dao.SysRole.Columns().Level).
		OrderAsc(dao.SysRole.Columns().Sort).
		Scan(&roles)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysRoleListQueryFailed, err)
	}

	// 转换为树节点
	nodes := make([]*tree.Node, 0, len(roles))
	for _, role := range roles {
		nodes = append(nodes, &tree.Node{
			Id:       role.Id,
			ParentId: role.ParentId,
			Name:     role.Name,
			Data:     role,
		})
	}

	// 构建树形结构
	return tree.Build(nodes), nil
}

// GetRoleAncestors 获取角色的所有祖先（面包屑导航）
func (s *sSysRole) GetRoleAncestors(ctx context.Context, roleId string) ([]*entity.SysRole, error) {
	// 获取当前角色
	role, err := s.GetRoleById(ctx, roleId)
	if err != nil {
		return nil, errs.WrapIfNoCode(ierrs.ErrSysRoleQueryFailed, err)
	}

	if role.Ancestors == "" {
		return []*entity.SysRole{}, nil
	}

	// 查询所有祖先角色
	ancestorIds := gstr.Split(role.Ancestors, ",")
	var ancestors []*entity.SysRole
	err = dao.SysRole.Ctx(ctx).
		WhereIn(dao.SysRole.Columns().Id, ancestorIds).
		OrderAsc(dao.SysRole.Columns().Level).
		Scan(&ancestors)

	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysRoleListQueryFailed, err)
	}
	return ancestors, nil
}

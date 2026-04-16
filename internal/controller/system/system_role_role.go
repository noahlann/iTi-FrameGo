package system

import (
	"context"

	"iTi-FrameGo/api/system/role"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/tree"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerRole) List(ctx context.Context, req *role.ListReq) (res *role.ListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysRole().ListOrPage(ctx, &req.RoleQueryInp)
	if err != nil {
		return nil, err
	}
	res = &role.ListRes{RoleListModel: &systemdto.RoleListModel{List: list}}
	return
}

func (c *ControllerRole) Page(ctx context.Context, req *role.PageReq) (res *role.PageRes, err error) {
	list, totalCount, err := service.SysRole().ListOrPage(ctx, &req.RoleQueryInp)
	if err != nil {
		return nil, err
	}
	res = &role.PageRes{RoleListModel: &systemdto.RoleListModel{List: list}}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerRole) Detail(ctx context.Context, req *role.DetailReq) (res *role.DetailRes, err error) {
	detail, err := service.SysRole().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &role.DetailRes{RoleDetailModel: detail}
	return
}

func (c *ControllerRole) AuthorizationDetail(ctx context.Context, req *role.AuthorizationDetailReq) (res *role.AuthorizationDetailRes, err error) {
	detail, err := service.SysRole().AuthorizationDetail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &role.AuthorizationDetailRes{RoleAuthorizationDetailModel: detail}
	return
}

func (c *ControllerRole) Create(ctx context.Context, req *role.CreateReq) (res *role.CreateRes, err error) {
	err = service.SysRole().Create(ctx, &req.RoleCreateInp)
	if err != nil {
		return nil, err
	}
	res = &role.CreateRes{}
	return
}

func (c *ControllerRole) Update(ctx context.Context, req *role.UpdateReq) (res *role.UpdateRes, err error) {
	err = service.SysRole().Update(ctx, &req.RoleUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &role.UpdateRes{}
	return
}

func (c *ControllerRole) UpdateMenus(ctx context.Context, req *role.UpdateMenusReq) (res *role.UpdateMenusRes, err error) {
	err = service.SysRole().UpdateMenus(ctx, &req.RoleMenusUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &role.UpdateMenusRes{}
	return
}

func (c *ControllerRole) UpdateDataScope(ctx context.Context, req *role.UpdateDataScopeReq) (res *role.UpdateDataScopeRes, err error) {
	err = service.SysRole().UpdateDataScope(ctx, &req.RoleDataScopeUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &role.UpdateDataScopeRes{}
	return
}

func (c *ControllerRole) UpdateResourceGrants(ctx context.Context, req *role.UpdateResourceGrantsReq) (res *role.UpdateResourceGrantsRes, err error) {
	err = service.SysRole().UpdateResourceGrants(ctx, &req.RoleResourceGrantsUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &role.UpdateResourceGrantsRes{}
	return
}

func (c *ControllerRole) Delete(ctx context.Context, req *role.DeleteReq) (res *role.DeleteRes, err error) {
	var ids []string
	if err = gconv.Scan(req.Ids, &ids); err != nil {
		return nil, err
	}
	err = service.SysRole().Delete(ctx, ids)
	if err != nil {
		return nil, err
	}
	res = &role.DeleteRes{}
	return
}

func (c *ControllerRole) DeleteById(ctx context.Context, req *role.DeleteByIdReq) (res *role.DeleteByIdRes, err error) {
	err = service.SysRole().Delete(ctx, []string{req.Id})
	if err != nil {
		return nil, err
	}
	res = &role.DeleteByIdRes{}
	return
}

func (c *ControllerRole) Tree(ctx context.Context, req *role.TreeReq) (res *role.TreeRes, err error) {
	treeNodes, err := service.SysRole().GetRoleTreeByParentId(ctx, req.ParentId)
	if err != nil {
		return nil, err
	}
	res = &role.TreeRes{List: convertToRoleTreeNodes(treeNodes)}
	return
}

func (c *ControllerRole) Status(ctx context.Context, req *role.StatusReq) (res *role.StatusRes, err error) {
	err = service.SysRole().Status(ctx, &req.RoleStatusInp)
	if err != nil {
		return nil, err
	}
	res = &role.StatusRes{}
	return
}

func (c *ControllerRole) CheckCode(ctx context.Context, req *role.CheckCodeReq) (res *role.CheckCodeRes, err error) {
	err = service.SysRole().CheckCode(ctx, &req.RoleCheckCodeInp)
	if err != nil {
		return nil, err
	}
	res = &role.CheckCodeRes{}
	return
}

func convertToRoleTreeNodes(nodes []*tree.Node) []*systemdto.RoleTreeNode {
	result := make([]*systemdto.RoleTreeNode, 0, len(nodes))
	for _, node := range nodes {
		roleNode := &systemdto.RoleTreeNode{Node: node}
		if node.Data != nil {
			if roleData, ok := node.Data.(*entity.SysRole); ok {
				roleNode.Code = roleData.Code
				roleNode.Sort = roleData.Sort
				roleNode.Status = roleData.Status
				roleNode.DataScope = roleData.DataScope
			}
		}
		result = append(result, roleNode)
	}
	return result
}

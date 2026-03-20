package system

import (
	"context"

	"iTi-FrameGo/api/system/menu"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerMenu) List(ctx context.Context, req *menu.ListReq) (res *menu.ListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysMenu().ListOrPage(ctx, &req.MenuQueryInp)
	if err != nil {
		return nil, err
	}
	res = &menu.ListRes{MenuListModel: &systemdto.MenuListModel{List: list}}
	return
}

func (c *ControllerMenu) Page(ctx context.Context, req *menu.PageReq) (res *menu.PageRes, err error) {
	list, totalCount, err := service.SysMenu().ListOrPage(ctx, &req.MenuQueryInp)
	if err != nil {
		return nil, err
	}
	res = &menu.PageRes{MenuListModel: &systemdto.MenuListModel{List: list}}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerMenu) Detail(ctx context.Context, req *menu.DetailReq) (res *menu.DetailRes, err error) {
	detail, err := service.SysMenu().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &menu.DetailRes{MenuDetailModel: detail}
	return
}

func (c *ControllerMenu) Create(ctx context.Context, req *menu.CreateReq) (res *menu.CreateRes, err error) {
	err = service.SysMenu().Create(ctx, &req.MenuCreateInp)
	if err != nil {
		return nil, err
	}
	res = &menu.CreateRes{}
	return
}

func (c *ControllerMenu) Update(ctx context.Context, req *menu.UpdateReq) (res *menu.UpdateRes, err error) {
	err = service.SysMenu().Update(ctx, &req.MenuUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &menu.UpdateRes{}
	return
}

func (c *ControllerMenu) Delete(ctx context.Context, req *menu.DeleteReq) (res *menu.DeleteRes, err error) {
	var ids []string
	if err = gconv.Scan(req.Ids, &ids); err != nil {
		return nil, err
	}
	err = service.SysMenu().Delete(ctx, ids)
	if err != nil {
		return nil, err
	}
	res = &menu.DeleteRes{}
	return
}

func (c *ControllerMenu) DeleteById(ctx context.Context, req *menu.DeleteByIdReq) (res *menu.DeleteByIdRes, err error) {
	err = service.SysMenu().Delete(ctx, []string{req.Id})
	if err != nil {
		return nil, err
	}
	res = &menu.DeleteByIdRes{}
	return
}

func (c *ControllerMenu) Tree(ctx context.Context, req *menu.TreeReq) (res *menu.TreeRes, err error) {
	treeNodes, err := service.SysMenu().GetMenuTree(ctx, req.Pid)
	if err != nil {
		return nil, err
	}
	res = &menu.TreeRes{List: treeNodes}
	return
}

func (c *ControllerMenu) UserMenuTree(ctx context.Context, req *menu.UserMenuTreeReq) (res *menu.UserMenuTreeRes, err error) {
	treeNodes, err := service.SysMenu().GetUserMenuTree(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	res = &menu.UserMenuTreeRes{List: treeNodes}
	return
}

func (c *ControllerMenu) Status(ctx context.Context, req *menu.StatusReq) (res *menu.StatusRes, err error) {
	err = service.SysMenu().Status(ctx, &req.MenuStatusInp)
	if err != nil {
		return nil, err
	}
	res = &menu.StatusRes{}
	return
}

func (c *ControllerMenu) Check(ctx context.Context, req *menu.CheckReq) (res *menu.CheckRes, err error) {
	exists, err := service.SysMenu().CheckDuplicated(ctx, &req.MenuCheckDuplicatedInp)
	if err != nil {
		return nil, err
	}
	res = &menu.CheckRes{Exists: exists}
	return
}

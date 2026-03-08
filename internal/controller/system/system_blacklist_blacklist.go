package system

import (
	"context"
	"iTi-FrameGo/api/system/blacklist"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerBlacklist) List(ctx context.Context, req *blacklist.ListReq) (res *blacklist.ListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysBlackList().ListOrPage(ctx, req.BlacklistListInp)
	if err != nil {
		return nil, err
	}
	res = &blacklist.ListRes{
		List: list,
	}
	return
}

func (c *ControllerBlacklist) Page(ctx context.Context, req *blacklist.PageReq) (res *blacklist.PageRes, err error) {
	list, totalCount, err := service.SysBlackList().ListOrPage(ctx, req.BlacklistListInp)
	if err != nil {
		return nil, err
	}
	res = &blacklist.PageRes{
		List: list,
	}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerBlacklist) Detail(ctx context.Context, req *blacklist.DetailReq) (res *blacklist.DetailRes, err error) {
	detail, err := service.SysBlackList().Detail(ctx, req.IdInp)
	if err != nil {
		return nil, err
	}
	res = &blacklist.DetailRes{
		SysBlacklist: detail,
	}
	return
}

func (c *ControllerBlacklist) CreateOrEdit(ctx context.Context, req *blacklist.CreateOrEditReq) (res *blacklist.CreateOrEditRes, err error) {
	err = service.SysBlackList().CreateOrEdit(ctx, req.SysBlacklist)
	if err != nil {
		return nil, err
	}
	res = &blacklist.CreateOrEditRes{}
	return
}

func (c *ControllerBlacklist) Delete(ctx context.Context, req *blacklist.DeleteReq) (res *blacklist.DeleteRes, err error) {
	err = service.SysBlackList().Delete(ctx, req.IdsInp)
	if err != nil {
		return nil, err
	}
	res = &blacklist.DeleteRes{}
	return
}

func (c *ControllerBlacklist) Status(ctx context.Context, req *blacklist.StatusReq) (res *blacklist.StatusRes, err error) {
	err = service.SysBlackList().Status(ctx, req.BlacklistStatusInp)
	if err != nil {
		return nil, err
	}
	res = &blacklist.StatusRes{}
	return
}

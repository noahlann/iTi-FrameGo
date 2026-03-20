package system

import (
	"context"

	"iTi-FrameGo/api/system/user"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerUser) Detail(ctx context.Context, req *user.DetailReq) (res *user.DetailRes, err error) {
	fullUser, err := service.SysUser().GetFullUser(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &user.DetailRes{FullUserModel: fullUser}
	return
}

func (c *ControllerUser) List(ctx context.Context, req *user.ListReq) (res *user.ListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysUser().ListOrPage(ctx, &req.SysUserQueryInp)
	if err != nil {
		return
	}
	res = new(user.ListRes)
	res.UserListModel = list.Sensitive()
	return
}

func (c *ControllerUser) Page(ctx context.Context, req *user.PageReq) (res *user.PageRes, err error) {
	list, totalCount, err := service.SysUser().ListOrPage(ctx, &req.SysUserQueryInp)
	if err != nil {
		return
	}
	res = new(user.PageRes)
	res.UserListModel = list.Sensitive()
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerUser) Create(ctx context.Context, req *user.CreateReq) (res *user.CreateRes, err error) {
	err = service.SysUser().Create(ctx, &req.UserCreateInp)
	if err != nil {
		return nil, err
	}
	res = &user.CreateRes{}
	return
}

func (c *ControllerUser) Update(ctx context.Context, req *user.UpdateReq) (res *user.UpdateRes, err error) {
	err = service.SysUser().Update(ctx, &req.UserUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &user.UpdateRes{}
	return
}

func (c *ControllerUser) Delete(ctx context.Context, req *user.DeleteReq) (res *user.DeleteRes, err error) {
	err = service.SysUser().Delete(ctx, &req.IdsInp)
	if err != nil {
		return nil, err
	}
	res = &user.DeleteRes{}
	return
}

func (c *ControllerUser) DeleteById(ctx context.Context, req *user.DeleteByIdReq) (res *user.DeleteByIdRes, err error) {
	err = service.SysUser().Delete(ctx, &basedto.IdsInp{Ids: []any{req.Id}})
	if err != nil {
		return nil, err
	}
	res = &user.DeleteByIdRes{}
	return
}

func (c *ControllerUser) CheckDuplicated(ctx context.Context, req *user.CheckDuplicatedReq) (res *user.CheckDuplicatedRes, err error) {
	err = service.SysUser().CheckDuplicated(ctx, &req.UserCheckDuplicatedInp)
	if err != nil {
		return nil, err
	}
	res = &user.CheckDuplicatedRes{}
	return
}

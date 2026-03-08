package system

import (
	"context"
	"iTi-FrameGo/api/system/resource"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerResource) List(ctx context.Context, req *resource.ListReq) (res *resource.ListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysResource().ListOrPage(ctx, req.ResourceQueryInp)
	if err != nil {
		return nil, err
	}
	res = &resource.ListRes{
		ResourceListModel: &systemdto.ResourceListModel{List: list},
	}
	return
}

func (c *ControllerResource) Page(ctx context.Context, req *resource.PageReq) (res *resource.PageRes, err error) {
	list, totalCount, err := service.SysResource().ListOrPage(ctx, req.ResourceQueryInp)
	if err != nil {
		return nil, err
	}
	res = &resource.PageRes{
		ResourceListModel: &systemdto.ResourceListModel{List: list},
	}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerResource) Detail(ctx context.Context, req *resource.DetailReq) (res *resource.DetailRes, err error) {
	detail, err := service.SysResource().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &resource.DetailRes{
		ResourceDetailModel: detail,
	}
	return
}

func (c *ControllerResource) Create(ctx context.Context, req *resource.CreateReq) (res *resource.CreateRes, err error) {
	err = service.SysResource().Create(ctx, req.ResourceCreateInp)
	if err != nil {
		return nil, err
	}
	res = &resource.CreateRes{}
	return
}

func (c *ControllerResource) Update(ctx context.Context, req *resource.UpdateReq) (res *resource.UpdateRes, err error) {
	err = service.SysResource().Update(ctx, req.ResourceUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &resource.UpdateRes{}
	return
}

func (c *ControllerResource) Delete(ctx context.Context, req *resource.DeleteReq) (res *resource.DeleteRes, err error) {
	var ids []string
	if err = gconv.Scan(req.Ids, &ids); err != nil {
		return nil, err
	}
	err = service.SysResource().Delete(ctx, ids)
	if err != nil {
		return nil, err
	}
	res = &resource.DeleteRes{}
	return
}

func (c *ControllerResource) Sync(ctx context.Context, req *resource.SyncReq) (res *resource.SyncRes, err error) {
	addedCount, updateCount, err := service.SysResource().Sync(ctx, req.ResourceSyncInp)
	if err != nil {
		return nil, err
	}
	res = &resource.SyncRes{
		AddedCount:  addedCount,
		UpdateCount: updateCount,
	}
	return
}

func (c *ControllerResource) Group(ctx context.Context, req *resource.GroupReq) (res *resource.GroupRes, err error) {
	list, err := service.SysResource().GetResourceGroup(ctx)
	if err != nil {
		return nil, err
	}
	res = &resource.GroupRes{
		List: list,
	}
	return
}

func (c *ControllerResource) Status(ctx context.Context, req *resource.StatusReq) (res *resource.StatusRes, err error) {
	err = service.SysResource().Status(ctx, req.ResourceStatusInp)
	if err != nil {
		return nil, err
	}
	res = &resource.StatusRes{}
	return
}

func (c *ControllerResource) CheckCode(ctx context.Context, req *resource.CheckCodeReq) (res *resource.CheckCodeRes, err error) {
	err = service.SysResource().CheckCode(ctx, req.ResourceCheckCodeInp)
	if err != nil {
		return nil, err
	}
	res = &resource.CheckCodeRes{}
	return
}

package system

import (
	"context"
	"iTi-FrameGo/api/system/area"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerArea) List(ctx context.Context, req *area.ListReq) (res *area.ListRes, err error) {
	list, err := service.SysArea().List(ctx, req.AreaQueryInp)
	if err != nil {
		return nil, err
	}
	res = &area.ListRes{
		AreaListModel: &systemdto.AreaListModel{List: list},
	}
	return
}

func (c *ControllerArea) Detail(ctx context.Context, req *area.DetailReq) (res *area.DetailRes, err error) {
	detail, err := service.SysArea().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &area.DetailRes{
		AreaDetailModel: detail,
	}
	return
}

func (c *ControllerArea) Tree(ctx context.Context, req *area.TreeReq) (res *area.TreeRes, err error) {
	treeNodes, err := service.SysArea().GetAreaTree(ctx, req.Pid)
	if err != nil {
		return nil, err
	}
	res = &area.TreeRes{
		List: treeNodes,
	}
	return
}

func (c *ControllerArea) GetByPid(ctx context.Context, req *area.GetByPidReq) (res *area.GetByPidRes, err error) {
	list, err := service.SysArea().GetAreaByPid(ctx, req.Pid)
	if err != nil {
		return nil, err
	}
	res = &area.GetByPidRes{
		AreaListModel: &systemdto.AreaListModel{List: list},
	}
	return
}

func (c *ControllerArea) Cascader(ctx context.Context, req *area.CascaderReq) (res *area.CascaderRes, err error) {
	list, err := service.SysArea().GetAreaCascader(ctx)
	if err != nil {
		return nil, err
	}
	res = &area.CascaderRes{
		List: list,
	}
	return
}

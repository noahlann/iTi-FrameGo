package system

import (
	"context"

	"iTi-FrameGo/api/system/dept"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerDept) List(ctx context.Context, req *dept.ListReq) (res *dept.ListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysDept().ListOrPage(ctx, &req.DeptQueryInp)
	if err != nil {
		return nil, err
	}
	res = &dept.ListRes{DeptListModel: &systemdto.DeptListModel{List: list}}
	return
}

func (c *ControllerDept) Page(ctx context.Context, req *dept.PageReq) (res *dept.PageRes, err error) {
	list, totalCount, err := service.SysDept().ListOrPage(ctx, &req.DeptQueryInp)
	if err != nil {
		return nil, err
	}
	res = &dept.PageRes{DeptListModel: &systemdto.DeptListModel{List: list}}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerDept) Detail(ctx context.Context, req *dept.DetailReq) (res *dept.DetailRes, err error) {
	detail, err := service.SysDept().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &dept.DetailRes{DeptDetailModel: detail}
	return
}

func (c *ControllerDept) Create(ctx context.Context, req *dept.CreateReq) (res *dept.CreateRes, err error) {
	err = service.SysDept().Create(ctx, &req.DeptCreateInp)
	if err != nil {
		return nil, err
	}
	res = &dept.CreateRes{}
	return
}

func (c *ControllerDept) Update(ctx context.Context, req *dept.UpdateReq) (res *dept.UpdateRes, err error) {
	err = service.SysDept().Update(ctx, &req.DeptUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &dept.UpdateRes{}
	return
}

func (c *ControllerDept) Delete(ctx context.Context, req *dept.DeleteReq) (res *dept.DeleteRes, err error) {
	var ids []string
	if err = gconv.Scan(req.Ids, &ids); err != nil {
		return nil, err
	}
	err = service.SysDept().Delete(ctx, ids)
	if err != nil {
		return nil, err
	}
	res = &dept.DeleteRes{}
	return
}

func (c *ControllerDept) DeleteById(ctx context.Context, req *dept.DeleteByIdReq) (res *dept.DeleteByIdRes, err error) {
	err = service.SysDept().Delete(ctx, []string{req.Id})
	if err != nil {
		return nil, err
	}
	res = &dept.DeleteByIdRes{}
	return
}

func (c *ControllerDept) Tree(ctx context.Context, req *dept.TreeReq) (res *dept.TreeRes, err error) {
	treeNodes, err := service.SysDept().GetDeptTree(ctx, req.Pid)
	if err != nil {
		return nil, err
	}
	res = &dept.TreeRes{List: treeNodes}
	return
}

func (c *ControllerDept) Status(ctx context.Context, req *dept.StatusReq) (res *dept.StatusRes, err error) {
	err = service.SysDept().Status(ctx, &req.DeptStatusInp)
	if err != nil {
		return nil, err
	}
	res = &dept.StatusRes{}
	return
}

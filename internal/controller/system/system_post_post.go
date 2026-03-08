package system

import (
	"context"
	"iTi-FrameGo/api/system/post"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerPost) List(ctx context.Context, req *post.ListReq) (res *post.ListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysPost().ListOrPage(ctx, req.PostQueryInp)
	if err != nil {
		return nil, err
	}
	res = &post.ListRes{
		PostListModel: &systemdto.PostListModel{List: list},
	}
	return
}

func (c *ControllerPost) Page(ctx context.Context, req *post.PageReq) (res *post.PageRes, err error) {
	list, totalCount, err := service.SysPost().ListOrPage(ctx, req.PostQueryInp)
	if err != nil {
		return nil, err
	}
	res = &post.PageRes{
		PostListModel: &systemdto.PostListModel{List: list},
	}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerPost) Detail(ctx context.Context, req *post.DetailReq) (res *post.DetailRes, err error) {
	detail, err := service.SysPost().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &post.DetailRes{
		PostDetailModel: detail,
	}
	return
}

func (c *ControllerPost) Create(ctx context.Context, req *post.CreateReq) (res *post.CreateRes, err error) {
	err = service.SysPost().Create(ctx, req.PostCreateInp)
	if err != nil {
		return nil, err
	}
	res = &post.CreateRes{}
	return
}

func (c *ControllerPost) Update(ctx context.Context, req *post.UpdateReq) (res *post.UpdateRes, err error) {
	err = service.SysPost().Update(ctx, req.PostUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &post.UpdateRes{}
	return
}

func (c *ControllerPost) Delete(ctx context.Context, req *post.DeleteReq) (res *post.DeleteRes, err error) {
	var ids []string
	if err = gconv.Scan(req.Ids, &ids); err != nil {
		return nil, err
	}
	err = service.SysPost().Delete(ctx, ids)
	if err != nil {
		return nil, err
	}
	res = &post.DeleteRes{}
	return
}

func (c *ControllerPost) Status(ctx context.Context, req *post.StatusReq) (res *post.StatusRes, err error) {
	err = service.SysPost().Status(ctx, req.PostStatusInp)
	if err != nil {
		return nil, err
	}
	res = &post.StatusRes{}
	return
}

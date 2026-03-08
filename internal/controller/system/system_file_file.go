package system

import (
	"context"

	"iTi-FrameGo/api/system/file"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
)

// Detail 查询文件详情
func (c *ControllerFile) Detail(ctx context.Context, req *file.DetailReq) (res *file.DetailRes, err error) {
	detail, err := service.SysFile().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &file.DetailRes{
		FileDetailModel: detail,
	}
	return
}

// List 查询文件列表
func (c *ControllerFile) List(ctx context.Context, req *file.ListReq) (res *file.ListRes, err error) {
	req.PageReq = nil // 列表模式不分页
	list, _, err := service.SysFile().ListOrPage(ctx, req.FileQueryInp)
	if err != nil {
		return nil, err
	}
	res = &file.ListRes{
		FileListModel: &systemdto.FileListModel{List: list},
	}
	return
}

// Page 分页查询文件列表
func (c *ControllerFile) Page(ctx context.Context, req *file.PageReq) (res *file.PageRes, err error) {
	list, totalCount, err := service.SysFile().ListOrPage(ctx, req.FileQueryInp)
	if err != nil {
		return nil, err
	}
	res = &file.PageRes{
		FileListModel: &systemdto.FileListModel{List: list},
	}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

// Update 更新文件信息
func (c *ControllerFile) Update(ctx context.Context, req *file.UpdateReq) (res *file.UpdateRes, err error) {
	err = service.SysFile().Update(ctx, req.FileUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &file.UpdateRes{}
	return
}

// Delete 删除文件
func (c *ControllerFile) Delete(ctx context.Context, req *file.DeleteReq) (res *file.DeleteRes, err error) {
	err = service.SysFile().Delete(ctx, req.IdsInp)
	if err != nil {
		return nil, err
	}
	res = &file.DeleteRes{}
	return
}

// Stats 文件统计
func (c *ControllerFile) Stats(ctx context.Context, req *file.StatsReq) (res *file.StatsRes, err error) {
	stats, err := service.SysFile().Stats(ctx)
	if err != nil {
		return nil, err
	}
	res = &file.StatsRes{
		FileStatsModel: stats,
	}
	return
}

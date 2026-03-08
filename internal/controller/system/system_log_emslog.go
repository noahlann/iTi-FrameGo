package system

import (
	"context"
	"iTi-FrameGo/api/system/log"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerLog) EmsLogList(ctx context.Context, req *log.EmsLogListReq) (res *log.EmsLogListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysEmsLog().ListOrPage(ctx, req.EmsLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &log.EmsLogListRes{
		List: list,
	}
	return
}

func (c *ControllerLog) EmsLogPage(ctx context.Context, req *log.EmsLogPageReq) (res *log.EmsLogPageRes, err error) {
	list, totalCount, err := service.SysEmsLog().ListOrPage(ctx, req.EmsLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &log.EmsLogPageRes{
		List: list,
	}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerLog) EmsLogDetail(ctx context.Context, req *log.EmsLogDetailReq) (res *log.EmsLogDetailRes, err error) {
	detail, err := service.SysEmsLog().Detail(ctx, req.IdInp)
	if err != nil {
		return nil, err
	}
	res = &log.EmsLogDetailRes{
		SysEmsLog: detail,
	}
	return
}

func (c *ControllerLog) EmsLogDelete(ctx context.Context, req *log.EmsLogDeleteReq) (res *log.EmsLogDeleteRes, err error) {
	err = service.SysEmsLog().Delete(ctx, req.IdsInp)
	if err != nil {
		return nil, err
	}
	res = &log.EmsLogDeleteRes{}
	return
}

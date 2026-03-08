package system

import (
	"context"
	"iTi-FrameGo/api/system/log"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerLog) LoginLogList(ctx context.Context, req *log.LoginLogListReq) (res *log.LoginLogListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysLoginLog().ListOrPage(ctx, req.LoginLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &log.LoginLogListRes{
		List: list,
	}
	return
}

func (c *ControllerLog) LoginLogPage(ctx context.Context, req *log.LoginLogPageReq) (res *log.LoginLogPageRes, err error) {
	list, totalCount, err := service.SysLoginLog().ListOrPage(ctx, req.LoginLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &log.LoginLogPageRes{
		List: list,
	}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerLog) LoginLogDelete(ctx context.Context, req *log.LoginLogDeleteReq) (res *log.LoginLogDeleteRes, err error) {
	err = service.SysLoginLog().Delete(ctx, req.IdsInp)
	if err != nil {
		return nil, err
	}
	res = &log.LoginLogDeleteRes{}
	return
}

func (c *ControllerLog) LoginLogExport(ctx context.Context, req *log.LoginLogExportReq) (res *log.LoginLogExportRes, err error) {
	err = service.SysLoginLog().Export(ctx, req.LoginLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &log.LoginLogExportRes{}
	return
}

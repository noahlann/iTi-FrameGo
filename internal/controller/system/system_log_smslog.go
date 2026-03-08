package system

import (
	"context"
	"iTi-FrameGo/api/system/log"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerLog) SmsLogList(ctx context.Context, req *log.SmsLogListReq) (res *log.SmsLogListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysSmsLog().ListOrPage(ctx, req.SmsLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &log.SmsLogListRes{
		List: list,
	}
	return
}

func (c *ControllerLog) SmsLogPage(ctx context.Context, req *log.SmsLogPageReq) (res *log.SmsLogPageRes, err error) {
	list, totalCount, err := service.SysSmsLog().ListOrPage(ctx, req.SmsLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &log.SmsLogPageRes{
		List: list,
	}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerLog) SmsLogDetail(ctx context.Context, req *log.SmsLogDetailReq) (res *log.SmsLogDetailRes, err error) {
	detail, err := service.SysSmsLog().Detail(ctx, req.IdInp)
	if err != nil {
		return nil, err
	}
	res = &log.SmsLogDetailRes{
		SysSmsLog: detail,
	}
	return
}

func (c *ControllerLog) SmsLogDelete(ctx context.Context, req *log.SmsLogDeleteReq) (res *log.SmsLogDeleteRes, err error) {
	err = service.SysSmsLog().Delete(ctx, req.IdsInp)
	if err != nil {
		return nil, err
	}
	res = &log.SmsLogDeleteRes{}
	return
}

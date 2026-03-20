package system

import (
	"context"

	"iTi-FrameGo/api/system/log"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerLog) AccessLogList(ctx context.Context, req *log.AccessLogListReq) (res *log.AccessLogListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysLog().ListOrPage(ctx, &req.SysLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &log.AccessLogListRes{List: list}
	return
}

func (c *ControllerLog) AccessLogPage(ctx context.Context, req *log.AccessLogPageReq) (res *log.AccessLogPageRes, err error) {
	list, totalCount, err := service.SysLog().ListOrPage(ctx, &req.SysLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &log.AccessLogPageRes{List: list}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerLog) AccessLogDetail(ctx context.Context, req *log.AccessLogDetailReq) (res *log.AccessLogDetailRes, err error) {
	detail, err := service.SysLog().Detail(ctx, &req.IdInp)
	if err != nil {
		return nil, err
	}
	res = &log.AccessLogDetailRes{SysLogModel: detail}
	return
}

func (c *ControllerLog) AccessLogDelete(ctx context.Context, req *log.AccessLogDeleteReq) (res *log.AccessLogDeleteRes, err error) {
	err = service.SysLog().Delete(ctx, &req.IdsInp)
	if err != nil {
		return nil, err
	}
	res = &log.AccessLogDeleteRes{}
	return
}

func (c *ControllerLog) AccessLogDeleteById(ctx context.Context, req *log.AccessLogDeleteByIdReq) (res *log.AccessLogDeleteByIdRes, err error) {
	err = service.SysLog().Delete(ctx, &basedto.IdsInp{Ids: []any{req.Id}})
	if err != nil {
		return nil, err
	}
	res = &log.AccessLogDeleteByIdRes{}
	return
}

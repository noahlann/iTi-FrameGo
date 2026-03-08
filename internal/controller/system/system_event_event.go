package system

import (
	"context"
	"iTi-FrameGo/api/system/event"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerEvent) List(ctx context.Context, req *event.ListReq) (res *event.ListRes, err error) {
	list, _, err := service.SysEventLog().ListOrPage(ctx, req.EventLogQueryInp)
	if err != nil {
		return nil, err
	}

	res = &event.ListRes{
		EventLogListModel: &systemdto.EventLogListModel{
			List: list,
		},
	}
	return
}

func (c *ControllerEvent) Page(ctx context.Context, req *event.PageReq) (res *event.PageRes, err error) {
	list, totalCount, err := service.SysEventLog().ListOrPage(ctx, req.EventLogQueryInp)
	if err != nil {
		return nil, err
	}

	res = &event.PageRes{
		EventLogListModel: &systemdto.EventLogListModel{
			List: list,
		},
	}
	res.PageRes.Pack(req.EventLogQueryInp, totalCount)
	return
}

func (c *ControllerEvent) Detail(ctx context.Context, req *event.DetailReq) (res *event.DetailRes, err error) {
	detail, err := service.SysEventLog().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	res = &event.DetailRes{
		EventLogDetailModel: detail,
	}
	return
}

func (c *ControllerEvent) HandleList(ctx context.Context, req *event.HandleListReq) (res *event.HandleListRes, err error) {
	list, _, err := service.SysEventLog().HandleListOrPage(ctx, req.EventHandleLogQueryInp)
	if err != nil {
		return nil, err
	}

	res = &event.HandleListRes{
		EventHandleLogListModel: &systemdto.EventHandleLogListModel{
			List: list,
		},
	}
	return
}

func (c *ControllerEvent) HandlePage(ctx context.Context, req *event.HandlePageReq) (res *event.HandlePageRes, err error) {
	list, totalCount, err := service.SysEventLog().HandleListOrPage(ctx, req.EventHandleLogQueryInp)
	if err != nil {
		return nil, err
	}

	res = &event.HandlePageRes{
		EventHandleLogListModel: &systemdto.EventHandleLogListModel{
			List: list,
		},
	}
	res.PageRes.Pack(req.EventHandleLogQueryInp, totalCount)
	return
}

func (c *ControllerEvent) Stats(ctx context.Context, req *event.StatsReq) (res *event.StatsRes, err error) {
	list, err := service.SysEventLog().Stats(ctx, req.EventLogStatsInp)
	if err != nil {
		return nil, err
	}

	res = &event.StatsRes{
		List: list,
	}
	return
}

func (c *ControllerEvent) Retry(ctx context.Context, req *event.RetryReq) (res *event.RetryRes, err error) {
	success, message, err := service.SysEventLog().Retry(ctx, req.EventId, req.HandlerName)
	if err != nil {
		return nil, err
	}

	res = &event.RetryRes{
		Success: success,
		Message: message,
	}
	return
}

func (c *ControllerEvent) BatchRetry(ctx context.Context, req *event.BatchRetryReq) (res *event.BatchRetryRes, err error) {
	successCount, failCount, messages, err := service.SysEventLog().BatchRetry(ctx, req.EventIds)
	if err != nil {
		return nil, err
	}

	res = &event.BatchRetryRes{
		SuccessCount: successCount,
		FailCount:    failCount,
		Messages:     messages,
	}
	return
}

func (c *ControllerEvent) Metrics(ctx context.Context, req *event.MetricsReq) (res *event.MetricsRes, err error) {
	metrics, err := service.SysEventLog().GetMetrics(ctx)
	if err != nil {
		return nil, err
	}

	res = &event.MetricsRes{
		EventBusMetrics: metrics,
	}
	return
}

func (c *ControllerEvent) RegisteredEvents(ctx context.Context, req *event.RegisteredEventsReq) (res *event.RegisteredEventsRes, err error) {
	events, err := service.SysEventLog().GetRegisteredEvents(ctx)
	if err != nil {
		return nil, err
	}

	res = &event.RegisteredEventsRes{
		Events: events,
	}
	return
}

func (c *ControllerEvent) Delete(ctx context.Context, req *event.DeleteReq) (res *event.DeleteRes, err error) {
	var ids []string
	if err = gconv.Scan(req.Ids, &ids); err != nil {
		return nil, err
	}

	err = service.SysEventLog().Delete(ctx, ids)
	if err != nil {
		return nil, err
	}

	res = &event.DeleteRes{}
	return
}

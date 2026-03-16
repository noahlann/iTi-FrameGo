package system

import (
	"context"

	"iTi-FrameGo/api/system/scheduler"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerScheduler) TaskPage(ctx context.Context, req *scheduler.TaskPageReq) (res *scheduler.TaskPageRes, err error) {
	list, totalCount, err := service.SysScheduler().ListOrPage(ctx, req.SchedulerTaskQueryInp)
	if err != nil {
		return nil, err
	}
	res = &scheduler.TaskPageRes{SchedulerTaskListModel: list}
	res.PageRes.Pack(req.SchedulerTaskQueryInp, totalCount)
	return
}

func (c *ControllerScheduler) TaskList(ctx context.Context, req *scheduler.TaskListReq) (res *scheduler.TaskListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysScheduler().ListOrPage(ctx, req.SchedulerTaskQueryInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.TaskListRes{SchedulerTaskListModel: list}, nil
}

func (c *ControllerScheduler) TaskDetail(ctx context.Context, req *scheduler.TaskDetailReq) (res *scheduler.TaskDetailRes, err error) {
	detail, err := service.SysScheduler().Detail(ctx, req.SchedulerTaskDetailInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.TaskDetailRes{SchedulerTaskDetailModel: detail}, nil
}

func (c *ControllerScheduler) TaskCreate(ctx context.Context, req *scheduler.TaskCreateReq) (res *scheduler.TaskCreateRes, err error) {
	err = service.SysScheduler().Create(ctx, req.SchedulerTaskCreateInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.TaskCreateRes{}, nil
}

func (c *ControllerScheduler) TaskUpdate(ctx context.Context, req *scheduler.TaskUpdateReq) (res *scheduler.TaskUpdateRes, err error) {
	err = service.SysScheduler().Update(ctx, req.SchedulerTaskUpdateInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.TaskUpdateRes{}, nil
}

func (c *ControllerScheduler) TaskDelete(ctx context.Context, req *scheduler.TaskDeleteReq) (res *scheduler.TaskDeleteRes, err error) {
	err = service.SysScheduler().Delete(ctx, req.SchedulerTaskActionInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.TaskDeleteRes{}, nil
}

func (c *ControllerScheduler) TaskEnable(ctx context.Context, req *scheduler.TaskEnableReq) (res *scheduler.TaskEnableRes, err error) {
	err = service.SysScheduler().Enable(ctx, req.SchedulerTaskActionInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.TaskEnableRes{}, nil
}

func (c *ControllerScheduler) TaskDisable(ctx context.Context, req *scheduler.TaskDisableReq) (res *scheduler.TaskDisableRes, err error) {
	err = service.SysScheduler().Disable(ctx, req.SchedulerTaskActionInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.TaskDisableRes{}, nil
}

func (c *ControllerScheduler) TaskTrigger(ctx context.Context, req *scheduler.TaskTriggerReq) (res *scheduler.TaskTriggerRes, err error) {
	model, err := service.SysScheduler().Trigger(ctx, req.SchedulerTaskTriggerInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.TaskTriggerRes{SchedulerTriggerModel: model}, nil
}

func (c *ControllerScheduler) LogPage(ctx context.Context, req *scheduler.LogPageReq) (res *scheduler.LogPageRes, err error) {
	list, totalCount, err := service.SysScheduler().LogPage(ctx, req.SchedulerLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &scheduler.LogPageRes{SchedulerLogListModel: list}
	res.PageRes.Pack(req.SchedulerLogQueryInp, totalCount)
	return
}

func (c *ControllerScheduler) LogDetail(ctx context.Context, req *scheduler.LogDetailReq) (res *scheduler.LogDetailRes, err error) {
	detail, err := service.SysScheduler().LogDetail(ctx, req.SchedulerLogDetailInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.LogDetailRes{Detail: detail}, nil
}

func (c *ControllerScheduler) LogDelete(ctx context.Context, req *scheduler.LogDeleteReq) (res *scheduler.LogDeleteRes, err error) {
	err = service.SysScheduler().LogDelete(ctx, req.SchedulerTaskActionInp)
	if err != nil {
		return nil, err
	}
	return &scheduler.LogDeleteRes{}, nil
}

func (c *ControllerScheduler) HandlerList(ctx context.Context, req *scheduler.HandlerListReq) (res *scheduler.HandlerListRes, err error) {
	list := service.SysScheduler().RegisteredHandlers(ctx)
	return &scheduler.HandlerListRes{SchedulerHandlerListModel: &systemdto.SchedulerHandlerListModel{List: list}}, nil
}

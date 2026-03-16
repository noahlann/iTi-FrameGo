package scheduler

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

type TaskPageReq struct {
	g.Meta `path:"/scheduler/task/page" method:"get" tags:"Sys-Scheduler" perm:"system.scheduler.task.list" summary:"分页查询调度任务"`
	*systemdto.SchedulerTaskQueryInp
}

type TaskPageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.SchedulerTaskListModel
	basedto.PageRes
}

type TaskListReq struct {
	g.Meta `path:"/scheduler/task/list" method:"get" tags:"Sys-Scheduler" perm:"system.scheduler.task.list" summary:"查询调度任务列表"`
	*systemdto.SchedulerTaskQueryInp
}

type TaskListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.SchedulerTaskListModel
}

type TaskDetailReq struct {
	g.Meta `path:"/scheduler/task/detail" method:"get" tags:"Sys-Scheduler" perm:"system.scheduler.task.info" summary:"查询调度任务详情"`
	*systemdto.SchedulerTaskDetailInp
}

type TaskDetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.SchedulerTaskDetailModel
}

type TaskCreateReq struct {
	g.Meta `path:"/scheduler/task/create" method:"post" tags:"Sys-Scheduler" perm:"system.scheduler.task.add" summary:"创建调度任务"`
	*systemdto.SchedulerTaskCreateInp
}

type TaskCreateRes struct {
	g.Meta `mime:"application/json"`
}

type TaskUpdateReq struct {
	g.Meta `path:"/scheduler/task/update" method:"put" tags:"Sys-Scheduler" perm:"system.scheduler.task.update" summary:"更新调度任务"`
	*systemdto.SchedulerTaskUpdateInp
}

type TaskUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type TaskDeleteReq struct {
	g.Meta `path:"/scheduler/task/delete" method:"delete" tags:"Sys-Scheduler" perm:"system.scheduler.task.delete" summary:"删除调度任务"`
	*systemdto.SchedulerTaskActionInp
}

type TaskDeleteRes struct {
	g.Meta `mime:"application/json"`
}

type TaskEnableReq struct {
	g.Meta `path:"/scheduler/task/enable" method:"post" tags:"Sys-Scheduler" perm:"system.scheduler.task.status" summary:"启用调度任务"`
	*systemdto.SchedulerTaskActionInp
}

type TaskEnableRes struct {
	g.Meta `mime:"application/json"`
}

type TaskDisableReq struct {
	g.Meta `path:"/scheduler/task/disable" method:"post" tags:"Sys-Scheduler" perm:"system.scheduler.task.status" summary:"禁用调度任务"`
	*systemdto.SchedulerTaskActionInp
}

type TaskDisableRes struct {
	g.Meta `mime:"application/json"`
}

type TaskTriggerReq struct {
	g.Meta `path:"/scheduler/task/trigger" method:"post" tags:"Sys-Scheduler" perm:"system.scheduler.task.trigger" summary:"手动触发调度任务"`
	*systemdto.SchedulerTaskTriggerInp
}

type TaskTriggerRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.SchedulerTriggerModel
}

type LogPageReq struct {
	g.Meta `path:"/scheduler/log/page" method:"get" tags:"Sys-Scheduler" perm:"system.scheduler.log.list" summary:"分页查询调度日志"`
	*systemdto.SchedulerLogQueryInp
}

type LogPageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.SchedulerLogListModel
	basedto.PageRes
}

type LogDetailReq struct {
	g.Meta `path:"/scheduler/log/detail" method:"get" tags:"Sys-Scheduler" perm:"system.scheduler.log.info" summary:"查询调度日志详情"`
	*systemdto.SchedulerLogDetailInp
}

type LogDetailRes struct {
	g.Meta `mime:"application/json"`
	Detail any `json:"detail" dc:"日志详情"`
}

type LogDeleteReq struct {
	g.Meta `path:"/scheduler/log/delete" method:"delete" tags:"Sys-Scheduler" perm:"system.scheduler.log.delete" summary:"删除调度日志"`
	*systemdto.SchedulerTaskActionInp
}

type LogDeleteRes struct {
	g.Meta `mime:"application/json"`
}

type HandlerListReq struct {
	g.Meta `path:"/scheduler/handler/list" method:"get" tags:"Sys-Scheduler" perm:"system.scheduler.handler.list" summary:"查询已注册调度处理器"`
}

type HandlerListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.SchedulerHandlerListModel
}

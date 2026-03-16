package system

import (
	"context"
	libscheduler "iTi-FrameGo/internal/library/scheduler"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

const (
	schedulerHandlerAuditClean    = "system.audit.clean"
	schedulerHandlerEventLogClean = "system.event_log.clean"
	schedulerHandlerRequestClean  = "system.request_log.clean"
	schedulerHandlerLoginClean    = "system.login_log.clean"
)

func init() {
	libscheduler.MustRegister(schedulerHandlerAuditClean, func(ctx context.Context, tc *libscheduler.TaskContext) error {
		if err := service.SysAuditLog().Clean(ctx); err != nil {
			return err
		}
		if tc != nil {
			tc.SetResult(g.Map{"mode": "config"})
		}
		return nil
	}, &libscheduler.HandlerMeta{
		Key:         schedulerHandlerAuditClean,
		Name:        "审计日志清理",
		Description: "按审计配置清理过期审计日志",
	}, libscheduler.WithDefaultSchedule(&libscheduler.DefaultSchedule{
		ScheduleType: "cron",
		CronExpr:     "0 3 * * *",
		GroupName:    "system",
	}))

	libscheduler.MustRegister(schedulerHandlerEventLogClean, func(ctx context.Context, tc *libscheduler.TaskContext) error {
		retentionDays := retentionDaysFromTaskContext(tc, 7)
		if err := service.SysEventLog().Clean(ctx, retentionDays); err != nil {
			return err
		}
		if tc != nil {
			tc.SetResult(g.Map{"retentionDays": retentionDays})
		}
		return nil
	}, &libscheduler.HandlerMeta{
		Key:         schedulerHandlerEventLogClean,
		Name:        "事件日志清理",
		Description: "清理过期事件日志，支持 params.retentionDays 覆盖默认保留天数",
	}, libscheduler.WithDefaultSchedule(&libscheduler.DefaultSchedule{
		ScheduleType: "cron",
		CronExpr:     "0 4 * * *",
		GroupName:    "system",
		Params:       `{"retentionDays":7}`,
	}))

	libscheduler.MustRegister(schedulerHandlerRequestClean, func(ctx context.Context, tc *libscheduler.TaskContext) error {
		retentionDays := retentionDaysFromTaskContext(tc, 180)
		if err := service.SysLog().Clean(ctx, retentionDays); err != nil {
			return err
		}
		if tc != nil {
			tc.SetResult(g.Map{"retentionDays": retentionDays})
		}
		return nil
	}, &libscheduler.HandlerMeta{
		Key:         schedulerHandlerRequestClean,
		Name:        "请求日志清理",
		Description: "清理过期请求日志，支持 params.retentionDays 覆盖默认保留天数",
	}, libscheduler.WithDefaultSchedule(&libscheduler.DefaultSchedule{
		ScheduleType: "cron",
		CronExpr:     "0 5 * * *",
		GroupName:    "system",
		Params:       `{"retentionDays":180}`,
	}))

	libscheduler.MustRegister(schedulerHandlerLoginClean, func(ctx context.Context, tc *libscheduler.TaskContext) error {
		retentionDays := retentionDaysFromTaskContext(tc, 180)
		if err := service.SysLoginLog().Clean(ctx, retentionDays); err != nil {
			return err
		}
		if tc != nil {
			tc.SetResult(g.Map{"retentionDays": retentionDays})
		}
		return nil
	}, &libscheduler.HandlerMeta{
		Key:         schedulerHandlerLoginClean,
		Name:        "登录日志清理",
		Description: "清理过期登录日志，支持 params.retentionDays 覆盖默认保留天数",
	}, libscheduler.WithDefaultSchedule(&libscheduler.DefaultSchedule{
		ScheduleType: "cron",
		CronExpr:     "0 6 * * *",
		GroupName:    "system",
		Params:       `{"retentionDays":180}`,
	}))
}

func retentionDaysFromTaskContext(tc *libscheduler.TaskContext, defaultDays int) int {
	retentionDays := defaultDays
	if tc == nil {
		return retentionDays
	}
	if value, ok := tc.Params["retentionDays"]; ok {
		if parsed := gconv.Int(value); parsed > 0 {
			retentionDays = parsed
		}
	}
	return retentionDays
}

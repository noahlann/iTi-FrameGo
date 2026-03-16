package system

import (
	"context"
	"iTi-FrameGo/internal/library/config"
	libscheduler "iTi-FrameGo/internal/library/scheduler"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

const schedulerHandlerLogClean = "system.scheduler.log.clean"

func init() {
	libscheduler.MustRegister(schedulerHandlerLogClean, func(ctx context.Context, tc *libscheduler.TaskContext) error {
		conf, err := config.GetScheduler(ctx)
		if err != nil {
			return err
		}
		retentionDays := conf.LogRetentionDays
		if tc != nil {
			if value, ok := tc.Params["retentionDays"]; ok {
				if parsed := gconv.Int(value); parsed > 0 {
					retentionDays = parsed
				}
			}
		}
		if err := service.SysScheduler().LogClean(ctx, retentionDays); err != nil {
			return err
		}
		if tc != nil {
			tc.SetResult(g.Map{
				"retentionDays": retentionDays,
			})
		}
		return nil
	}, &libscheduler.HandlerMeta{
		Key:         schedulerHandlerLogClean,
		Name:        "调度日志清理",
		Description: "清理过期调度执行日志，支持 params.retentionDays 覆盖默认保留天数",
	}, libscheduler.WithDefaultSchedule(&libscheduler.DefaultSchedule{
		ScheduleType: "cron",
		CronExpr:     "10 3 * * *",
		GroupName:    "system",
	}))
}

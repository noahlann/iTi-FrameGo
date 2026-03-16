package cmd

import (
	"context"
	libscheduler "iTi-FrameGo/internal/library/scheduler"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	Scheduler = &gcmd.Command{
		Name:        "scheduler",
		Brief:       "任务调度器",
		Description: `启动 scheduler 扫描与执行服务`,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			libscheduler.Init(ctx)
			g.Log().Debug(ctx, "scheduler started ..")

			serverWg.Add(1)
			signalListen(ctx, signalHandlerForOverall)

			<-serverCloseSignal
			g.Log().Debug(ctx, "scheduler successfully closed ..")
			serverWg.Done()
			return nil
		},
	}
)

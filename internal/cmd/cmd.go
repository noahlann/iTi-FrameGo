package cmd

import (
	"context"
	libscheduler "iTi-FrameGo/internal/library/scheduler"
	"iTi-FrameGo/utility/util"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	Main = &gcmd.Command{
		Description: "默认 所有服务",
		Name:        "main",
		Usage:       "main",
		Brief:       "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			return All.Func(ctx, parser)
		},
	}

	All = &gcmd.Command{
		Name:        "all",
		Description: "包含所有服务",
		Brief:       "start all server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			g.Log().Debug(ctx, "正在启动...")
			ensureSchedulerStarted(ctx)

			var allServers = []*gcmd.Command{Scheduler, Http, Queue}

			for _, server := range allServers {
				var cmd = server
				util.SafeGo(ctx, func(ctx context.Context) {
					if err := cmd.Func(ctx, parser); err != nil {
						g.Log().Fatalf(ctx, "%v start fail:%+v", cmd.Name, err)
					}
				})
			}

			// 信号监听
			signalListen(ctx, signalHandlerForOverall)

			<-serverCloseSignal
			serverWg.Wait()
			g.Log().Debug(ctx, "所有服务已优雅关闭...")
			return
		},
	}
)

func init() {
	if err := Main.AddCommand(All, Http, Queue, Scheduler); err != nil {
		panic(err)
	}
}

func ensureSchedulerStarted(ctx context.Context) {
	libscheduler.Init(ctx)
}

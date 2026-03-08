package cmd

import (
	"context"
	"iTi-FrameGo/internal/library/queue"
	_ "iTi-FrameGo/internal/queues"
	"iTi-FrameGo/utility/util"

	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	Queue = &gcmd.Command{
		Name:        "queue",
		Brief:       "消息队列",
		Description: ``,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			// 服务日志处理
			// queue.Logger().SetHandlers(global.LoggingServeLogHandler)

			util.SafeGo(ctx, func(ctx context.Context) {
				queue.Logger().Debug(ctx, "start queue consumer..")
				queue.StartConsumersListener(ctx)
				queue.Logger().Debug(ctx, "start queue consumer success..")
			})

			serverWg.Add(1)

			// 信号监听
			signalListen(ctx, signalHandlerForOverall)

			<-serverCloseSignal
			queue.Logger().Debug(ctx, "queue successfully closed ..")
			serverWg.Done()
			return
		},
	}
)

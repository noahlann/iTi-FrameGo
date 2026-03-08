package event

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

// InitEventBus 初始化事件总线
func InitEventBus(ctx context.Context) {
	// 获取配置（如果没有配置则使用默认值）
	cfg := GetConfig()

	// 创建默认事件总线
	defaultBus = NewEventBus(cfg)

	// 初始化事件日志记录器
	InitEventLogger(ctx)

	g.Log().Infof(ctx, "事件总线初始化完成: workerCount=%d, queueSize=%d, enableLog=%v",
		cfg.WorkerCount, cfg.QueueSize, cfg.EnableLog)
}

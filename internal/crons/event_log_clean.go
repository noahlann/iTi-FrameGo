package crons

import (
	"context"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
)

func init() {
	// 每天凌晨3点清理过期事件日志（保留30天）
	_, err := gcron.Add(context.Background(), "0 3 * * *", func(ctx context.Context) {
		g.Log().Info(ctx, "开始清理过期事件日志...")
		if err := service.SysEventLog().Clean(ctx, 30); err != nil {
			g.Log().Errorf(ctx, "清理过期事件日志失败: %v", err)
		} else {
			g.Log().Info(ctx, "清理过期事件日志完成")
		}
	}, "CleanExpiredEventLogs")

	if err != nil {
		g.Log().Errorf(context.Background(), "注册事件日志清理定时任务失败: %v", err)
	}
}


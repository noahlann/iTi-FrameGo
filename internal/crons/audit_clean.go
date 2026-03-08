package crons

import (
	"context"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
)

func init() {
	// 每天凌晨3点清理过期审计日志（保留6个月）
	_, err := gcron.Add(context.Background(), "0 3 * * *", func(ctx context.Context) {
		g.Log().Info(ctx, "开始清理过期审计日志")

		if err := service.SysAuditLog().Clean(ctx); err != nil {
			g.Log().Error(ctx, "清理审计日志失败:", err)
			return
		}

		g.Log().Info(ctx, "清理审计日志完成")
	}, "CleanAuditLog")

	if err != nil {
		g.Log().Error(context.Background(), "注册审计日志清理定时任务失败:", err)
	}
}


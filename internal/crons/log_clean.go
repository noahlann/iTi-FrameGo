package crons

import (
	"context"
	"iTi-FrameGo/internal/dao"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gtime"
)

func init() {
	// 每天凌晨5点清理过期请求日志（保留6个月）
	_, err := gcron.Add(context.Background(), "0 5 * * *", func(ctx context.Context) {
		g.Log().Info(ctx, "开始清理过期请求日志")

		// 计算过期时间（6个月前）
		expireTime := gtime.Now().AddDate(0, -6, 0)

		// 清理请求日志
		result, err := dao.SysLog.Ctx(ctx).
			Where(dao.SysLog.Columns().CreatedAt+" < ?", expireTime).
			Delete()
		if err != nil {
			g.Log().Error(ctx, "清理请求日志失败:", err)
			return
		}

		affected, _ := result.RowsAffected()
		g.Log().Infof(ctx, "清理请求日志完成：删除 %d 条过期数据", affected)
	}, "CleanRequestLog")

	if err != nil {
		g.Log().Error(context.Background(), "注册请求日志清理定时任务失败:", err)
	}
}


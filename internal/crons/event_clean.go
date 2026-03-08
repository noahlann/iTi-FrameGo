package crons

import (
	"context"
	"iTi-FrameGo/internal/dao"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gtime"
)

func init() {
	// 每天凌晨4点清理过期事件日志（保留7天）
	_, err := gcron.Add(context.Background(), "0 4 * * *", func(ctx context.Context) {
		g.Log().Info(ctx, "开始清理过期事件日志")

		// 计算过期时间（7天前）
		expireTime := gtime.Now().AddDate(0, 0, -7)

		// 清理事件日志
		result1, err := dao.SysEventLog.Ctx(ctx).
			Where(dao.SysEventLog.Columns().CreatedAt+" < ?", expireTime).
			Delete()
		if err != nil {
			g.Log().Error(ctx, "清理事件日志失败:", err)
			return
		}

		affected1, _ := result1.RowsAffected()

		// 清理事件处理日志
		result2, err := dao.SysEventHandleLog.Ctx(ctx).
			Where(dao.SysEventHandleLog.Columns().CreatedAt+" < ?", expireTime).
			Delete()
		if err != nil {
			g.Log().Error(ctx, "清理事件处理日志失败:", err)
			return
		}

		affected2, _ := result2.RowsAffected()

		g.Log().Infof(ctx, "清理事件日志完成：事件日志 %d 条，处理日志 %d 条", affected1, affected2)
	}, "CleanEventLog")

	if err != nil {
		g.Log().Error(context.Background(), "注册事件日志清理定时任务失败:", err)
	}
}


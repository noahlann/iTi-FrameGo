package iaudit

import (
	"context"
	"database/sql"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

// TimeHook 默认时间审计处理器，使用默认配置
var TimeHook = NewIdentityHook(nil)

// NewTimeHook 构建新的时间处理器，使用给定配置，nil为默认配置
func NewTimeHook(config *TimeConfig) gdb.HookHandler {
	if config == nil {
		config = DefaultTimeConfig()
	}

	// 创建Hook处理器
	return gdb.HookHandler{
		Insert: func(ctx context.Context, in *gdb.HookInsertInput) (result sql.Result, err error) {
			// in.Data是gdb.List类型，需要处理每个元素
			if len(in.Data) == 0 {
				return in.Next(ctx)
			}

			for _, tmp := range in.Data {
				// 处理两个时间字段
				if createdAt, ok := tmp[config.CreatedAtField]; ok {
					gt := gconv.GTime(createdAt)
					if gt == nil {
						tmp[config.CreatedAtField] = gtime.Now()
					}
				}

				if updatedAt, ok := tmp[config.UpdatedAtField]; ok {
					gt := gconv.GTime(updatedAt)
					if gt == nil {
						tmp[config.UpdatedAtField] = gtime.Now()
					}
				}
			}

			// 继续执行原操作
			return in.Next(ctx)
		},
	}
}

package iaudit

import (
	"context"
	"database/sql"
	"iTi-FrameGo/internal/library/token"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"
)

// IdentityHook 默认身份审计Hook
var IdentityHook = NewIdentityHook(nil)

// NewIdentityHook 构建新的身份审计Hook处理器，使用给定配置，nil为默认配置
func NewIdentityHook(config *IdentityConfig) gdb.HookHandler {
	if config == nil {
		config = DefaultIdentityConfig()
	}

	// 创建Hook处理器
	return gdb.HookHandler{
		// 查询，附加用户信息
		// 插入
		Insert: func(ctx context.Context, in *gdb.HookInsertInput) (result sql.Result, err error) {
			// in.Data是gdb.List类型，需要处理每个元素
			if len(in.Data) == 0 {
				return in.Next(ctx)
			}

			currentUserId := token.UserId(ctx)

			for _, tmp := range in.Data {
				// 处理两个时间字段
				if createdBy, ok := tmp[config.CreatedByField]; ok {
					gt := gconv.String(createdBy)
					if gt == "" {
						tmp[config.CreatedByField] = currentUserId
					}
				}

				if updatedBy, ok := tmp[config.UpdatedByField]; ok {
					gt := gconv.String(updatedBy)
					if gt == "" {
						tmp[config.UpdatedByField] = currentUserId
					}
				}
			}

			// 继续执行原操作
			return in.Next(ctx)
		},
		// 更新
		Update: func(ctx context.Context, in *gdb.HookUpdateInput) (result sql.Result, err error) {
			return
		},
	}
}

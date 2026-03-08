package token

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"time"

	"github.com/click33/sa-token-go/core/adapter"
	"github.com/click33/sa-token-go/core/manager"
	"github.com/click33/sa-token-go/storage/memory"
	"github.com/click33/sa-token-go/stputil"
)

// InitToken 初始化 Token 系统
func InitToken(ctx context.Context) {
	// 没有配置则不初始化
	if len(GetAllConfigs()) == 0 {
		return
	}

	// 初始化所有 userType 的 Plugin
	for userType, cfg := range GetAllConfigs() {
		// 创建存储
		var storage adapter.Storage
		switch cfg.StorageType {
		case "redis":
			storage = NewRedisStorage(time.Second * 1)
		default:
			storage = memory.NewStorage()
		}

		// 创建 Plugin
		plugin := NewPlugin(manager.NewManager(storage, cfg.Config), userType)

		// 设置默认的 stputil Manager
		if userType == consts.DefaultUserType {
			stputil.SetManager(plugin.GetManager())
		}

		// 注册 Plugin
		RegisterPlugin(plugin)
	}
}

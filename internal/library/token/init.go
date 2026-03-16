package token

import (
	"context"
	"iTi-FrameGo/internal/consts"
	configlib "iTi-FrameGo/internal/library/config"
	"time"

	"github.com/click33/sa-token-go/core/adapter"
	"github.com/click33/sa-token-go/core/manager"
	"github.com/click33/sa-token-go/storage/memory"
	"github.com/click33/sa-token-go/stputil"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// InitToken 初始化 Token 系统
func InitToken(ctx context.Context) {
	if len(GetAllConfigs()) == 0 {
		cfg, err := configlib.GetToken(ctx)
		if err != nil {
			if gerror.Code(err).Code() != gcode.CodeNotFound.Code() {
				g.Log().Warningf(ctx, "Token配置加载失败，跳过初始化: %+v", err)
			}
			return
		}
		SetConfig(cfg)
	}

	plugins = make(map[string]*Plugin)

	for userType, cfg := range GetAllConfigs() {
		if cfg == nil || cfg.Config == nil {
			g.Log().Warningf(ctx, "Token配置无效，跳过初始化: userType=%s", userType)
			continue
		}

		var storage adapter.Storage
		switch cfg.StorageType {
		case "redis":
			storage = NewRedisStorage(time.Second * 1)
		default:
			storage = memory.NewStorage()
		}

		plugin := NewPlugin(manager.NewManager(storage, cfg.Config), userType)

		if userType == consts.DefaultUserType {
			stputil.SetStpLogic(plugin.Logic())
		}

		RegisterPlugin(plugin)
	}
}

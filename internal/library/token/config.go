package token

import (
	"strings"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
)

const (
	RefreshStrategyRotate = "rotate"
	RefreshStrategyReuse  = "reuse"
)

// configs 配置存储
var configs = make(map[string]*model.SaTokenConfig)

// SetConfig 设置 Token 配置
func SetConfig(cfg *model.TokenConfig) {
	nextConfigs := make(map[string]*model.SaTokenConfig)

	if cfg == nil {
		configs = nextConfigs
		return
	}
	if cfg.Default != nil {
		nextConfigs[consts.DefaultUserType] = cfg.Default
	}
	for k, v := range cfg.Custom {
		if v == nil {
			continue
		}
		nextConfigs[k] = v
	}

	configs = nextConfigs
}

// GetConfig 获取指定 userType 的配置
func GetConfig(userType string) *model.SaTokenConfig {
	if userType == "" {
		userType = consts.DefaultUserType
	}
	return configs[userType]
}

// GetAllConfigs 获取所有配置
func GetAllConfigs() map[string]*model.SaTokenConfig {
	return configs
}

// IsRefreshEnabled 是否启用刷新令牌
func IsRefreshEnabled(userType string) bool {
	cfg := GetConfig(userType)
	return cfg != nil && cfg.RefreshEnabled
}

// GetRefreshStrategy 获取规范化后的刷新策略
func GetRefreshStrategy(userType string) string {
	cfg := GetConfig(userType)
	if cfg == nil {
		return RefreshStrategyRotate
	}
	strategy := strings.ToLower(strings.TrimSpace(cfg.RefreshStrategy))
	switch strategy {
	case RefreshStrategyReuse:
		return RefreshStrategyReuse
	default:
		return RefreshStrategyRotate
	}
}

package token

import (
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
)

// configs 配置存储
var configs = make(map[string]*model.SaTokenConfig)

// SetConfig 设置 Token 配置
func SetConfig(cfg *model.TokenConfig) {
	if cfg == nil {
		return
	}
	if cfg.Default != nil {
		configs[consts.DefaultUserType] = cfg.Default
	}
	for k, v := range cfg.Custom {
		configs[k] = v
	}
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

package event

import (
	"iTi-FrameGo/internal/model"
)

// config 配置存储
var config *model.EventBusConfig

// SetConfig 设置事件总线配置
func SetConfig(cfg *model.EventBusConfig) {
	if cfg == nil {
		return
	}
	config = cfg
}

// GetConfig 获取事件总线配置
func GetConfig() *model.EventBusConfig {
	if config == nil {
		// 返回默认配置
		return &model.EventBusConfig{
			WorkerCount:    10,
			QueueSize:      1000,
			EnableLog:      true,
			DefaultTimeout: 30,
		}
	}
	return config
}

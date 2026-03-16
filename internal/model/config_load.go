package model

import tkcfg "github.com/click33/sa-token-go/core/config"

// 本地配置.

// LogConfig 日志配置
type LogConfig struct {
	Enabled  bool     `json:"enabled"`
	Queue    bool     `json:"queue"`
	SkipCode []string `json:"skipCode"`
}

// ServeLogConfig 服务日志配置
type ServeLogConfig struct {
	Enabled     bool     `json:"enabled"`
	Queue       bool     `json:"queue"`
	LevelFormat []string `json:"levelFormat"`
}

// TCPServerConfig tcp服务器配置
type TCPServerConfig struct {
	Address string `json:"address"`
}

// TCPClientConfig tcp客户端配置
type TCPClientConfig struct {
	Cron *TCPClientConnConfig `json:"cron"`
	Auth *TCPClientConnConfig `json:"auth"`
}

// TCPClientConnConfig tcp客户端认证
type TCPClientConnConfig struct {
	Group     string `json:"group"`
	Name      string `json:"name"`
	Address   string `json:"address"`
	AppId     string `json:"appId"`
	SecretKey string `json:"secretKey"`
}

// TCPConfig tcp服务器配置
type TCPConfig struct {
	Server *TCPServerConfig `json:"server"`
	Client *TCPClientConfig `json:"client"`
}

// SaTokenConfig Sa-Token增强配置
type SaTokenConfig struct {
	*tkcfg.Config
	StorageType     string `json:"storageType"`                // 存储类型
	RefreshEnabled  bool   `json:"refreshEnabled" d:"false"`   // 是否启用刷新令牌
	RefreshStrategy string `json:"refreshStrategy" d:"rotate"` // 刷新策略 rotate|reuse
}

// TokenConfig 令牌配置
type TokenConfig struct {
	Default *SaTokenConfig            `json:"default"` // 默认 userType(default)-SaTokenConfig
	Custom  map[string]*SaTokenConfig `json:"custom"`  // 分类型 userType(custom)-SaTokenConfig
}

// EventBusConfig 事件总线配置
type EventBusConfig struct {
	WorkerCount    int  `json:"workerCount"`    // 异步工作协程数
	QueueSize      int  `json:"queueSize"`      // 队列大小
	EnableLog      bool `json:"enableLog"`      // 是否启用日志记录
	DefaultTimeout int  `json:"defaultTimeout"` // 默认超时时间（秒）
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	Enabled          bool `json:"enabled" d:"true"`
	ScanInterval     int  `json:"scanInterval" d:"5"`
	WorkerPoolSize   int  `json:"workerPoolSize" d:"20"`
	MisfireThreshold int  `json:"misfireThreshold" d:"300"`
	LogRetentionDays int  `json:"logRetentionDays" d:"30"`
}

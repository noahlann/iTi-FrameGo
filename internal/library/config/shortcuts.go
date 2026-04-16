// internal/library/config/shortcuts.go
package config

import (
	"context"
	"fmt"
	"strings"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"

	"github.com/gogf/gf/v2/container/gset"
)

// GetWechat 获取微信配置
func GetWechat(ctx context.Context) (*model.WechatConfig, error) {
	return GetStruct[*model.WechatConfig](ctx, consts.ConfigGroupWechat)
}

// GetSms 获取短信配置
func GetSms(ctx context.Context) (*model.SmsConfig, error) {
	return GetStruct[*model.SmsConfig](ctx, consts.ConfigGroupSms)
}

// GetAuth 获取登录配置
func GetAuth(ctx context.Context) (*model.AuthConfig, error) {
	conf, err := GetStruct[*model.AuthConfig](ctx, consts.ConfigGroupAuth)
	if err != nil {
		return nil, err
	}

	conf.DefaultUserRoles = normalizeStringSliceConfig(conf.DefaultUserRoles)
	conf.DefaultUserRoleIds = normalizeStringSliceConfig(conf.DefaultUserRoleIds)
	conf.DefaultUserDepts = normalizeStringSliceConfig(conf.DefaultUserDepts)
	conf.DefaultUserPosts = normalizeStringSliceConfig(conf.DefaultUserPosts)

	if len(conf.DefaultUserRoles) > 0 {
		var (
			roleCols  = dao.SysRole.Columns()
			roles     = make([]*entity.SysRole, 0)
			roleIdSet = gset.NewTSet[string]()
		)
		if err := dao.SysRole.Ctx(ctx).
			Fields(roleCols.Id).
			WhereIn(roleCols.Code, conf.DefaultUserRoles).
			Distinct().Scan(&roles); err != nil {
			return nil, err
		}
		for _, r := range roles {
			roleIdSet.Add(r.Id)
		}
		if len(conf.DefaultUserRoleIds) >= 0 {
			roleIdSet.Add(conf.DefaultUserRoleIds...)
		}
		conf.DefaultUserRoleIds = roleIdSet.Slice()
	}

	return conf, nil
}

func normalizeStringSliceConfig(values []string) []string {
	if len(values) != 1 {
		return values
	}
	raw := strings.TrimSpace(values[0])
	if raw == "" {
		return []string{}
	}
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		raw = strings.TrimPrefix(strings.TrimSuffix(raw, "]"), "[")
	}
	if raw == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		part = strings.Trim(part, `"'`)
		if part != "" {
			result = append(result, part)
		}
	}
	if len(result) == 0 {
		return values
	}
	return result
}

// GetStorage 获取存储配置
func GetStorage(ctx context.Context) (*model.StorageConfig, error) {
	return GetStruct[*model.StorageConfig](ctx, consts.ConfigGroupStorage)
}

// GetNos 获取NOS配置
func GetNos(ctx context.Context) (*model.NosConfig, error) {
	return GetStruct[*model.NosConfig](ctx, consts.ConfigGroupNos)
}

// GetSmtp 获取邮件配置
func GetSmtp(ctx context.Context) (*model.EmailConfig, error) {
	conf, err := GetStruct[*model.EmailConfig](ctx, consts.ConfigGroupSmtp)
	if err != nil {
		return nil, err
	}
	conf.Addr = fmt.Sprintf("%s:%d", conf.Host, conf.Port)
	return conf, nil
}

// GetBasic 获取基础配置
func GetBasic(ctx context.Context) (*model.BasicConfig, error) {
	return GetStruct[*model.BasicConfig](ctx, consts.ConfigGroupBasic)
}

// GetGeo 获取地理配置
func GetGeo(ctx context.Context) (*model.GeoConfig, error) {
	return GetStruct[*model.GeoConfig](ctx, consts.ConfigGroupGeo)
}

// GetRole 获取角色配置（从数据库配置）
func GetRole(ctx context.Context) (*model.RoleConfig, error) {
	return GetStruct[*model.RoleConfig](ctx, consts.ConfigGroupRole)
}

func GetRisk(ctx context.Context) (*model.RiskConfig, error) {
	return GetStruct[*model.RiskConfig](ctx, consts.ConfigGroupRisk)
}

func GetSocial(ctx context.Context) (*model.SocialConfig, error) {
	return GetStruct[*model.SocialConfig](ctx, consts.ConfigGroupSocial)
}

// ========== 本地配置快捷方法 ==========

// GetLog 获取日志配置（从文件配置）
func GetLog(ctx context.Context) (*model.LogConfig, error) {
	return FileGetStruct[*model.LogConfig](ctx, "system.log")
}

// GetServeLog 获取服务日志配置（从文件配置）
func GetServeLog(ctx context.Context) (*model.ServeLogConfig, error) {
	return FileGetStruct[*model.ServeLogConfig](ctx, "system.serveLog")
}

// GetTCP 获取TCP配置（从文件配置）
func GetTCP(ctx context.Context) (*model.TCPConfig, error) {
	return FileGetStruct[*model.TCPConfig](ctx, "tcp")
}

// GetToken 获取令牌配置（从文件配置）
func GetToken(ctx context.Context) (*model.TokenConfig, error) {
	return FileGetStruct[*model.TokenConfig](ctx, "token")
}

// GetEventBus 获取事件总线配置（从文件配置）
func GetEventBus(ctx context.Context) (*model.EventBusConfig, error) {
	return FileGetStruct[*model.EventBusConfig](ctx, "eventBus")
}

// GetScheduler 获取调度器配置（从文件配置）
func GetScheduler(ctx context.Context) (*model.SchedulerConfig, error) {
	return FileGetStruct[*model.SchedulerConfig](ctx, "scheduler")
}

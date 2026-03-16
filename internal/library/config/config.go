// internal/library/config/config.go
package config

import (
	"context"
	"fmt"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/cfg"
	"iTi-FrameGo/utility/types"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

var (
	cache *gcache.Cache // 配置缓存
)

func init() {
	cache = gcache.New()

	// 注册配置变更事件监听器
	event.Subscribe(consts.EventConfigChanged, &event.HandlerConfig{
		Name: "ConfigCacheUpdater",
		Handler: func(ctx context.Context, e *event.Event) error {
			payload, ok := e.Data.(g.Map)
			if !ok {
				return nil
			}

			group := gconv.String(payload["group"])
			key := gconv.String(payload["key"])
			value := payload["value"]
			groupData := payload["groupData"] // 整个分组的数据

			if group == "" {
				return nil
			}

			// 情况1: 更新单个配置项
			if key != "" {
				cacheKey := fmt.Sprintf("config:%s.%s", group, key)

				// 如果事件中有value，直接使用
				if value != nil {
					_ = cache.Set(ctx, cacheKey, value, 0)
					g.Log().Infof(ctx, "[Config] 配置缓存已更新: %s.%s", group, key)
				} else {
					// 兜底：事件中没有value，主动查库
					dbValue, err := getFromDB(ctx, group, key)
					if err != nil {
						g.Log().Warningf(ctx, "[Config] 查询配置失败: %s.%s, err: %v", group, key, err)
						// 查询失败，清除缓存
						_, _ = cache.Remove(ctx, cacheKey)
					} else {
						_ = cache.Set(ctx, cacheKey, dbValue, 0)
						g.Log().Infof(ctx, "[Config] 配置缓存已更新(兜底): %s.%s", group, key)
					}
				}
				return nil
			}

			// 情况2: 更新整个分组
			if groupData != nil {
				// 事件中已包含整个分组的数据，直接更新缓存
				groupMap, ok := groupData.(map[string]any)
				if !ok {
					g.Log().Warningf(ctx, "[Config] 分组数据类型错误: %s", group)
					return nil
				}

				// 更新分组缓存
				groupCacheKey := fmt.Sprintf("config:group:%s", group)
				_ = cache.Set(ctx, groupCacheKey, groupMap, 0)

				// 同时更新该分组下所有单个key的缓存
				for k, v := range groupMap {
					cacheKey := fmt.Sprintf("config:%s.%s", group, k)
					_ = cache.Set(ctx, cacheKey, v, 0)
				}

				g.Log().Infof(ctx, "[Config] 配置分组缓存已更新: %s (%d项)", group, len(groupMap))
			} else {
				// 兜底：事件中没有groupData，主动查库
				groupMap, err := getGroupFromDB(ctx, group)
				if err != nil {
					g.Log().Warningf(ctx, "[Config] 查询配置分组失败: %s, err: %v", group, err)
					// 查询失败，清除缓存
					clearGroupCache(ctx, group)
				} else {
					// 更新分组缓存
					groupCacheKey := fmt.Sprintf("config:group:%s", group)
					_ = cache.Set(ctx, groupCacheKey, groupMap, 0)

					// 同时更新该分组下所有单个key的缓存
					for k, v := range groupMap {
						cacheKey := fmt.Sprintf("config:%s.%s", group, k)
						_ = cache.Set(ctx, cacheKey, v, 0)
					}

					g.Log().Infof(ctx, "[Config] 配置分组缓存已更新(兜底): %s (%d项)", group, len(groupMap))
				}
			}

			return nil
		},
	})
}

// ========== 数据库配置访问 ==========

// Get 获取单个配置值（永久缓存）
// 示例: value, err := config.Get[string](ctx, "sms", "smsMinInterval")
func Get[T any](ctx context.Context, group, key string, def ...T) (T, error) {
	var defaultValue T
	if len(def) > 0 {
		defaultValue = def[0]
	}

	cacheKey := fmt.Sprintf("config:%s.%s", group, key)

	// 1. 尝试从缓存获取
	cached, err := cache.Get(ctx, cacheKey)
	if err == nil && !cached.IsNil() {
		// 缓存中的值已经是转换后的类型，直接类型断言
		if converted, ok := cached.Val().(T); ok {
			return converted, nil
		}
	}

	// 2. 缓存未命中，从数据库读取（getFromDB已经做了类型转换）
	value, err := getFromDB(ctx, group, key)
	if err != nil {
		// 数据库也没有，返回默认值（不自动初始化）
		if gerror.Code(err).Code() == gcode.CodeNotFound.Code() {
			g.Log().Warningf(ctx, "[Config] 配置不存在: %s.%s，使用默认值", group, key)
			return defaultValue, nil
		}
		return defaultValue, err
	}

	// 3. 写入缓存（永久缓存，无过期时间）
	_ = cache.Set(ctx, cacheKey, value, 0)

	// 4. 类型断言
	if converted, ok := value.(T); ok {
		return converted, nil
	}

	// 5. 类型不匹配，返回默认值
	g.Log().Warningf(ctx, "[Config] 配置类型不匹配: %s.%s，使用默认值", group, key)
	return defaultValue, nil
}

// GetStruct 获取配置分组并填充到结构体（永久缓存）
// 示例: cfg, err := config.GetStruct[*model.SmsConfig](ctx, "sms")
func GetStruct[T any](ctx context.Context, group string) (T, error) {
	var result T
	cacheKey := fmt.Sprintf("config:group:%s", group)

	// 1. 尝试从缓存获取
	cached, err := cache.Get(ctx, cacheKey)
	if err == nil && !cached.IsNil() {
		if converted, ok := cached.Val().(T); ok {
			return converted, nil
		}
	}

	// 2. 缓存未命中，从数据库读取
	configMap, err := getGroupFromDB(ctx, group)
	if err != nil {
		// 数据库也没有，尝试初始化默认值
		if gerror.Code(err).Code() == gcode.CodeNotFound.Code() {
			g.Log().Infof(ctx, "[Config] 配置分组 [%s] 不存在，尝试初始化...", group)
			if err := initGroupConfig(ctx, group, &result); err == nil {
				// 初始化成功，从数据库读取（不重复查询，直接使用初始化的值）
				if err := cfg.FillStructDefaults(ctx, &result); err != nil {
					return result, gerror.Wrapf(err, "填充默认配置失败：%s", group)
				}
				// 写入缓存
				_ = cache.Set(ctx, cacheKey, result, 0)
				return result, nil
			}
		}

		// 返回填充了默认值的结构体
		_ = cfg.FillStructDefaults(ctx, &result)
		return result, err
	}

	// 3. 转换并填充默认值
	if err := cfg.MergeWithDefaults(ctx, g.Map(configMap), &result); err != nil {
		return result, gerror.Wrapf(err, "配置转换失败：%s", group)
	}

	// 4. 写入缓存（永久缓存，无过期时间）
	_ = cache.Set(ctx, cacheKey, result, 0)

	return result, nil
}

// ========== 文件配置访问 ==========

// FileGet 获取文件配置值
// 示例: value := config.FileGet[string](ctx, "server.address", "127.0.0.1:8080")
func FileGet[T any](ctx context.Context, pattern string, def ...T) T {
	var defaultValue T
	if len(def) > 0 {
		defaultValue = def[0]
	}

	value := g.Cfg().MustGet(ctx, pattern)
	if value.IsNil() {
		return defaultValue
	}

	// 直接使用 gconv.Convert 转换
	var result T
	if err := gconv.Scan(value.Val(), &result); err != nil {
		g.Log().Warningf(ctx, "[Config] 文件配置转换失败: %s, err: %v", pattern, err)
		return defaultValue
	}
	return result
}

// FileGetStruct 获取文件配置并填充到结构体
// 示例: cfg, err := config.FileGetStruct[*TokenConfig](ctx, "token")
func FileGetStruct[T any](ctx context.Context, pattern string) (T, error) {
	var result T

	value := g.Cfg().MustGet(ctx, pattern)
	if value.IsNil() {
		return result, gerror.NewCodef(gcode.CodeNotFound, "文件配置不存在：%s", pattern)
	}

	if err := value.Scan(&result); err != nil {
		return result, gerror.Wrapf(err, "文件配置转换失败：%s", pattern)
	}

	return result, nil
}

// FileMustGetStruct 获取文件配置并填充到结构体（失败panic）
func FileMustGetStruct[T any](ctx context.Context, pattern string) T {
	result, err := FileGetStruct[T](ctx, pattern)
	if err != nil {
		panic(err)
	}
	return result
}

// FileExists 检查文件配置是否存在
func FileExists(ctx context.Context, pattern string) bool {
	return !g.Cfg().MustGet(ctx, pattern).IsNil()
}

// ========== 内部方法 ==========

// getFromDB 从数据库获取单个配置值
func getFromDB(ctx context.Context, group, key string) (any, error) {
	cols := dao.SysConfig.Columns()

	var config *entity.SysConfig
	err := dao.SysConfig.Ctx(ctx).
		Where(cols.Group, group).
		Where(cols.Key, key).
		Where(cols.Status, consts.StatusEnabled).
		Scan(&config)

	if err != nil {
		return nil, gerror.Wrapf(err, "查询配置失败：%s.%s", group, key)
	}

	if config == nil {
		return nil, gerror.NewCodef(gcode.CodeNotFound, "配置不存在：%s.%s", group, key)
	}

	// 优先使用 value，其次 default_value
	value := config.Value
	if value == "" {
		value = config.DefaultValue
	}

	// 类型转换
	return types.Convert(value, config.Type), nil
}

// getGroupFromDB 从数据库获取配置分组
func getGroupFromDB(ctx context.Context, group string) (map[string]any, error) {
	cols := dao.SysConfig.Columns()

	var configs []*entity.SysConfig
	err := dao.SysConfig.Ctx(ctx).
		Where(cols.Group, group).
		Where(cols.Status, consts.StatusEnabled).
		OrderAsc(cols.Sort).
		Scan(&configs)

	if err != nil {
		return nil, gerror.Wrapf(err, "查询配置分组失败：%s", group)
	}

	if len(configs) == 0 {
		return nil, gerror.NewCodef(gcode.CodeNotFound, "配置分组不存在：%s", group)
	}

	result := make(map[string]any, len(configs))
	for _, cfg := range configs {
		value := cfg.Value
		if value == "" {
			value = cfg.DefaultValue
		}
		result[cfg.Key] = types.Convert(value, cfg.Type)
	}

	return result, nil
}

// initGroupConfig 初始化配置分组（懒加载）
func initGroupConfig(ctx context.Context, group string, template any) error {
	g.Log().Infof(ctx, "[Config] 配置分组 [%s] 不存在，开始自动初始化...", group)

	items, err := cfg.ExtractDefaultConfigItemsFromStruct(ctx, template)
	if err != nil {
		return gerror.Wrapf(err, "提取默认配置失败：%s", group)
	}

	if len(items) == 0 {
		return gerror.Newf("没有可初始化的默认配置：%s", group)
	}

	cols := dao.SysConfig.Columns()
	err = dao.SysConfig.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, item := range items {
			count, err := dao.SysConfig.Ctx(ctx).TX(tx).
				Where(cols.Group, group).
				Where(cols.Key, item.Key).
				Count()
			if err != nil {
				return gerror.Wrapf(err, "检查默认配置是否存在失败：%s.%s", group, item.Key)
			}
			if count > 0 {
				continue
			}

			_, err = dao.SysConfig.Ctx(ctx).TX(tx).Data(g.Map{
				cols.Id:           guid.S(),
				cols.Group:        group,
				cols.Key:          item.Key,
				cols.Name:         item.Key,
				cols.Type:         item.Type,
				cols.Value:        item.DefaultValue,
				cols.DefaultValue: item.DefaultValue,
				cols.Status:       consts.StatusEnabled,
				cols.IsDefault:    true,
				cols.Sort:         0,
				cols.Desc:         "系统自动创建的默认配置",
			}).Insert()
			if err != nil {
				return gerror.Wrapf(err, "创建默认配置失败：%s.%s", group, item.Key)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	g.Log().Infof(ctx, "[Config] 配置分组 [%s] 初始化成功 (%d项)", group, len(items))
	return nil
}

// clearGroupCache 清除配置分组的所有缓存
func clearGroupCache(ctx context.Context, group string) {
	// 清除该分组的所有单个key缓存
	cacheKeyPrefix := fmt.Sprintf("config:%s.", group)
	keys, err := cache.Keys(ctx)
	if err == nil {
		for _, key := range keys {
			keyStr := gconv.String(key)
			if len(keyStr) > len(cacheKeyPrefix) && keyStr[:len(cacheKeyPrefix)] == cacheKeyPrefix {
				_, _ = cache.Remove(ctx, key)
			}
		}
	}

	// 清除整个分组的缓存
	groupCacheKey := fmt.Sprintf("config:group:%s", group)
	_, _ = cache.Remove(ctx, groupCacheKey)
}

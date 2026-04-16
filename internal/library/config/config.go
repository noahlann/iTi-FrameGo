package config

import (
	"context"
	"fmt"
	"strings"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/model/entity"
	typconv "iTi-FrameGo/utility/types"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

var (
	cache *gcache.Cache
)

func init() {
	cache = gcache.New()

	event.Subscribe(consts.EventConfigChanged, &event.HandlerConfig{
		Name: "ConfigCacheUpdater",
		Handler: func(ctx context.Context, e *event.Event) error {
			payload, ok := e.Data.(g.Map)
			if !ok {
				return nil
			}
			group := gconv.String(payload["group"])
			if group == "" {
				return nil
			}
			clearGroupCache(ctx, group)
			return nil
		},
	})
}

// Get 获取单个配置值。
func Get[T any](ctx context.Context, group, fieldPath string, def ...T) (T, error) {
	var defaultValue T
	if len(def) > 0 {
		defaultValue = def[0]
	}

	configMap, err := GetMap(ctx, group)
	if err != nil {
		return defaultValue, err
	}

	value, ok := lookupNestedValue(configMap, fieldPath)
	if !ok {
		return defaultValue, nil
	}

	var result T
	if err := gconv.Scan(value, &result); err != nil {
		return defaultValue, gerror.Wrapf(err, "配置转换失败：%s.%s", group, fieldPath)
	}
	return result, nil
}

// GetStruct 获取配置分组并填充到结构体。
func GetStruct[T any](ctx context.Context, group string) (T, error) {
	var result T

	configMap, err := GetMap(ctx, group)
	if err != nil {
		return result, err
	}
	if err := gconv.Scan(configMap, &result); err != nil {
		return result, gerror.Wrapf(err, "配置转换失败：%s", group)
	}
	return result, nil
}

// GetMap 获取指定分组的嵌套配置 Map。
func GetMap(ctx context.Context, group string) (g.Map, error) {
	cacheKey := groupCacheKey(group)
	if cached, err := cache.Get(ctx, cacheKey); err == nil && !cached.IsNil() {
		if converted, ok := cached.Val().(g.Map); ok {
			return converted, nil
		}
	}

	configMap, err := loadGroupMap(ctx, group)
	if err != nil {
		return nil, err
	}
	_ = cache.Set(ctx, cacheKey, configMap, 0)
	return configMap, nil
}

// FileGet 获取文件配置值。
func FileGet[T any](ctx context.Context, pattern string, def ...T) T {
	var defaultValue T
	if len(def) > 0 {
		defaultValue = def[0]
	}

	value := g.Cfg().MustGet(ctx, pattern)
	if value.IsNil() {
		return defaultValue
	}

	var result T
	if err := gconv.Scan(value.Val(), &result); err != nil {
		g.Log().Warningf(ctx, "[Config] 文件配置转换失败: %s, err: %v", pattern, err)
		return defaultValue
	}
	return result
}

// FileGetStruct 获取文件配置并填充到结构体。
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

// FileMustGetStruct 获取文件配置并填充到结构体（失败panic）。
func FileMustGetStruct[T any](ctx context.Context, pattern string) T {
	result, err := FileGetStruct[T](ctx, pattern)
	if err != nil {
		panic(err)
	}
	return result
}

// FileExists 检查文件配置是否存在。
func FileExists(ctx context.Context, pattern string) bool {
	return !g.Cfg().MustGet(ctx, pattern).IsNil()
}

// SyncConfig 同步配置 schema 并清理缓存。
func SyncConfig(ctx context.Context, groups ...string) error {
	targetGroups := groups
	if len(targetGroups) == 0 {
		allSchemas, err := Schemas()
		if err != nil {
			return err
		}
		targetGroups = make([]string, 0, len(allSchemas))
		for _, schema := range allSchemas {
			targetGroups = append(targetGroups, schema.Group)
		}
	}

	for _, group := range targetGroups {
		schema, err := Schema(group)
		if err != nil {
			return err
		}
		if err = ensureGroupSchema(ctx, schema); err != nil {
			return err
		}
		clearGroupCache(ctx, group)
		event.Publish(consts.EventConfigChanged, g.Map{"group": group}, event.WithContext(ctx))
	}
	return nil
}

func loadGroupMap(ctx context.Context, group string) (g.Map, error) {
	schema, err := Schema(group)
	if err != nil {
		return nil, err
	}
	if err = ensureGroupSchema(ctx, schema); err != nil {
		return nil, err
	}

	rows, err := listGroupRows(ctx, group, true)
	if err != nil {
		return nil, err
	}

	flat := make(map[string]any, len(rows)+len(schema.Fields))
	for _, field := range schema.Fields {
		flat[field.FieldPath] = typconv.Convert(field.DefaultValue, field.Type)
	}

	for _, row := range rows {
		raw := row.DefaultValue
		if row.Value != nil {
			raw = *row.Value
		}
		fieldType := row.Type
		if fieldType == "" {
			if field, ok := schema.Field(row.FieldPath); ok {
				fieldType = field.Type
			}
		}
		flat[row.FieldPath] = typconv.Convert(raw, fieldType)
	}
	return buildNestedMap(flat), nil
}

func ensureGroupSchema(ctx context.Context, schema *GroupSchema) error {
	cols := dao.SysConfig.Columns()
	rows, err := listGroupRows(ctx, schema.Group, false)
	if err != nil {
		return gerror.Wrapf(err, "查询配置 schema 失败：%s", schema.Group)
	}

	byPath := make(map[string]*entity.SysConfig, len(rows))
	for i := range rows {
		row := rows[i]
		byPath[row.FieldPath] = row
	}

	return dao.SysConfig.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := migrateLegacyObjectRows(ctx, tx, schema, byPath); err != nil {
			return err
		}

		for idx, field := range schema.Fields {
			if existing, ok := byPath[field.FieldPath]; ok {
				updateData := g.Map{}
				if existing.Type != field.Type {
					updateData[cols.Type] = field.Type
				}
				if strings.TrimSpace(existing.Name) == "" {
					updateData[cols.Name] = field.Name
				}
				if existing.DefaultValue == "" && field.DefaultValue != "" {
					updateData[cols.DefaultValue] = field.DefaultValue
				}
				if existing.Status == 0 {
					updateData[cols.Status] = consts.StatusEnabled
				}
				if len(updateData) == 0 {
					continue
				}
				if _, err := dao.SysConfig.Ctx(ctx).TX(tx).
					Where(cols.Id, existing.Id).
					Data(updateData).
					Update(); err != nil {
					return gerror.Wrapf(err, "更新配置 schema 失败：%s.%s", schema.Group, field.FieldPath)
				}
				continue
			}

			if field.LegacyKey != "" {
				if legacyRow, ok := byPath[field.LegacyKey]; ok {
					updateData := g.Map{
						cols.FieldPath: field.FieldPath,
						cols.Type:      field.Type,
						cols.Status:    consts.StatusEnabled,
					}
					if strings.TrimSpace(legacyRow.Name) == "" {
						updateData[cols.Name] = field.Name
					}
					if legacyRow.DefaultValue == "" && field.DefaultValue != "" {
						updateData[cols.DefaultValue] = field.DefaultValue
					}
					if _, err := dao.SysConfig.Ctx(ctx).TX(tx).
						Where(cols.Id, legacyRow.Id).
						Data(updateData).
						Update(); err != nil {
						return gerror.Wrapf(err, "迁移旧配置字段失败：%s.%s", schema.Group, field.LegacyKey)
					}
					byPath[field.FieldPath] = legacyRow
					delete(byPath, field.LegacyKey)
					continue
				}
			}

			if _, err := dao.SysConfig.Ctx(ctx).TX(tx).Data(g.Map{
				cols.Id:           guid.S(),
				cols.GroupCode:    schema.Group,
				cols.FieldPath:    field.FieldPath,
				cols.Type:         field.Type,
				cols.Name:         field.Name,
				cols.Desc:         "",
				cols.Remark:       "",
				cols.DefaultValue: field.DefaultValue,
				cols.Value:        nil,
				cols.Sort:         idx,
				cols.Status:       consts.StatusEnabled,
				cols.IsSecret:     field.IsSecret,
			}).Insert(); err != nil {
				return gerror.Wrapf(err, "创建配置 schema 失败：%s.%s", schema.Group, field.FieldPath)
			}
		}
		return nil
	})
}

func migrateLegacyObjectRows(ctx context.Context, tx gdb.TX, schema *GroupSchema, byPath map[string]*entity.SysConfig) error {
	cols := dao.SysConfig.Columns()
	for _, row := range byPath {
		prefix := row.FieldPath + "."
		childFields := make([]*FieldSchema, 0)
		for _, field := range schema.Fields {
			if strings.HasPrefix(field.FieldPath, prefix) {
				childFields = append(childFields, field)
			}
		}
		if len(childFields) == 0 {
			continue
		}

		defaultObject, ok, err := decodeJSONObject(row.DefaultValue)
		if err != nil {
			return gerror.Wrapf(err, "解析旧默认配置对象失败：%s.%s", schema.Group, row.FieldPath)
		}
		if !ok {
			continue
		}

		var currentObject map[string]any
		if row.Value != nil {
			currentObject, ok, err = decodeJSONObject(*row.Value)
			if err != nil {
				return gerror.Wrapf(err, "解析旧当前配置对象失败：%s.%s", schema.Group, row.FieldPath)
			}
			if !ok {
				currentObject = nil
			}
		}

		for _, field := range childFields {
			if _, exists := byPath[field.FieldPath]; exists {
				continue
			}

			relativePath := strings.TrimPrefix(field.FieldPath, prefix)
			defaultValue := field.DefaultValue
			if defaultObject != nil {
				if legacyValue, exists := lookupNestedValue(defaultObject, relativePath); exists {
					encoded, err := EncodeValueByType(legacyValue, field.Type)
					if err != nil {
						return err
					}
					if encoded != nil {
						defaultValue = *encoded
					}
				}
			}

			var currentValue any
			if currentObject != nil {
				if legacyValue, exists := lookupNestedValue(currentObject, relativePath); exists {
					encoded, err := EncodeValueByType(legacyValue, field.Type)
					if err != nil {
						return err
					}
					currentValue = encoded
				}
			}

			id := guid.S()
			if _, err := dao.SysConfig.Ctx(ctx).TX(tx).Data(g.Map{
				cols.Id:           id,
				cols.GroupCode:    schema.Group,
				cols.FieldPath:    field.FieldPath,
				cols.Type:         field.Type,
				cols.Name:         field.Name,
				cols.Desc:         "",
				cols.Remark:       "",
				cols.DefaultValue: defaultValue,
				cols.Value:        currentValue,
				cols.Sort:         row.Sort,
				cols.Status:       consts.StatusEnabled,
				cols.IsSecret:     field.IsSecret,
			}).Insert(); err != nil {
				return gerror.Wrapf(err, "拆分旧配置对象失败：%s.%s", schema.Group, field.FieldPath)
			}
			byPath[field.FieldPath] = &entity.SysConfig{
				Id:           id,
				GroupCode:    schema.Group,
				FieldPath:    field.FieldPath,
				Type:         field.Type,
				Name:         field.Name,
				DefaultValue: defaultValue,
				Sort:         row.Sort,
				Status:       consts.StatusEnabled,
				IsSecret:     boolToInt(field.IsSecret),
				Value:        anyToStringPtr(currentValue),
			}
		}

		if row.Status == consts.StatusEnabled {
			if _, err := dao.SysConfig.Ctx(ctx).TX(tx).
				Where(cols.Id, row.Id).
				Data(g.Map{
					cols.Status: consts.StatusDisabled,
				}).
				Update(); err != nil {
				return gerror.Wrapf(err, "停用旧对象配置失败：%s.%s", schema.Group, row.FieldPath)
			}
			row.Status = consts.StatusDisabled
		}
	}
	return nil
}

func decodeJSONObject(raw string) (map[string]any, bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.EqualFold(raw, "null") {
		return map[string]any{}, true, nil
	}

	var result map[string]any
	if err := gconv.Scan(raw, &result); err == nil && result != nil {
		return result, true, nil
	}
	if err := gconv.Scan([]byte(raw), &result); err == nil && result != nil {
		return result, true, nil
	}
	return nil, false, nil
}

func listGroupRows(ctx context.Context, group string, enabledOnly bool) ([]*entity.SysConfig, error) {
	cols := dao.SysConfig.Columns()
	rows := make([]*entity.SysConfig, 0)
	model := dao.SysConfig.Ctx(ctx).
		Fields(strings.Join([]string{
			cols.Id,
			cols.GroupCode,
			cols.FieldPath,
			cols.Type,
			cols.Name,
			cols.Desc,
			cols.Remark,
			cols.DefaultValue,
			cols.Value,
			cols.Sort,
			cols.Status,
			cols.IsSecret,
			cols.CreatedAt,
			cols.CreatedBy,
			cols.UpdatedAt,
			cols.UpdatedBy,
		}, ",")).
		Where(cols.GroupCode, group).
		OrderAsc(cols.Sort).
		OrderAsc(cols.CreatedAt)
	if enabledOnly {
		model = model.Where(cols.Status, consts.StatusEnabled)
	}
	if err := model.Scan(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func groupCacheKey(group string) string {
	return fmt.Sprintf("config:data:%s", group)
}

func clearGroupCache(ctx context.Context, group string) {
	_, _ = cache.Remove(ctx, groupCacheKey(group))
}

func anyToStringPtr(value any) *string {
	switch typed := value.(type) {
	case nil:
		return nil
	case *string:
		return typed
	case string:
		return &typed
	default:
		text := gconv.String(typed)
		return &text
	}
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

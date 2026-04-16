package config

import (
	"context"
	"encoding/json"
	"strings"
	"sync"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	cfgutil "iTi-FrameGo/utility/cfg"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type FieldSchema struct {
	Group        string
	FieldPath    string
	LegacyKey    string
	Type         string
	DefaultValue string
	Name         string
	IsSecret     bool
}

type GroupSchema struct {
	Group    string
	Name     string
	Template any
	Fields   []*FieldSchema

	fieldMap  map[string]*FieldSchema
	legacyMap map[string]*FieldSchema
}

func (g *GroupSchema) Field(path string) (*FieldSchema, bool) {
	field, ok := g.fieldMap[path]
	return field, ok
}

func (g *GroupSchema) LegacyField(key string) (*FieldSchema, bool) {
	field, ok := g.legacyMap[key]
	return field, ok
}

var (
	schemaOnce sync.Once
	schemaErr  error
	schemaMap  map[string]*GroupSchema
)

func Schema(group string) (*GroupSchema, error) {
	initSchemas()
	if schemaErr != nil {
		return nil, schemaErr
	}
	schema, ok := schemaMap[group]
	if !ok {
		return nil, gerror.Newf("unsupported config group: %s", group)
	}
	return schema, nil
}

func Schemas() ([]*GroupSchema, error) {
	initSchemas()
	if schemaErr != nil {
		return nil, schemaErr
	}
	result := make([]*GroupSchema, 0, len(schemaMap))
	for _, group := range consts.ConfigGroups {
		if schema, ok := schemaMap[group]; ok {
			result = append(result, schema)
		}
	}
	return result, nil
}

func initSchemas() {
	schemaOnce.Do(func() {
		schemaMap = make(map[string]*GroupSchema)
		for group, template := range registeredTemplates() {
			schema, err := buildGroupSchema(group, template)
			if err != nil {
				schemaErr = err
				return
			}
			schemaMap[group] = schema
		}
	})
}

func buildGroupSchema(group string, template any) (*GroupSchema, error) {
	items, err := cfgutil.ExtractDefaultConfigItemsFromStruct(context.Background(), template)
	if err != nil {
		return nil, err
	}

	schema := &GroupSchema{
		Group:     group,
		Name:      consts.ConfigGroupNames[group],
		Template:  template,
		Fields:    make([]*FieldSchema, 0, len(items)),
		fieldMap:  make(map[string]*FieldSchema, len(items)),
		legacyMap: make(map[string]*FieldSchema, len(items)),
	}
	for _, item := range items {
		field := &FieldSchema{
			Group:        group,
			FieldPath:    item.Key,
			LegacyKey:    item.LegacyKey,
			Type:         item.Type,
			DefaultValue: item.DefaultValue,
			Name:         fieldDisplayName(item.Key),
			IsSecret:     isSecretField(group, item.Key),
		}
		schema.Fields = append(schema.Fields, field)
		schema.fieldMap[field.FieldPath] = field
		schema.legacyMap[field.LegacyKey] = field
	}
	return schema, nil
}

func fieldDisplayName(path string) string {
	parts := strings.Split(path, ".")
	if len(parts) == 0 {
		return path
	}
	return parts[len(parts)-1]
}

func isSecretField(group, path string) bool {
	_, ok := consts.ConfigMaskDemoField[group+"."+path]
	return ok
}

func registeredTemplates() map[string]any {
	return map[string]any{
		consts.ConfigGroupWechat:  &model.WechatConfig{},
		consts.ConfigGroupNos:     &model.NosConfig{},
		consts.ConfigGroupStorage: &model.StorageConfig{},
		consts.ConfigGroupSms:     &model.SmsConfig{},
		consts.ConfigGroupAuth:    &model.AuthConfig{},
		consts.ConfigGroupBasic:   &model.BasicConfig{},
		consts.ConfigGroupGeo:     &model.GeoConfig{},
		consts.ConfigGroupSmtp:    &model.EmailConfig{},
		consts.ConfigGroupRole:    &model.RoleConfig{},
		consts.ConfigGroupRisk:    &model.RiskConfig{},
		consts.ConfigGroupSocial:  &model.SocialConfig{},
	}
}

func buildNestedMap(flat map[string]any) g.Map {
	result := make(g.Map)
	for path, value := range flat {
		setNestedValue(result, path, value)
	}
	return result
}

func setNestedValue(target map[string]any, path string, value any) {
	parts := strings.Split(path, ".")
	current := target
	for i, part := range parts {
		if i == len(parts)-1 {
			current[part] = value
			return
		}
		next, ok := current[part].(map[string]any)
		if !ok {
			next = make(map[string]any)
			current[part] = next
		}
		current = next
	}
}

func lookupNestedValue(data map[string]any, path string) (any, bool) {
	if data == nil {
		return nil, false
	}
	current := any(data)
	for _, part := range strings.Split(path, ".") {
		next, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = next[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func FlattenInputBySchema(schema *GroupSchema, input map[string]any) (map[string]*string, error) {
	result := make(map[string]*string)
	for _, field := range schema.Fields {
		value, ok := lookupNestedValue(input, field.FieldPath)
		if !ok {
			continue
		}
		encoded, err := EncodeValueByType(value, field.Type)
		if err != nil {
			return nil, gerror.Wrapf(err, "encode config field %s", field.FieldPath)
		}
		result[field.FieldPath] = encoded
	}
	return result, nil
}

func EncodeValueByType(value any, typeName string) (*string, error) {
	if value == nil {
		return nil, nil
	}

	switch typeName {
	case consts.TypeJSONArray, consts.TypeSliceString, consts.TypeSliceInt, consts.TypeSliceInt64:
		if text, ok := value.(string); ok {
			trimmed := strings.TrimSpace(text)
			if trimmed == "" {
				return stringPtr("[]"), nil
			}
			return &trimmed, nil
		}
		data, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		text := string(data)
		return &text, nil
	default:
		text := gconv.String(value)
		return &text, nil
	}
}

func stringPtr(value string) *string {
	return &value
}

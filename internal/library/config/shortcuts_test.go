package config

import (
	"testing"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"

	"github.com/gogf/gf/v2/util/gconv"
)

func TestBuildNestedMap(t *testing.T) {
	nested := buildNestedMap(map[string]any{
		"geetest.enabled":          true,
		"geetest.captchaId":        "cid",
		"defaultBotProvider":       "captcha",
		"scenePolicies":            []any{map[string]any{"scene": "auth_login"}},
		"officialAccount.appId":    "appid",
		"officialAccount.appSecret": "secret",
	})

	geetest, ok := nested["geetest"].(map[string]any)
	if !ok {
		t.Fatalf("expected geetest object, got %T", nested["geetest"])
	}
	if geetest["captchaId"] != "cid" {
		t.Fatalf("unexpected captcha id: %#v", geetest["captchaId"])
	}

	official, ok := nested["officialAccount"].(map[string]any)
	if !ok {
		t.Fatalf("expected officialAccount object, got %T", nested["officialAccount"])
	}
	if official["appId"] != "appid" {
		t.Fatalf("unexpected appId: %#v", official["appId"])
	}
}

func TestFlattenInputBySchema(t *testing.T) {
	schema, err := Schema(consts.ConfigGroupRisk)
	if err != nil {
		t.Fatalf("Schema returned error: %v", err)
	}

	flat, err := FlattenInputBySchema(schema, map[string]any{
		"defaultBotProvider": "captcha",
		"geetest": map[string]any{
			"enabled":   true,
			"captchaId": "cid",
		},
		"scenePolicies": []map[string]any{
			{"scene": "auth_login", "requireBotCheck": true},
		},
	})
	if err != nil {
		t.Fatalf("FlattenInputBySchema returned error: %v", err)
	}

	if got := *flat["defaultBotProvider"]; got != "captcha" {
		t.Fatalf("unexpected defaultBotProvider encoding: %s", got)
	}
	if got := *flat["geetest.enabled"]; got != "true" {
		t.Fatalf("unexpected geetest.enabled encoding: %s", got)
	}
	if got := *flat["scenePolicies"]; got != `[{"requireBotCheck":true,"scene":"auth_login"}]` {
		t.Fatalf("unexpected scenePolicies encoding: %s", got)
	}
}

func TestSchemaUsesNaturalPaths(t *testing.T) {
	wechatSchema, err := Schema(consts.ConfigGroupWechat)
	if err != nil {
		t.Fatalf("Schema returned error: %v", err)
	}

	if _, ok := wechatSchema.Field("officialAccount.appId"); !ok {
		t.Fatalf("expected wechat schema to expose officialAccount.appId")
	}
	if field, ok := wechatSchema.LegacyField("officialAccountAppId"); !ok || field.FieldPath != "officialAccount.appId" {
		t.Fatalf("expected legacy officialAccountAppId to map to officialAccount.appId")
	}

	socialSchema, err := Schema(consts.ConfigGroupSocial)
	if err != nil {
		t.Fatalf("Schema returned error: %v", err)
	}
	field, ok := socialSchema.Field("providers")
	if !ok {
		t.Fatalf("expected social schema to expose providers field")
	}
	if field.Type != consts.TypeJSONArray {
		t.Fatalf("expected providers type %s, got %s", consts.TypeJSONArray, field.Type)
	}
}

func TestNaturalMapCanScanIntoConfigStructs(t *testing.T) {
	var wechat model.WechatConfig
	if err := gconv.Scan(buildNestedMap(map[string]any{
		"officialAccount.appId":     "wx-app",
		"officialAccount.appSecret": "secret",
		"officialAccount.token":     "token",
	}), &wechat); err != nil {
		t.Fatalf("scan wechat config failed: %v", err)
	}
	if wechat.OfficialAccount == nil || wechat.OfficialAccount.OfficialAppID != "wx-app" {
		t.Fatalf("expected officialAccount appId after scan")
	}

	var risk model.RiskConfig
	if err := gconv.Scan(buildNestedMap(map[string]any{
		"defaultBotProvider": "captcha",
		"geetest.enabled":    true,
		"scenePolicies":      []any{map[string]any{"scene": "auth_login", "requireBotCheck": true}},
	}), &risk); err != nil {
		t.Fatalf("scan risk config failed: %v", err)
	}
	if risk.GeeTest == nil || !risk.GeeTest.Enabled {
		t.Fatalf("expected risk geetest enabled after scan")
	}

	var social model.SocialConfig
	if err := gconv.Scan(buildNestedMap(map[string]any{
		"defaultAutoBind": true,
		"passkey.enabled": true,
		"passkey.rpId":    "example.com",
		"providers":       []any{map[string]any{"key": "github", "enabled": true}},
	}), &social); err != nil {
		t.Fatalf("scan social config failed: %v", err)
	}
	if social.Passkey == nil || social.Passkey.RPID != "example.com" {
		t.Fatalf("expected passkey rpId after scan")
	}

	var email model.EmailConfig
	if err := gconv.Scan(buildNestedMap(map[string]any{
		"template": []any{map[string]any{"key": "register", "value": "body"}},
	}), &email); err != nil {
		t.Fatalf("scan email config failed: %v", err)
	}
	if len(email.Template) != 1 || email.Template[0].Key != "register" {
		t.Fatalf("expected email template after scan")
	}
}

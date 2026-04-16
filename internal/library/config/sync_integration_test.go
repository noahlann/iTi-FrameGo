package config

import (
	"context"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
)

func TestSyncConfigIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skip integration sync in short mode")
	}
	if err := SyncConfig(context.Background()); err != nil {
		t.Fatalf("SyncConfig returned error: %v", err)
	}
}

func TestGetStructIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skip integration config reads in short mode")
	}

	ctx := context.Background()
	if err := SyncConfig(ctx); err != nil {
		t.Fatalf("SyncConfig returned error: %v", err)
	}

	risk, err := GetRisk(ctx)
	if err != nil {
		t.Fatalf("GetRisk returned error: %v", err)
	}
	if risk == nil || risk.GeeTest == nil {
		t.Fatalf("expected risk config to contain geetest object")
	}

	social, err := GetSocial(ctx)
	if err != nil {
		t.Fatalf("GetSocial returned error: %v", err)
	}
	if social == nil || social.Passkey == nil {
		t.Fatalf("expected social config to contain passkey object")
	}

	wechat, err := GetWechat(ctx)
	if err != nil {
		t.Fatalf("GetWechat returned error: %v", err)
	}
	if wechat == nil || wechat.OfficialAccount == nil || wechat.OpenPlatform == nil {
		t.Fatalf("expected wechat config to contain nested objects")
	}

	smtp, err := GetSmtp(ctx)
	if err != nil {
		t.Fatalf("GetSmtp returned error: %v", err)
	}
	if smtp == nil || smtp.Host == "" {
		t.Fatalf("expected smtp host to be loaded")
	}
	if smtp.Template == nil {
		t.Fatalf("expected smtp template array to be loaded")
	}
}

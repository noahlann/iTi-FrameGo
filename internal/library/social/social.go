package social

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/model"
	"sync"
)

type CapabilitySet struct {
	ExchangeCode      bool
	FetchProfile      bool
	FetchPhone        bool
	GenerateAuthorize bool
	VerifyCallback    bool
	RefreshToken      bool
	MiniAppSession    bool
}

type LoginInput struct {
	Code         string
	RedirectURI  string
	State        string
	CodeVerifier string
	AppID        string
	Payload      map[string]any
}

type SocialPrincipal struct {
	ProviderKey     string         `json:"providerKey"`
	ProviderType    string         `json:"providerType"`
	AppID           string         `json:"appId"`
	Subject         string         `json:"subject"`
	OpenID          string         `json:"openId,omitempty"`
	UnionID         string         `json:"unionId,omitempty"`
	TenantScopedKey string         `json:"tenantScopedKey,omitempty"`
	Extra           map[string]any `json:"extra,omitempty"`
}

type SocialProfile struct {
	Nickname string         `json:"nickname,omitempty"`
	Avatar   string         `json:"avatar,omitempty"`
	Region   string         `json:"region,omitempty"`
	Language string         `json:"language,omitempty"`
	Raw      map[string]any `json:"raw,omitempty"`
}

type VerifiedClaims struct {
	Phone         string         `json:"phone,omitempty"`
	Email         string         `json:"email,omitempty"`
	PhoneVerified bool           `json:"phoneVerified"`
	EmailVerified bool           `json:"emailVerified"`
	RealName      string         `json:"realName,omitempty"`
	Source        string         `json:"source,omitempty"`
	Extra         map[string]any `json:"extra,omitempty"`
}

type Result struct {
	Principal *SocialPrincipal `json:"principal"`
	Profile   *SocialProfile   `json:"profile,omitempty"`
	Claims    *VerifiedClaims  `json:"claims,omitempty"`
}

type Connector interface {
	Key() string
	Capabilities() CapabilitySet
	Login(ctx context.Context, cfg *model.SocialProviderConfig, in *LoginInput) (*Result, error)
}

var (
	registryMu sync.RWMutex
	registry   = make(map[string]Connector)
)

func Register(connector Connector) {
	if connector == nil {
		return
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[connector.Key()] = connector
}

func Get(key string) Connector {
	registryMu.RLock()
	defer registryMu.RUnlock()
	return registry[key]
}

func Login(ctx context.Context, cfg *model.SocialConfig, providerKey string, in *LoginInput) (*Result, error) {
	connector := Get(providerKey)
	if connector == nil {
		return nil, fmt.Errorf("social connector not found: %s", providerKey)
	}
	providerCfg := findProviderConfig(cfg, providerKey, in.AppID)
	if providerCfg == nil || !providerCfg.Enabled {
		return nil, fmt.Errorf("social provider not configured: %s", providerKey)
	}
	return connector.Login(ctx, providerCfg, in)
}

func findProviderConfig(cfg *model.SocialConfig, key, appID string) *model.SocialProviderConfig {
	if cfg == nil {
		return nil
	}
	for _, provider := range cfg.Providers {
		if provider == nil || provider.Key != key {
			continue
		}
		if appID == "" || provider.AppID == "" || provider.AppID == appID {
			return provider
		}
	}
	return nil
}

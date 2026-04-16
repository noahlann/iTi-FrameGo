package social

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
)

type dingTalkConnector struct{}

func (c *dingTalkConnector) Key() string { return consts.SocialProviderDingTalkOAuth }

func (c *dingTalkConnector) Capabilities() CapabilitySet {
	return CapabilitySet{ExchangeCode: true, FetchProfile: true, GenerateAuthorize: true}
}

func (c *dingTalkConnector) Login(ctx context.Context, cfg *model.SocialProviderConfig, in *LoginInput) (*Result, error) {
	clientID := firstNonEmpty(cfg.ClientID, cfg.AppID)
	clientSecret := firstNonEmpty(cfg.ClientSecret, cfg.AppSecret)
	var tokenResp struct {
		AccessToken string `json:"accessToken"`
		ExpireIn    int    `json:"expireIn"`
	}
	if err := httpPostJSON(ctx, "https://api.dingtalk.com/v1.0/oauth2/userAccessToken", map[string]any{
		"clientId":     clientID,
		"clientSecret": clientSecret,
		"code":         in.Code,
		"grantType":    "authorization_code",
	}, nil, &tokenResp); err != nil {
		return nil, err
	}
	if tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("dingtalk access token missing")
	}
	var meResp struct {
		UnionID   string `json:"unionId"`
		OpenID    string `json:"openId"`
		Nick      string `json:"nick"`
		AvatarURL string `json:"avatarUrl"`
		Mobile    string `json:"mobile"`
	}
	if err := httpGetWithHeadersJSON(ctx, "https://api.dingtalk.com/v1.0/contact/users/me", map[string]string{
		"x-acs-dingtalk-access-token": tokenResp.AccessToken,
	}, &meResp); err != nil {
		return nil, err
	}
	subject := firstNonEmpty(meResp.UnionID, meResp.OpenID)
	result := &Result{
		Principal: &SocialPrincipal{
			ProviderKey:  consts.SocialProviderDingTalkOAuth,
			ProviderType: consts.ProviderTypeOAuth2,
			AppID:        firstNonEmpty(in.AppID, cfg.AppID, cfg.ClientID),
			Subject:      subject,
			OpenID:       meResp.OpenID,
			UnionID:      meResp.UnionID,
		},
		Profile: &SocialProfile{
			Nickname: meResp.Nick,
			Avatar:   meResp.AvatarURL,
			Raw: map[string]any{
				"mobile": meResp.Mobile,
			},
		},
	}
	if meResp.Mobile != "" {
		result.Claims = &VerifiedClaims{
			Phone:         meResp.Mobile,
			PhoneVerified: true,
			Source:        consts.SocialProviderDingTalkOAuth,
		}
	}
	return result, nil
}

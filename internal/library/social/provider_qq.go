package social

import (
	"context"
	"encoding/json"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"strings"
)

type qqConnector struct{}

func (c *qqConnector) Key() string { return consts.SocialProviderQQOAuth }

func (c *qqConnector) Capabilities() CapabilitySet {
	return CapabilitySet{ExchangeCode: true, FetchProfile: true, GenerateAuthorize: true}
}

func (c *qqConnector) Login(ctx context.Context, cfg *model.SocialProviderConfig, in *LoginInput) (*Result, error) {
	appID := firstNonEmpty(in.AppID, cfg.AppID, cfg.ClientID)
	clientID := firstNonEmpty(cfg.ClientID, cfg.AppID)
	clientSecret := firstNonEmpty(cfg.ClientSecret, cfg.AppSecret)
	tokenURL := fmt.Sprintf(
		"https://graph.qq.com/oauth2.0/token?grant_type=authorization_code&client_id=%s&client_secret=%s&code=%s&redirect_uri=%s",
		queryEscape(clientID), queryEscape(clientSecret), queryEscape(in.Code), queryEscape(in.RedirectURI),
	)
	tokenRaw, err := httpGetText(ctx, tokenURL)
	if err != nil {
		return nil, err
	}
	values, err := parseQueryString(tokenRaw)
	if err != nil {
		return nil, err
	}
	accessToken := values.Get("access_token")
	if accessToken == "" {
		return nil, fmt.Errorf("qq access_token missing")
	}

	meRaw, err := httpGetText(ctx, "https://graph.qq.com/oauth2.0/me?access_token="+queryEscape(accessToken))
	if err != nil {
		return nil, err
	}
	openID, err := qqExtractOpenID(meRaw)
	if err != nil {
		return nil, err
	}

	userInfoURL := fmt.Sprintf(
		"https://graph.qq.com/user/get_user_info?access_token=%s&oauth_consumer_key=%s&openid=%s",
		queryEscape(accessToken), queryEscape(clientID), queryEscape(openID),
	)
	var userInfo struct {
		Ret          int    `json:"ret"`
		Msg          string `json:"msg"`
		Nickname     string `json:"nickname"`
		FigureURLQQ2 string `json:"figureurl_qq_2"`
		FigureURL2   string `json:"figureurl_2"`
	}
	if err = httpGetJSON(ctx, userInfoURL, &userInfo); err != nil {
		return nil, err
	}
	if userInfo.Ret != 0 {
		return nil, fmt.Errorf("qq get_user_info failed: %s", userInfo.Msg)
	}
	return &Result{
		Principal: &SocialPrincipal{
			ProviderKey:  consts.SocialProviderQQOAuth,
			ProviderType: consts.ProviderTypeOAuth2,
			AppID:        appID,
			Subject:      openID,
			OpenID:       openID,
		},
		Profile: &SocialProfile{
			Nickname: userInfo.Nickname,
			Avatar:   firstNonEmpty(userInfo.FigureURLQQ2, userInfo.FigureURL2),
			Raw: map[string]any{
				"nickname": userInfo.Nickname,
			},
		},
	}, nil
}

func qqExtractOpenID(raw string) (string, error) {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end < 0 || end <= start {
		return "", fmt.Errorf("qq me response malformed")
	}
	var payload struct {
		OpenID string `json:"openid"`
	}
	if err := json.Unmarshal([]byte(raw[start:end+1]), &payload); err != nil {
		return "", err
	}
	if payload.OpenID == "" {
		return "", fmt.Errorf("qq openid missing")
	}
	return payload.OpenID, nil
}

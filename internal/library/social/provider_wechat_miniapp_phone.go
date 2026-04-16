package social

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
)

type wechatMiniAppPhoneConnector struct{}

func (c *wechatMiniAppPhoneConnector) Key() string { return consts.SocialProviderWechatMiniPhone }

func (c *wechatMiniAppPhoneConnector) Capabilities() CapabilitySet {
	return CapabilitySet{ExchangeCode: true, FetchPhone: true, MiniAppSession: true}
}

func (c *wechatMiniAppPhoneConnector) Login(ctx context.Context, cfg *model.SocialProviderConfig, in *LoginInput) (*Result, error) {
	appID := firstNonEmpty(in.AppID, cfg.AppID, cfg.ClientID)
	appSecret := firstNonEmpty(cfg.AppSecret, cfg.ClientSecret)
	loginCode, _ := stringPayload(in.Payload, "loginCode")
	phoneCode := in.Code
	if alt, ok := stringPayload(in.Payload, "phoneCode"); ok && alt != "" {
		phoneCode = alt
	}
	if loginCode == "" || phoneCode == "" {
		return nil, fmt.Errorf("wechat miniapp loginCode and phoneCode are required")
	}

	sessionURL := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		queryEscape(appID), queryEscape(appSecret), queryEscape(loginCode),
	)
	var sessionResp struct {
		OpenID     string `json:"openid"`
		UnionID    string `json:"unionid"`
		SessionKey string `json:"session_key"`
		ErrCode    int    `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
	}
	if err := httpGetJSON(ctx, sessionURL, &sessionResp); err != nil {
		return nil, err
	}
	if sessionResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat miniapp code2session failed: %s", sessionResp.ErrMsg)
	}

	tokenURL := fmt.Sprintf(
		"https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s",
		queryEscape(appID), queryEscape(appSecret),
	)
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := httpGetJSON(ctx, tokenURL, &tokenResp); err != nil {
		return nil, err
	}
	if tokenResp.ErrCode != 0 || tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("wechat miniapp access token failed: %s", tokenResp.ErrMsg)
	}

	phoneURL := "https://api.weixin.qq.com/wxa/business/getuserphonenumber?access_token=" + queryEscape(tokenResp.AccessToken)
	var phoneResp struct {
		ErrCode   int    `json:"errcode"`
		ErrMsg    string `json:"errmsg"`
		PhoneInfo struct {
			PhoneNumber     string `json:"phoneNumber"`
			PurePhoneNumber string `json:"purePhoneNumber"`
			CountryCode     string `json:"countryCode"`
		} `json:"phone_info"`
	}
	if err := httpPostJSON(ctx, phoneURL, map[string]any{"code": phoneCode}, nil, &phoneResp); err != nil {
		return nil, err
	}
	if phoneResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat miniapp get phone failed: %s", phoneResp.ErrMsg)
	}
	phone := firstNonEmpty(phoneResp.PhoneInfo.PhoneNumber, phoneResp.PhoneInfo.PurePhoneNumber)
	if phone == "" {
		return nil, fmt.Errorf("wechat miniapp phone missing")
	}
	subject := firstNonEmpty(sessionResp.UnionID, sessionResp.OpenID, "phone:"+phone)
	return &Result{
		Principal: &SocialPrincipal{
			ProviderKey:  consts.SocialProviderWechatMiniPhone,
			ProviderType: consts.ProviderTypeMiniApp,
			AppID:        appID,
			Subject:      subject,
			OpenID:       sessionResp.OpenID,
			UnionID:      sessionResp.UnionID,
		},
		Claims: &VerifiedClaims{
			Phone:         phone,
			PhoneVerified: true,
			Source:        consts.SocialProviderWechatMiniPhone,
			Extra: map[string]any{
				"countryCode": phoneResp.PhoneInfo.CountryCode,
			},
		},
	}, nil
}

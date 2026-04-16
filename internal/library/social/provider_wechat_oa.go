package social

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
)

type wechatOAConnector struct{}

func (c *wechatOAConnector) Key() string { return consts.SocialProviderWechatOAuth }

func (c *wechatOAConnector) Capabilities() CapabilitySet {
	return CapabilitySet{ExchangeCode: true, FetchProfile: true, GenerateAuthorize: true}
}

func (c *wechatOAConnector) Login(ctx context.Context, cfg *model.SocialProviderConfig, in *LoginInput) (*Result, error) {
	appID := firstNonEmpty(in.AppID, cfg.AppID, cfg.ClientID)
	appSecret := firstNonEmpty(cfg.AppSecret, cfg.ClientSecret)
	tokenURL := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/oauth2/access_token?appid=%s&secret=%s&code=%s&grant_type=authorization_code",
		queryEscape(appID), queryEscape(appSecret), queryEscape(in.Code),
	)
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		OpenID      string `json:"openid"`
		UnionID     string `json:"unionid"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := httpGetJSON(ctx, tokenURL, &tokenResp); err != nil {
		return nil, err
	}
	if tokenResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat oauth token failed: %s", tokenResp.ErrMsg)
	}
	userInfoURL := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/userinfo?access_token=%s&openid=%s&lang=zh_CN",
		queryEscape(tokenResp.AccessToken), queryEscape(tokenResp.OpenID),
	)
	var profileResp struct {
		OpenID     string `json:"openid"`
		Nickname   string `json:"nickname"`
		HeadImgURL string `json:"headimgurl"`
		Country    string `json:"country"`
		Province   string `json:"province"`
		City       string `json:"city"`
		UnionID    string `json:"unionid"`
		ErrCode    int    `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
	}
	if err := httpGetJSON(ctx, userInfoURL, &profileResp); err != nil {
		return nil, err
	}
	if profileResp.ErrCode != 0 {
		return nil, fmt.Errorf("wechat oauth userinfo failed: %s", profileResp.ErrMsg)
	}
	unionID := firstNonEmpty(profileResp.UnionID, tokenResp.UnionID)
	subject := firstNonEmpty(unionID, tokenResp.OpenID)
	return &Result{
		Principal: &SocialPrincipal{
			ProviderKey:  consts.SocialProviderWechatOAuth,
			ProviderType: consts.ProviderTypeOAuth2,
			AppID:        appID,
			Subject:      subject,
			OpenID:       tokenResp.OpenID,
			UnionID:      unionID,
		},
		Profile: &SocialProfile{
			Nickname: profileResp.Nickname,
			Avatar:   profileResp.HeadImgURL,
			Region:   fmt.Sprintf("%s/%s/%s", profileResp.Country, profileResp.Province, profileResp.City),
			Raw: map[string]any{
				"country":  profileResp.Country,
				"province": profileResp.Province,
				"city":     profileResp.City,
			},
		},
	}, nil
}

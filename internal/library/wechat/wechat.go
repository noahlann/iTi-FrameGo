package wechat

import (
	"context"
	"iTi-FrameGo/internal/library/config"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/silenceper/wechat/v2"
	"github.com/silenceper/wechat/v2/officialaccount"
	offConfig "github.com/silenceper/wechat/v2/officialaccount/config"
	officialOauth "github.com/silenceper/wechat/v2/officialaccount/oauth"
)

// GetOfficialAccount 获取微信公众号实例
func GetOfficialAccount(ctx context.Context) *officialaccount.OfficialAccount {
	cfg, err := config.GetWechat(ctx)
	if err != nil {
		return nil
	}
	if cfg == nil || cfg.OfficialAccount == nil {
		return nil
	}

	wc := wechat.NewWechat()
	return wc.GetOfficialAccount(&offConfig.Config{
		AppID:          cfg.OfficialAccount.OfficialAppID,
		AppSecret:      cfg.OfficialAccount.OfficialAppSecret,
		Token:          cfg.OfficialAccount.OfficialToken,
		EncodingAESKey: cfg.OfficialAccount.OfficialEncodingAESKey,
		Cache:          NewCache(ctx),
	})
}

// GetUserInfo 获取用户信息
func GetUserInfo(ctx context.Context, token officialOauth.ResAccessToken) (info officialOauth.UserInfo, err error) {
	oauth := GetOfficialAccount(ctx).GetOauth()
	info, err = oauth.GetUserInfo(token.AccessToken, token.OpenID, "")
	return
}

// GetOauthURL 获取网页授权地址
func GetOauthURL(ctx context.Context, redirectURI, scope, state string) (location string, err error) {
	oauth := GetOfficialAccount(ctx).GetOauth()
	location, err = oauth.GetRedirectURL(redirectURI, scope, state)
	return
}

// GetUserAccessToken 通过网页授权的code 换取access_token
func GetUserAccessToken(ctx context.Context, code string) (accessToken officialOauth.ResAccessToken, err error) {
	oauth := GetOfficialAccount(ctx).GetOauth()
	accessToken, err = oauth.GetUserAccessToken(code)
	if err != nil {
		return
	}

	if accessToken.ErrCode > 0 {
		err = gerror.Newf("GetUserAccessToken err:%+v", accessToken.ErrMsg)
		return
	}
	return
}

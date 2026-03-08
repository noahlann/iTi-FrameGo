package api

import (
	"context"

	"iTi-FrameGo/api/api/auth"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerAuth) PasswordLogin(ctx context.Context, req *auth.PasswordLoginReq) (res *auth.PasswordLoginRes, err error) {
	res = new(auth.PasswordLoginRes)
	res.TokenModel, err = service.ApiAuth().PasswordLogin(ctx, req.PasswordLoginInp, consts.DefaultUserType)
	return
}
func (c *ControllerAuth) CodeLogin(ctx context.Context, req *auth.CodeLoginReq) (res *auth.CodeLoginRes, err error) {
	res = new(auth.CodeLoginRes)
	res.TokenModel, err = service.ApiAuth().CodeLogin(ctx, req.CodeLoginInp, consts.DefaultUserType)
	return
}
func (c *ControllerAuth) RefreshToken(ctx context.Context, req *auth.RefreshTokenReq) (res *auth.RefreshTokenRes, err error) {
	res = new(auth.RefreshTokenRes)
	res.TokenModel, err = service.ApiAuth().RefreshToken(ctx)
	return
}
func (c *ControllerAuth) Logout(ctx context.Context, req *auth.LogoutReq) (res *auth.LogoutRes, err error) {
	service.ApiAuth().Logout(ctx)
	res = &auth.LogoutRes{}
	return
}

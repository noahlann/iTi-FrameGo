package api

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"iTi-FrameGo/api/api/user"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerUser) Current(ctx context.Context, req *user.CurrentReq) (res *user.CurrentRes, err error) {
	res = new(user.CurrentRes)
	res.FullUserModel, err = token.FullUser(ctx)
	return
}
func (c *ControllerUser) ResetPassword(ctx context.Context, req *user.ResetPasswordReq) (res *user.ResetPasswordRes, err error) {
	newPassword, err := service.SysUser().ResetOrModifyPassword(ctx, req.ResetOrModifyPasswordInp)
	if err != nil {
		return nil, err
	}
	res = &user.ResetPasswordRes{
		NewPassword: newPassword,
	}
	return
}
func (c *ControllerUser) BindPhone(ctx context.Context, req *user.BindPhoneReq) (res *user.BindPhoneRes, err error) {
	err = service.SysUser().BindPhone(ctx, req.PhoneCodeInp)
	if err != nil {
		return nil, err
	}
	res = &user.BindPhoneRes{}
	return
}
func (c *ControllerUser) BindEmail(ctx context.Context, req *user.BindEmailReq) (res *user.BindEmailRes, err error) {
	err = service.SysUser().BindEmail(ctx, req.EmailCodeInp)
	if err != nil {
		return nil, err
	}
	res = &user.BindEmailRes{}
	return
}
func (c *ControllerUser) BindSocial(ctx context.Context, req *user.BindSocialReq) (res *user.BindSocialRes, err error) {
	err = service.SysUser().BindSocial(ctx, req.BindSocialInp)
	if err != nil {
		return nil, err
	}
	res = &user.BindSocialRes{}
	return
}
func (c *ControllerUser) UnbindSocial(ctx context.Context, req *user.UnbindSocialReq) (res *user.UnbindSocialRes, err error) {
	// TODO: Logic 层需要实现 UnbindSocial 方法
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}

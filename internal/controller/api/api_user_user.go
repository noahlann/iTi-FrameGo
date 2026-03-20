package api

import (
	"context"

	"iTi-FrameGo/api/api/user"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerUser) Current(ctx context.Context, req *user.CurrentReq) (res *user.CurrentRes, err error) {
	res = new(user.CurrentRes)
	res.FullUserModel, err = loadCurrentFullUser(ctx)
	return
}

func (c *ControllerUser) Codes(ctx context.Context, req *user.CodesReq) (res *user.CodesRes, err error) {
	fullUser, err := loadCurrentFullUser(ctx)
	if err != nil {
		return nil, err
	}
	codes := make([]string, 0, len(fullUser.Menus))
	codeSet := make(map[string]struct{})
	for _, menuItem := range fullUser.Menus {
		if menuItem == nil || menuItem.AuthCode == "" {
			continue
		}
		if _, ok := codeSet[menuItem.AuthCode]; ok {
			continue
		}
		codeSet[menuItem.AuthCode] = struct{}{}
		codes = append(codes, menuItem.AuthCode)
	}
	res = &user.CodesRes{List: codes}
	return
}

func (c *ControllerUser) ResetPassword(ctx context.Context, req *user.ResetPasswordReq) (res *user.ResetPasswordRes, err error) {
	newPassword, err := service.SysUser().ResetOrModifyPassword(ctx, &req.ResetOrModifyPasswordInp)
	if err != nil {
		return nil, err
	}
	res = &user.ResetPasswordRes{NewPassword: newPassword}
	return
}

func (c *ControllerUser) BindPhone(ctx context.Context, req *user.BindPhoneReq) (res *user.BindPhoneRes, err error) {
	err = service.SysUser().BindPhone(ctx, &req.PhoneCodeInp)
	if err != nil {
		return nil, err
	}
	res = &user.BindPhoneRes{}
	return
}

func (c *ControllerUser) BindEmail(ctx context.Context, req *user.BindEmailReq) (res *user.BindEmailRes, err error) {
	err = service.SysUser().BindEmail(ctx, &req.EmailCodeInp)
	if err != nil {
		return nil, err
	}
	res = &user.BindEmailRes{}
	return
}

func (c *ControllerUser) BindSocial(ctx context.Context, req *user.BindSocialReq) (res *user.BindSocialRes, err error) {
	err = service.SysUser().BindSocial(ctx, &req.BindSocialInp)
	if err != nil {
		return nil, err
	}
	res = &user.BindSocialRes{}
	return
}

func (c *ControllerUser) UnbindSocial(ctx context.Context, req *user.UnbindSocialReq) (res *user.UnbindSocialRes, err error) {
	err = service.SysUser().UnbindSocial(ctx, &req.UnbindSocialInp)
	if err != nil {
		return nil, err
	}
	res = &user.UnbindSocialRes{}
	return
}

func loadCurrentFullUser(ctx context.Context) (*model.FullUserModel, error) {
	fullUser, err := token.FullUser(ctx)
	if err != nil {
		return nil, err
	}
	if fullUser != nil && len(fullUser.Menus) > 0 {
		return fullUser, nil
	}
	return service.SysUser().GetFullUser(ctx, token.UserId(ctx), model.FullUserOption{WithAttributes: true})
}

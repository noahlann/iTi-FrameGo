package api

import (
	"context"

	"iTi-FrameGo/api/api/auth"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerAuth) PasswordLogin(ctx context.Context, req *auth.PasswordLoginReq) (res *auth.PasswordLoginRes, err error) {
	res = new(auth.PasswordLoginRes)
	res.AuthFlowResult, err = service.ApiAuth().PasswordLogin(ctx, req.PasswordLoginInp, req.PasswordLoginInp.UserType)
	return
}

func (c *ControllerAuth) CodeLogin(ctx context.Context, req *auth.CodeLoginReq) (res *auth.CodeLoginRes, err error) {
	res = new(auth.CodeLoginRes)
	res.AuthFlowResult, err = service.ApiAuth().CodeLogin(ctx, req.CodeLoginInp, req.CodeLoginInp.UserType)
	return
}

func (c *ControllerAuth) Register(ctx context.Context, req *auth.RegisterReq) (res *auth.RegisterRes, err error) {
	res = new(auth.RegisterRes)
	res.AuthFlowResult, err = service.ApiAuth().Register(ctx, req.RegisterInp, req.RegisterInp.UserType)
	return
}

func (c *ControllerAuth) RefreshToken(ctx context.Context, req *auth.RefreshTokenReq) (res *auth.RefreshTokenRes, err error) {
	res = new(auth.RefreshTokenRes)
	res.TokenModel, err = service.ApiAuth().RefreshToken(ctx, req.RefreshTokenInp, req.RefreshTokenInp.UserType)
	return
}

func (c *ControllerAuth) Logout(ctx context.Context, req *auth.LogoutReq) (res *auth.LogoutRes, err error) {
	service.ApiAuth().Logout(ctx)
	res = &auth.LogoutRes{}
	return
}
func (c *ControllerAuth) SendLink(ctx context.Context, req *auth.SendLinkReq) (res *auth.SendLinkRes, err error) {
	res = new(auth.SendLinkRes)
	res.AuthFlowResult, err = service.ApiAuth().SendLink(ctx, req.SendLinkInp)
	return
}
func (c *ControllerAuth) ActivateEmail(ctx context.Context, req *auth.ActivateEmailReq) (res *auth.ActivateEmailRes, err error) {
	res = new(auth.ActivateEmailRes)
	res.AuthFlowResult, err = service.ApiAuth().ActivateEmail(ctx, req.ActivateEmailInp)
	return
}
func (c *ControllerAuth) ForgotPassword(ctx context.Context, req *auth.ForgotPasswordReq) (res *auth.ForgotPasswordRes, err error) {
	res = new(auth.ForgotPasswordRes)
	res.AuthFlowResult, err = service.ApiAuth().ForgotPassword(ctx, req.ForgotPasswordInp)
	return
}
func (c *ControllerAuth) ResetPassword(ctx context.Context, req *auth.ResetPasswordReq) (res *auth.ResetPasswordRes, err error) {
	res = new(auth.ResetPasswordRes)
	res.AuthFlowResult, err = service.ApiAuth().ResetPassword(ctx, req.ResetPasswordInp)
	return
}
func (c *ControllerAuth) SocialLogin(ctx context.Context, req *auth.SocialLoginReq) (res *auth.SocialLoginRes, err error) {
	res = new(auth.SocialLoginRes)
	res.AuthFlowResult, err = service.ApiAuth().SocialLogin(ctx, req.SocialLoginInp, req.SocialLoginInp.UserType)
	return
}
func (c *ControllerAuth) MFAVerify(ctx context.Context, req *auth.MFAVerifyReq) (res *auth.MFAVerifyRes, err error) {
	res = new(auth.MFAVerifyRes)
	res.AuthFlowResult, err = service.ApiAuth().MFAVerify(ctx, req.MFAVerifyInp, req.MFAVerifyInp.UserType)
	return
}
func (c *ControllerAuth) MFAChallengeSendCode(ctx context.Context, req *auth.MFAChallengeSendCodeReq) (res *auth.MFAChallengeSendCodeRes, err error) {
	if err = service.ApiAuth().MFAChallengeSendCode(ctx, req.MFAChallengeSendCodeInp, req.MFAChallengeSendCodeInp.UserType); err != nil {
		return nil, err
	}
	return &auth.MFAChallengeSendCodeRes{}, nil
}
func (c *ControllerAuth) PasskeyLoginOptions(ctx context.Context, req *auth.PasskeyLoginOptionsReq) (res *auth.PasskeyLoginOptionsRes, err error) {
	res = new(auth.PasskeyLoginOptionsRes)
	res.BeginLoginResult, err = service.ApiAuth().PasskeyLoginOptions(ctx, req.PasskeyLoginOptionsInp, req.PasskeyLoginOptionsInp.UserType)
	return
}
func (c *ControllerAuth) PasskeyLoginVerify(ctx context.Context, req *auth.PasskeyLoginVerifyReq) (res *auth.PasskeyLoginVerifyRes, err error) {
	res = new(auth.PasskeyLoginVerifyRes)
	res.AuthFlowResult, err = service.ApiAuth().PasskeyLoginVerify(ctx, req.PasskeyLoginVerifyInp, req.PasskeyLoginVerifyInp.UserType)
	return
}
func (c *ControllerAuth) MFAPasskeyOptions(ctx context.Context, req *auth.MFAPasskeyOptionsReq) (res *auth.MFAPasskeyOptionsRes, err error) {
	res = new(auth.MFAPasskeyOptionsRes)
	res.BeginLoginResult, err = service.ApiAuth().MFAPasskeyOptions(ctx, req.ChallengeToken, req.UserType)
	return
}
func (c *ControllerAuth) AccountClosureCancel(ctx context.Context, req *auth.AccountClosureCancelReq) (res *auth.AccountClosureCancelRes, err error) {
	res = new(auth.AccountClosureCancelRes)
	res.AuthFlowResult, err = service.ApiAuth().AccountClosureCancel(ctx, req.AccountClosureCancelInp, req.AccountClosureCancelInp.UserType)
	return
}
func (c *ControllerAuth) SocialLoginStart(ctx context.Context, req *auth.SocialLoginStartReq) (res *auth.SocialLoginStartRes, err error) {
	res = new(auth.SocialLoginStartRes)
	res.SocialLoginStartModel, err = service.ApiAuth().SocialLoginStart(ctx, req.SocialLoginStartInp)
	return
}

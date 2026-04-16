// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"iTi-FrameGo/internal/library/passkey"
	"iTi-FrameGo/internal/model/model/authdto"
)

type (
	IApiAuth interface {
		PasswordLogin(ctx context.Context, in *authdto.PasswordLoginInp, userType string) (res *authdto.AuthFlowResult, err error)
		CodeLogin(ctx context.Context, in *authdto.CodeLoginInp, userType string) (res *authdto.AuthFlowResult, err error)
		Register(ctx context.Context, in *authdto.RegisterInp, userType string) (res *authdto.AuthFlowResult, err error)
		RefreshToken(ctx context.Context, in *authdto.RefreshTokenInp, userType string) (res *authdto.TokenModel, err error)
		Logout(ctx context.Context)
		SendLink(ctx context.Context, in *authdto.SendLinkInp) (*authdto.AuthFlowResult, error)
		ActivateEmail(ctx context.Context, in *authdto.ActivateEmailInp) (*authdto.AuthFlowResult, error)
		ForgotPassword(ctx context.Context, in *authdto.ForgotPasswordInp) (*authdto.AuthFlowResult, error)
		ResetPassword(ctx context.Context, in *authdto.ResetPasswordInp) (*authdto.AuthFlowResult, error)
		SocialLogin(ctx context.Context, in *authdto.SocialLoginInp, userType string) (*authdto.AuthFlowResult, error)
		SocialLoginStart(ctx context.Context, in *authdto.SocialLoginStartInp) (*authdto.SocialLoginStartModel, error)
		MFAChallengeSendCode(ctx context.Context, in *authdto.MFAChallengeSendCodeInp, userType string) error
		MFAVerify(ctx context.Context, in *authdto.MFAVerifyInp, userType string) (*authdto.AuthFlowResult, error)
		MFAPasskeyOptions(ctx context.Context, challengeToken string, userType string) (*passkey.BeginLoginResult, error)
		AccountClosureCancel(ctx context.Context, in *authdto.AccountClosureCancelInp, userType string) (*authdto.AuthFlowResult, error)
		PasskeyLoginOptions(ctx context.Context, in *authdto.PasskeyLoginOptionsInp, userType string) (*passkey.BeginLoginResult, error)
		PasskeyLoginVerify(ctx context.Context, in *authdto.PasskeyLoginVerifyInp, userType string) (*authdto.AuthFlowResult, error)
	}
)

var (
	localApiAuth IApiAuth
)

func ApiAuth() IApiAuth {
	if localApiAuth == nil {
		panic("implement not found for interface IApiAuth, forgot register?")
	}
	return localApiAuth
}

func RegisterApiAuth(i IApiAuth) {
	localApiAuth = i
}

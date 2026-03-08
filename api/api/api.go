// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package api

import (
	"context"

	"iTi-FrameGo/api/api/auth"
	"iTi-FrameGo/api/api/common"
	"iTi-FrameGo/api/api/user"
)

type IApiAuth interface {
	PasswordLogin(ctx context.Context, req *auth.PasswordLoginReq) (res *auth.PasswordLoginRes, err error)
	CodeLogin(ctx context.Context, req *auth.CodeLoginReq) (res *auth.CodeLoginRes, err error)
	RefreshToken(ctx context.Context, req *auth.RefreshTokenReq) (res *auth.RefreshTokenRes, err error)
	Logout(ctx context.Context, req *auth.LogoutReq) (res *auth.LogoutRes, err error)
}

type IApiCommon interface {
	FilePreview(ctx context.Context, req *common.FilePreviewReq) (res *common.FilePreviewRes, err error)
	FileDownload(ctx context.Context, req *common.FileDownloadReq) (res *common.FileDownloadRes, err error)
	FileThumbnail(ctx context.Context, req *common.FileThumbnailReq) (res *common.FileThumbnailRes, err error)
	SendSmsCode(ctx context.Context, req *common.SendSmsCodeReq) (res *common.SendSmsCodeRes, err error)
}

type IApiUser interface {
	Current(ctx context.Context, req *user.CurrentReq) (res *user.CurrentRes, err error)
	ResetPassword(ctx context.Context, req *user.ResetPasswordReq) (res *user.ResetPasswordRes, err error)
	BindPhone(ctx context.Context, req *user.BindPhoneReq) (res *user.BindPhoneRes, err error)
	BindEmail(ctx context.Context, req *user.BindEmailReq) (res *user.BindEmailRes, err error)
	BindSocial(ctx context.Context, req *user.BindSocialReq) (res *user.BindSocialRes, err error)
	UnbindSocial(ctx context.Context, req *user.UnbindSocialReq) (res *user.UnbindSocialRes, err error)
}

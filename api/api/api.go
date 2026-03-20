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
	Register(ctx context.Context, req *auth.RegisterReq) (res *auth.RegisterRes, err error)
	RefreshToken(ctx context.Context, req *auth.RefreshTokenReq) (res *auth.RefreshTokenRes, err error)
	Logout(ctx context.Context, req *auth.LogoutReq) (res *auth.LogoutRes, err error)
}

type IApiCommon interface {
	ObjectUpload(ctx context.Context, req *common.ObjectUploadReq) (res *common.ObjectUploadRes, err error)
	ObjectOverwrite(ctx context.Context, req *common.ObjectOverwriteReq) (res *common.ObjectOverwriteRes, err error)
	MultipartInitiate(ctx context.Context, req *common.MultipartInitiateReq) (res *common.MultipartInitiateRes, err error)
	MultipartUploadPart(ctx context.Context, req *common.MultipartUploadPartReq) (res *common.MultipartUploadPartRes, err error)
	MultipartProgress(ctx context.Context, req *common.MultipartProgressReq) (res *common.MultipartProgressRes, err error)
	MultipartComplete(ctx context.Context, req *common.MultipartCompleteReq) (res *common.MultipartCompleteRes, err error)
	MultipartAbort(ctx context.Context, req *common.MultipartAbortReq) (res *common.MultipartAbortRes, err error)
	ObjectPreview(ctx context.Context, req *common.ObjectPreviewReq) (res *common.ObjectPreviewRes, err error)
	ObjectDownload(ctx context.Context, req *common.ObjectDownloadReq) (res *common.ObjectDownloadRes, err error)
	ObjectThumbnail(ctx context.Context, req *common.ObjectThumbnailReq) (res *common.ObjectThumbnailRes, err error)
	ObjectURL(ctx context.Context, req *common.ObjectURLReq) (res *common.ObjectURLRes, err error)
	ShareAccess(ctx context.Context, req *common.ShareAccessReq) (res *common.ShareAccessRes, err error)
	SendSmsCode(ctx context.Context, req *common.SendSmsCodeReq) (res *common.SendSmsCodeRes, err error)
}

type IApiUser interface {
	Current(ctx context.Context, req *user.CurrentReq) (res *user.CurrentRes, err error)
	Codes(ctx context.Context, req *user.CodesReq) (res *user.CodesRes, err error)
	ResetPassword(ctx context.Context, req *user.ResetPasswordReq) (res *user.ResetPasswordRes, err error)
	BindPhone(ctx context.Context, req *user.BindPhoneReq) (res *user.BindPhoneRes, err error)
	BindEmail(ctx context.Context, req *user.BindEmailReq) (res *user.BindEmailRes, err error)
	BindSocial(ctx context.Context, req *user.BindSocialReq) (res *user.BindSocialRes, err error)
	UnbindSocial(ctx context.Context, req *user.UnbindSocialReq) (res *user.UnbindSocialRes, err error)
}

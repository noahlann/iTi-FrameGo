// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"iTi-FrameGo/internal/model/model/authdto"
)

type (
	IApiAuth interface {
		PasswordLogin(ctx context.Context, in *authdto.PasswordLoginInp, userType string) (res *authdto.TokenModel, err error)
		CodeLogin(ctx context.Context, in *authdto.CodeLoginInp, userType string) (res *authdto.TokenModel, err error)
		Register(ctx context.Context, in *authdto.RegisterInp, userType string) (res any, err error)
		RefreshToken(ctx context.Context, in *authdto.RefreshTokenInp, userType string) (res *authdto.TokenModel, err error)
		Logout(ctx context.Context)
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

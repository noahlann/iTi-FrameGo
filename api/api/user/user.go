package user

import (
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/model/apidto"

	"github.com/gogf/gf/v2/frame/g"
)

type CurrentReq struct {
	g.Meta `path:"/" tags:"API-User" method:"get" summary:"获取当前登录用户信息"`
}

type CurrentRes struct {
	g.Meta `mime:"application/json"`
	*model.FullUserModel
}

type ResetPasswordReq struct {
	g.Meta `path:"/{id}/reset-password" tags:"API-User" method:"post" summary:"修改或重置用户密码"`
	*apidto.ResetOrModifyPasswordInp
}

type ResetPasswordRes struct {
	g.Meta      `mime:"application/json"`
	NewPassword string `json:"newPassword" dc:"新密码"`
}

type BindPhoneReq struct {
	g.Meta `path:"/{id}/bind-phone" tags:"API-User" method:"post" summary:"绑定手机号码"`
	*apidto.PhoneCodeInp
}

type BindPhoneRes struct {
	g.Meta `mime:"application/json"`
}

type BindEmailReq struct {
	g.Meta `path:"/{id}/bind-email" tags:"API-User" method:"post" summary:"绑定邮箱"`
	*apidto.EmailCodeInp
}

type BindEmailRes struct {
	g.Meta `mime:"application/json"`
}

type BindSocialReq struct {
	g.Meta `path:"/{id}/bind-social" tags:"API-User" method:"post" summary:"绑定社交账号"`
	*apidto.BindSocialInp
}

type BindSocialRes struct {
	g.Meta `mime:"application/json"`
}

type UnbindSocialReq struct {
	g.Meta `path:"/{id}/unbind-social" tags:"API-User" method:"delete" summary:"解绑社交账号"`
	*apidto.UnbindSocialInp
}

type UnbindSocialRes struct {
	g.Meta `mime:"application/json"`
}

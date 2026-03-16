package auth

import (
	"iTi-FrameGo/internal/model/model/authdto"

	"github.com/gogf/gf/v2/frame/g"
)

type PasswordLoginReq struct {
	g.Meta `path:"/login-password" tags:"Auth" method:"post" summary:"密码登录"`
	*authdto.PasswordLoginInp
}

type PasswordLoginRes struct {
	g.Meta `mime:"application/json"`
	*authdto.TokenModel
}

type CodeLoginReq struct {
	g.Meta `path:"/login-code" tags:"Auth" method:"post" summary:"验证码登录"`
	*authdto.CodeLoginInp
}

type CodeLoginRes struct {
	g.Meta `mime:"application/json"`
	*authdto.TokenModel
}

type RegisterReq struct {
	g.Meta `path:"/register" tags:"Auth" method:"post" summary:"用户注册"`
	*authdto.RegisterInp
}

type RegisterRes struct {
	g.Meta `mime:"application/json"`
	*authdto.TokenModel
}

type RefreshTokenReq struct {
	g.Meta `path:"/refresh" tags:"Auth" method:"post" summary:"刷新Token"`
	*authdto.RefreshTokenInp
}

type RefreshTokenRes struct {
	g.Meta `mime:"application/json"`
	*authdto.TokenModel
}

type LogoutReq struct {
	g.Meta `path:"/logout" tags:"Auth" method:"post" summary:"退出登录"`
}

type LogoutRes struct {
	g.Meta `mime:"application/json"`
}

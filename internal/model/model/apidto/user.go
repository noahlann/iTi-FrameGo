package apidto

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gutil"
)

// 重置密码输入参数
type ResetOrModifyPasswordInp struct {
	Id          string  `json:"id" p:"id" dc:"用户ID"`
	NewPassword *string `json:"newPassword" dc:"新密码，不填则自动生成新密码（重置密码）"`
	OldPassword *string `json:"oldPassword" dc:"旧密码"`
	Phone       *string `json:"phone" dc:"手机号码"`
	Email       *string `json:"email" dc:"邮箱"`
	Code        *string `json:"code" dc:"验证码"`
}

func (in *ResetOrModifyPasswordInp) Filter(ctx context.Context) (err error) {
	// 旧密码和验证码必须填写一个，优先级：验证码 > 旧密码

	if gutil.IsEmpty(in.OldPassword) && gutil.IsEmpty(in.Code) {
		err = gerror.NewCode(gcode.CodeInvalidParameter)
		return
	}
	// 当code存在时，必须传递手机号码或邮箱
	if !gutil.IsEmpty(in.Code) && gutil.IsEmpty(in.Phone) && gutil.IsEmpty(in.Email) {
		err = gerror.NewCode(gcode.CodeInvalidParameter)
		return
	}
	return
}

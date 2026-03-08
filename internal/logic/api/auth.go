package api

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/authdto"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/crypto"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/guid"
)

type sApiAuth struct{}

func NewApiAuth() *sApiAuth {
	return &sApiAuth{}
}

func init() {
	service.RegisterApiAuth(NewApiAuth())
}

func (s *sApiAuth) PasswordLogin(ctx context.Context, in *authdto.PasswordLoginInp, userType string) (res *authdto.TokenModel, err error) {
	var (
		uCols = dao.SysUser.Columns()
		user  *entity.SysUser
	)
	defer func() {
		if user == nil {
			return
		}
		var subject string
		if in.Email != "" {
			subject = in.Email
		} else if in.Phone != "" {
			subject = in.Phone
		} else if in.Username != "" {
			subject = in.Username
		}
		service.SysLoginLog().Push(ctx, &systemdto.LoginLogPushInp{
			UserId:   user.Id,
			Subject:  subject,
			Response: res,
			Err:      err})
	}()

	m := dao.SysUser.Ctx(ctx)
	if in.Username != "" {
		m = m.Where(uCols.Username, in.Username)
	} else if in.Phone != "" {
		m = m.Where(uCols.Phone, in.Phone)
	} else if in.Email != "" {
		m = m.Where(uCols.Email, in.Email)
	}
	if err = m.Scan(&user); err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
		return
	}

	byRegister := false
	if user == nil {
		var cfg *model.AuthConfig
		var err2 error
		cfg, err2 = config.GetAuth(ctx)
		if err2 != nil {
			err = err2
			return
		}
		if !cfg.LoginAutoRegister {
			err = gerror.NewCode(consts.ErrUserNotFound)
			return
		}
		user, err = s.registerByPassword(ctx, &authdto.RegisterInp{
			Username: in.Username,
			Phone:    in.Phone,
			Email:    in.Email,
			Password: in.Password,
			Device:   in.Device,
		}, userType)
		if err != nil {
			return
		}
		byRegister = true
	}

	if !byRegister {
		// CheckPassword
		pass, err2 := crypto.VerifyPassword(in.Password, user.Password)
		if err2 != nil {
			err = gerror.WrapCode(consts.ErrUserDescryptErr, err2)
			return
		}
		if !pass {
			err = gerror.NewCode(consts.ErrUserPasswordErr)
			return
		}
	}

	return s.handleLogin(ctx, user, userType, in.Device)
}

func (s *sApiAuth) CodeLogin(ctx context.Context, in *authdto.CodeLoginInp, userType string) (res *authdto.TokenModel, err error) {
	var (
		uCols = dao.SysUser.Columns()
		user  *entity.SysUser
	)
	defer func() {
		if user == nil {
			return
		}
		var subject string
		if in.Email != "" {
			subject = in.Email
		} else if in.Phone != "" {
			subject = in.Phone
		}
		service.SysLoginLog().Push(ctx, &systemdto.LoginLogPushInp{
			UserId:   user.Id,
			Subject:  subject,
			Response: res,
			Err:      err})
	}()
	m := dao.SysUser.Ctx(ctx)
	// 验证码验证
	if in.Phone != "" {
		m = m.Where(uCols.Phone, in.Phone)
		if err = service.SysSms().VerifyCode(ctx, &commondto.VerifySmsCodeInp{
			Event: consts.SmsTemplateLogin,
			Phone: in.Phone,
			Code:  in.Code,
		}); err != nil {
			return
		}
	} else if in.Email != "" {
		m = m.Where(uCols.Email, in.Email)
		if err = service.SysEms().VerifyCode(ctx, &commondto.VerifyEmsCodeInp{
			Event: consts.SmsTemplateLogin,
			Email: in.Email,
			Code:  in.Code}); err != nil {
			return
		}
	}
	if err = m.Scan(&user); err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
		return
	}

	if user == nil {
		// 自动注册
		var cfg *model.AuthConfig
		var err2 error
		cfg, err2 = config.GetAuth(ctx)
		if err2 != nil {
			err = err2
			return
		}
		if !cfg.LoginAutoRegister {
			err = gerror.NewCode(consts.ErrUserNotFound)
			return
		}
		user, err = s.registerByCode(ctx, &authdto.RegisterInp{
			Phone:  in.Phone,
			Email:  in.Email,
			Code:   in.Code,
			Device: in.Device,
		}, userType, true)
		if err != nil {
			return
		}
	}
	return s.handleLogin(ctx, user, userType, in.Device)
}

func (s *sApiAuth) handleLogin(ctx context.Context, user *entity.SysUser, userType, device string) (res *authdto.TokenModel, err error) {
	// 判断账号状态
	if user.Status != consts.StatusEnabled {
		err = gerror.NewCode(consts.ErrUserDisabled)
		return
	}

	plugin := token.GetPlugin(userType)
	if plugin == nil {
		err = gerror.New("Token插件未初始化")
		return
	}

	mgr := plugin.GetManager()
	tk, err := mgr.Login(user.Id, device)
	if err != nil {
		return nil, err
	}
	// 获取完整用户信息并缓存
	sess, err := mgr.GetSessionByToken(tk)
	if err != nil {
		return nil, err
	}
	fullUser, err := service.SysUser().GetFullUser(ctx, user)
	if err != nil {
		return nil, err
	}
	sess.Set(consts.TokenCacheUserKey, fullUser)

	cfg := token.GetConfig(userType)
	res = &authdto.TokenModel{
		SaTokenModel: &authdto.SaTokenModel{
			Token:     tk,
			TokenName: cfg.TokenName,
			AutoRenew: cfg.AutoRenew,
			ExpiresIn: cfg.Timeout,
			UserType:  userType,
			Device:    device,
		},
	}
	return
}

// 注册
func (s *sApiAuth) Register(ctx context.Context, in *authdto.RegisterInp, userType string) (res any, err error) {
	var user *entity.SysUser
	if in.Password != "" {
		user, err = s.registerByPassword(ctx, in, userType)
	} else if in.Code != "" {
		user, err = s.registerByCode(ctx, in, userType, false)
	}
	if err != nil {
		return
	}
	// 注册成功自动登录
	cfg, err := config.GetAuth(ctx)
	if err != nil {
		return nil, err
	}
	if cfg.RegisterAutoLogin {
		return s.handleLogin(ctx, user, userType, in.Device)
	}
	return
}

// 验证码注册
func (s *sApiAuth) registerByCode(ctx context.Context, in *authdto.RegisterInp, userType string, skipCheck bool) (user *entity.SysUser, err error) {
	var (
		mod  = dao.SysUser.Ctx(ctx)
		cols = dao.SysUser.Columns()
	)
	if in.Phone != "" {
		mod = mod.Where(cols.Phone, in.Phone)
	} else if in.Email != "" {
		mod = mod.Where(cols.Email, in.Email)
	}
	exists, err := mod.Exist()
	if err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
		return
	}
	if exists {
		err = gerror.NewCode(consts.ErrUserExists)
		return
	}
	// 验证码
	if !skipCheck {
		if in.Phone != "" {
			if err = service.SysSms().VerifyCode(ctx, &commondto.VerifySmsCodeInp{
				Event: consts.SmsTemplateLogin,
				Phone: in.Phone,
				Code:  in.Code,
			}); err != nil {
				return
			}
		} else if in.Email != "" {
			if err = service.SysEms().VerifyCode(ctx, &commondto.VerifyEmsCodeInp{
				Event: consts.EmsTemplateLogin,
				Email: in.Email,
				Code:  in.Code,
			}); err != nil {
				return
			}
		}
	}
	return s.newUserByRegister(ctx, in, userType)
}

// 密码注册
func (s *sApiAuth) registerByPassword(ctx context.Context, in *authdto.RegisterInp, userType string) (user *entity.SysUser, err error) {
	var (
		mod  = dao.SysUser.Ctx(ctx)
		cols = dao.SysUser.Columns()
	)
	if in.Username != "" {
		mod = mod.Where(cols.Username, in.Username)
	} else if in.Phone != "" {
		mod = mod.Where(cols.Phone, in.Phone)
	} else if in.Email != "" {
		mod = mod.Where(cols.Email, in.Email)
	}
	exists, err := mod.Exist()
	if err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
		return
	}
	if exists {
		err = gerror.NewCode(consts.ErrUserExists)
		return
	}
	return s.newUserByRegister(ctx, in, userType)
}

// 新建用户（注册）
func (s *sApiAuth) newUserByRegister(ctx context.Context, in *authdto.RegisterInp, userType string) (user *entity.SysUser, err error) {
	user = &entity.SysUser{
		Id:       guid.S(),
		Username: in.Username,
		Phone:    in.Phone,
		Email:    in.Email,
		Password: in.Password,
		Realname: "",
		Avatar:   "",
		Gender:   string(consts.GenderSecure),
		Status:   consts.StatusEnabled,
		Desc:     "自动注册",
		Type:     userType,
		Remark:   ""}

	// 设置密码
	if user.Password == "" {
		// 使用默认密码
		cfg, err := config.GetAuth(ctx)
		if err != nil {
			return nil, err
		}
		user.Password, _ = crypto.HashPassword(cfg.DefaultPassword)
	} else {
		user.Password, _ = crypto.HashPassword(in.Password)
	}
	// TODO 默认角色、部门、岗位
	_, err = dao.SysUser.Ctx(ctx).Data(user).OmitEmptyData().Insert()
	return
}

func (s *sApiAuth) RefreshToken(ctx context.Context) (res *authdto.TokenModel, err error) {
	return
}

func (s *sApiAuth) Logout(ctx context.Context) {
	saCtx := token.GetSaContext(ctx)
	if saCtx == nil {
		glog.Debugf(ctx, "Token上下文未初始化，跳过")
		return
	}

	mgr := saCtx.GetManager()
	tk := saCtx.GetTokenValue()
	identity, err := mgr.GetLoginID(tk)
	if err != nil {
		glog.Debugf(ctx, "当前无效登录，跳过。err:%+v", err)
		return
	}
	tkInfo, err := mgr.GetTokenInfo(tk)
	if err != nil {
		glog.Debugf(ctx, "当前无效Token，跳过。err:%+v", err)
		return
	}
	if err := mgr.Logout(identity, tkInfo.Device); err != nil {
		glog.Debugf(ctx, "登出失败，跳过。err:%+v", err)
		return
	}
}

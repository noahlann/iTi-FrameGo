package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/ems"
	"iTi-FrameGo/internal/library/iplocation"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/useragent"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/os/gview"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysEms struct{}

func NewSysEms() *sSysEms {
	return &sSysEms{}
}

func init() {
	service.RegisterSysEms(NewSysEms())
}

// Send 发送邮件
func (s *sSysEms) Send(ctx context.Context, in *commondto.SendEmsInp) (err error) {
	cols := dao.SysEmsLog.Columns()
	var models *entity.SysEmsLog
	if err = dao.SysEmsLog.Ctx(ctx).
		Where(cols.Event, in.Event).
		Where(cols.Email, in.Email).
		OrderDesc(cols.CreatedAt).
		Scan(&models); err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("邮件记录"), err)
		return
	}

	smtpConfig, err := config.GetSmtp(ctx)
	if err != nil {
		err = errs.Wrap(ierrs.GenericConfigurationError("邮件配置"), err)
		return
	}

	in.Template, err = s.GetTemplate(ctx, in.Event, smtpConfig)
	if err != nil {
		return
	}

	if err = s.AllowSend(ctx, models, smtpConfig); err != nil {
		return
	}

	if consts.IsCodeEmsTemplate(in.Event) && in.Code == "" {
		in.Code = grand.Digits(4)
	}

	view, err := s.newView(ctx, in, smtpConfig)
	if err != nil {
		return
	}

	if in.TplData == nil {
		in.TplData = make(g.Map)
	}

	switch in.Event {
	case consts.EmsTemplateText:
		if in.Content == "" {
			err = errs.New(ierrs.GenericParameterRequired("富文本邮件内容"))
			return
		}
		in.TplData["content"] = in.Content
	}

	if in.Content, err = view.Parse(ctx, in.Template, in.TplData); err != nil {
		err = errs.Wrap(ierrs.GenericOperationFailed("邮件模板渲染"), err)
		return
	}

	subject, ok := consts.EmsSubjectMap[in.Event]
	if !ok {
		subject = consts.EmsSubjectMap[consts.EmsTemplateText]
	}

	err = ems.Send(smtpConfig, in.Email, subject, in.Content)
	if err != nil {
		err = errs.Wrap(ierrs.GenericOperationFailed("邮件发送"), err)
		return
	}

	logEntity := &entity.SysEmsLog{
		Id:      guid.S(),
		Event:   in.Event,
		Email:   in.Email,
		Code:    in.Code,
		Content: in.Content,
		Times:   0,
		Ip:      iplocation.GetClientIp(ghttp.RequestFromCtx(ctx)),
		Status:  consts.CodeStatusNotUsed,
	}
	err = service.SysEmsLog().CreateOrEdit(ctx, logEntity)
	return
}

func (s *sSysEms) newView(ctx context.Context, in *commondto.SendEmsInp, cfg *model.EmailConfig) (view *gview.View, err error) {
	view = gview.New()
	err = view.SetConfig(gview.Config{
		Delimiters: g.Cfg().MustGet(ctx, "viewer.delimiters").Strings(),
	})
	if err != nil {
		err = errs.Wrap(ierrs.GenericOperationFailed("邮件模板视图初始化"), err)
		return
	}

	// 富文本为自定义内容，可能不需要变量
	if in.Event == consts.EmsTemplateText {
		return
	}

	var (
		username string
		request  = ghttp.RequestFromCtx(ctx)
		ip       = iplocation.GetClientIp(request)
	)
	user, err := token.FullUser(ctx)
	if err != nil {
		return
	}

	loc, err := iplocation.GetLocation(ctx, ip)
	if err != nil {
		return
	}

	if loc == nil {
		loc = new(iplocation.IpLocationData)
	}

	cityLabel, err := iplocation.ParseRegion(ctx, loc.ProvinceCode, loc.CityCode, 0)
	if err != nil {
		return
	}

	basic, err := config.GetBasic(ctx)
	if err != nil {
		err = errs.Wrap(ierrs.GenericConfigurationError("邮件配置"), err)
		return
	}

	if basic == nil {
		basic = &model.BasicConfig{
			CloseText:  "",
			Copyright:  "",
			IcpCode:    "",
			Logo:       "",
			Name:       "iTiFrame-Go",
			Domain:     "https://noahlan.cn",
			WsAddr:     "",
			SystemOpen: true,
		}
	}

	if user != nil {
		username = user.Username
	}

	// 公共变量
	view.Assigns(gview.Params{
		"code":      in.Code,                                           // 验证码
		"expires":   cfg.CodeExpire / 60,                               // 验证码有效期(分钟)
		"username":  username,                                          // 发送者用户名
		"name":      basic.Name,                                        // 网站名称
		"logo":      basic.Logo,                                        // 网站logo
		"domain":    basic.Domain,                                      // 网站域名
		"github":    "https://github.com/northlann/iTiFrame-Go",        // github
		"os":        useragent.GetOs(request.Header.Get("User-Agent")), // 发送者操作系统
		"ip":        gstr.HideStr(ip, 30, `*`),                         // 发送者IP
		"cityLabel": cityLabel,                                         // IP归属地
	})

	// // 重置密码
	// if in.Event == consts.EmsTemplateResetPwd {
	// 	var (
	// 		passwordResetLink string
	// 		resetToken        = guid.S()
	// 	)
	// 	if user != nil {
	// 		_, err = dao.SysUser.Ctx(ctx).
	// 			WherePri(user.Id).
	// 			Data(g.Map{dao.SysUser.Columns().PasswordResetToken: resetToken}).Update()
	// 		if err != nil {
	// 			return
	// 		}
	// 		passwordResetLink = fmt.Sprintf("%s/sys/user/passwordReset?token=%s", basic.Domain, resetToken)
	// 	}
	// 	view.Assign("passwordResetLink", passwordResetLink)
	// }
	return
}

// GetTemplate 获取指定邮件模板
func (s *sSysEms) GetTemplate(ctx context.Context, template string, smtpConfig *model.EmailConfig) (val string, err error) {
	if template == "" {
		err = errs.New(ierrs.GenericParameterRequired("模板"))
		return
	}
	if smtpConfig == nil {
		smtpConfig, err = config.GetSmtp(ctx)
		if err != nil {
			err = errs.Wrap(ierrs.GenericConfigurationError("邮件配置"), err)
			return
		}
	}

	if len(smtpConfig.Template) == 0 {
		err = errs.New(ierrs.ErrSysEmsTemplatesEmpty)
		return
	}

	for _, v := range smtpConfig.Template {
		if v.Key == template {
			return v.Value, nil
		}
	}
	err = errs.New(ierrs.ErrSysEmsTemplateNotFound, template)
	return
}

// AllowSend 是否允许发送
func (s *sSysEms) AllowSend(ctx context.Context, models *entity.SysEmsLog, cfg *model.EmailConfig) (err error) {
	if models == nil {
		return
	}

	// 富文本事件不限制
	if models.Event == consts.EmsTemplateText {
		return
	}

	if cfg == nil {
		cfg, err = config.GetSmtp(ctx)
		if err != nil {
			err = errs.Wrap(ierrs.GenericConfigurationError("邮件配置"), err)
			return
		}
	}

	if gtime.Now().Before(models.CreatedAt.Add(time.Second * time.Duration(cfg.MinInterval))) {
		err = errs.New(ierrs.ErrSysEmsSendTooFrequent)
		return
	}

	if cfg.MaxIpLimit > 0 {
		count, err := s.NowDayIpSendCount(ctx, models.Event)
		if err != nil {
			return errs.WrapIfNoCode(ierrs.GenericQueryFailed("邮件记录"), err)
		}

		if count >= cfg.MaxIpLimit {
			err = errs.New(ierrs.ErrSysEmsSendDailyLimit)
			return errs.WrapIfNoCode(ierrs.GenericQueryFailed("邮件记录"), err)
		}
	}
	return
}

// NowDayIpSendCount 当天IP累计发送次数
func (s *sSysEms) NowDayIpSendCount(ctx context.Context, event string) (count int, err error) {
	cols := dao.SysEmsLog.Columns()
	count, err = dao.SysEmsLog.Ctx(ctx).
		Where(cols.Ip, iplocation.GetClientIp(ghttp.RequestFromCtx(ctx))).
		Where(cols.Event, event).
		WhereGTE(cols.CreatedAt, gtime.Now().Format("Y-m-d")).
		Count()
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("邮件记录"), err)
	}
	return
}

// VerifyCode 校验验证码
func (s *sSysEms) VerifyCode(ctx context.Context, in *commondto.VerifyEmsCodeInp) (err error) {
	cols := dao.SysEmsLog.Columns()
	if in.Event == "" {
		err = errs.New(ierrs.GenericParameterRequired("事件"))
		return
	}
	if in.Email == "" {
		err = errs.New(ierrs.GenericParameterRequired("邮箱"))
		return
	}

	if in.Event == consts.EmsTemplateResetPwd || in.Event == consts.EmsTemplateText {
		err = errs.New(ierrs.ErrSysEmsEventVerifyUnnecessary, in.Event)
		return
	}

	smtpConfig, err := config.GetSmtp(ctx)
	if err != nil {
		err = errs.Wrap(ierrs.GenericConfigurationError("邮件配置"), err)
		return
	}

	var models *entity.SysEmsLog
	if err = dao.SysEmsLog.Ctx(ctx).
		Where(cols.Event, in.Event).
		Where(cols.Email, in.Email).
		OrderDesc(cols.CreatedAt).
		Scan(&models); err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("邮件记录"), err)
		return
	}

	if models == nil {
		err = errs.New(ierrs.ErrSysEmsCodeInvalid)
		return
	}

	if models.Times >= 10 {
		err = errs.New(ierrs.ErrSysEmsCodeRetryLimit)
		return
	}

	if in.Event != consts.EmsTemplateCode {
		if models.Status == consts.CodeStatusUsed {
			err = errs.New(ierrs.ErrSysEmsCodeUsed)
			return
		}
	}

	if gtime.Now().After(models.CreatedAt.Add(time.Second * time.Duration(smtpConfig.CodeExpire))) {
		err = errs.New(ierrs.ErrSysEmsCodeExpired)
		return
	}

	if models.Code != in.Code {
		_, _ = dao.SysEmsLog.Ctx(ctx).WherePri(models.Id).Increment(cols.Times, 1)
		err = errs.New(ierrs.ErrSysEmsCodeMismatch)
		return
	}

	_, err = dao.SysEmsLog.Ctx(ctx).WherePri(models.Id).Data(g.Map{
		cols.Times:     models.Times + 1,
		cols.Status:    consts.CodeStatusUsed,
		cols.UpdatedAt: gtime.Now(),
	}).Update()
	if err != nil {
		err = errs.Wrap(ierrs.GenericUpdateFailed("邮件记录"), err)
	}
	return
}

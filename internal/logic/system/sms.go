package system

import (
	"context"
	"time"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/iplocation"
	"iTi-FrameGo/internal/library/sms"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
)

type sSysSms struct{}

func NewSysSms() *sSysSms {
	return &sSysSms{}
}

func init() {
	service.RegisterSysSms(NewSysSms())
}

func (s *sSysSms) SendSms(ctx context.Context, in *commondto.SendSmsInp) (data *entity.SysSmsLog, err error) {
	cols := dao.SysSmsLog.Columns()
	if in.Event == "" {
		err = gerror.New("事件不能为空")
		return
	}
	if in.Phone == "" {
		err = gerror.New("手机号不能为空")
		return
	}
	if in.Content == nil && in.Code == "" {
		err = gerror.New("内容参数或验证码不能为空")
		return
	}

	var models *entity.SysSmsLog
	if err = dao.SysSmsLog.Ctx(ctx).
		Where(cols.Event, in.Event).
		Where(cols.Phone, in.Phone).
		OrderDesc(cols.CreatedAt).
		Scan(&models); err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
		return
	}

	// 获取短信配置
	cfg, err := config.GetSms(ctx)
	if err != nil {
		return nil, err
	}

	// 是否允许再次发送
	if err = s.AllowSend(ctx, models, cfg); err != nil {
		return
	}

	// 获取模板
	if in.Template, err = s.GetTemplate(ctx, in.Event, cfg); err != nil {
		return
	}

	if err = sms.New(cfg.SmsDrive).SendSms(ctx, in); err != nil {
		err = gerror.WrapCode(consts.ErrCommonSendSmsErr, err)
		return
	}
	content, _ := gjson.EncodeString(in.Content)

	// 记录日志
	data = &entity.SysSmsLog{
		Event:   in.Event,
		Phone:   in.Phone,
		Code:    in.Code,
		Content: content,
		Ip:      iplocation.GetClientIp(ghttp.RequestFromCtx(ctx)),
		Status:  consts.CodeStatusNotUsed,
	}
	err = service.SysSmsLog().CreateOrEdit(ctx, data)
	return
}

func (s *sSysSms) SendCode(ctx context.Context, in *commondto.SendSmsInp) (data *entity.SysSmsLog, err error) {
	// 获取短信配置
	cfg, err := config.GetSms(ctx)
	if err != nil {
		return nil, err
	}

	if in.Expire == 0 {
		in.Expire = cfg.SmsCodeExpire / 60 // 分钟
	}
	// 填充验证码
	if in.Code == "" {
		in.Code = grand.Digits(cfg.SmsCodeLength)
	}
	return s.SendSms(ctx, in)
}

// AllowSend 是否允许发送
func (s *sSysSms) AllowSend(ctx context.Context, models *entity.SysSmsLog, cfg *model.SmsConfig) (err error) {
	if models == nil {
		return
	}

	if cfg == nil {
		cfg, err = config.GetSms(ctx)
		if err != nil {
			return err
		}
	}

	if cfg.SmsMinInterval > 0 && gtime.Now().Before(models.CreatedAt.Add(time.Second*time.Duration(cfg.SmsMinInterval))) {
		err = gerror.New("发送频繁，请稍后再试！")
		return
	}

	if cfg.SmsMaxIpLimit > 0 {
		count, err := s.NowDayIpSendCount(ctx, models.Event)
		if err != nil {
			return err
		}

		if count >= cfg.SmsMaxIpLimit {
			err = gerror.New("今天发送短信过多，请次日后再试！")
			return err
		}
	}
	return
}

// NowDayIpSendCount 当天IP累计发送次数
func (s *sSysSms) NowDayIpSendCount(ctx context.Context, event string) (count int, err error) {
	columns := dao.SysSmsLog.Columns()
	if count, err = dao.SysSmsLog.Ctx(ctx).
		Where(columns.Ip, iplocation.GetClientIp(ghttp.RequestFromCtx(ctx))).
		Where(columns.Event, event).
		WhereGTE(columns.CreatedAt, gtime.Now().Format("Y-m-d")).
		Count(); err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
	}
	return
}

// 获取配置中的短信模板
func (s *sSysSms) GetTemplate(ctx context.Context, template string, cfg *model.SmsConfig) (val string, err error) {
	if template == "" {
		err = gerror.New("模板不能为空")
		return
	}
	if cfg == nil {
		cfg, err = config.GetSms(ctx)
		if err != nil {
			return "", err
		}
	}

	switch cfg.SmsDrive {
	case consts.SmsDriveAliYun:
		if len(cfg.AliYunTemplate) == 0 {
			err = gerror.New("阿里云短信模板尚未配置，请先配置")
			return
		}
		for _, v := range cfg.AliYunTemplate {
			if v.Key == template {
				return v.Value, nil
			}
		}
	case consts.SmsDriveTencent:
		if len(cfg.TencentTemplate) == 0 {
			err = gerror.New("腾讯云短信模板尚未配置，请先配置")
			return
		}
		for _, v := range cfg.TencentTemplate {
			if v.Key == template {
				return v.Value, nil
			}
		}
	default:
		err = gerror.Newf("暂不支持短信驱动:%v", cfg.SmsDrive)
		return
	}
	return
}

// VerifyCode 校验验证码
func (s *sSysSms) VerifyCode(ctx context.Context, in *commondto.VerifySmsCodeInp) (err error) {
	if in.Event == "" {
		err = gerror.New("事件不能为空")
		return
	}
	if in.Phone == "" {
		err = gerror.New("手机号不能为空")
		return
	}

	cfg, err := config.GetSms(ctx)
	if err != nil {
		return err
	}

	var models *entity.SysSmsLog
	cols := dao.SysSmsLog.Columns()
	if err = dao.SysSmsLog.Ctx(ctx).
		Where(cols.Event, in.Event).
		Where(cols.Phone, in.Phone).
		OrderDesc(cols.CreatedAt).
		Limit(1).
		Scan(&models); err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
		return
	}

	if models == nil {
		err = gerror.New("请先发送验证码")
		return
	}

	if models.Times >= cfg.SmsMaxIpLimit {
		err = gerror.New("验证码错误次数过多，请重新发送！")
		return
	}

	if in.Event != consts.SmsTemplateCode {
		if models.Status == consts.CodeStatusUsed {
			err = gerror.New("验证码已使用，请重新发送！")
			return
		}
	}

	if gtime.Now().After(models.CreatedAt.Add(time.Second * time.Duration(cfg.SmsCodeExpire))) {
		err = gerror.New("验证码已过期，请重新发送")
		return
	}

	if models.Code != in.Code {
		_, _ = dao.SysSmsLog.Ctx(ctx).WherePri(models.Id).Increment(cols.Times, 1)
		err = gerror.New("验证码错误！")
		return
	}

	if _, err = dao.SysSmsLog.Ctx(ctx).WherePri(models.Id).Data(g.Map{
		cols.Times:     models.Times + 1,
		cols.Status:    consts.CodeStatusUsed,
		cols.UpdatedAt: gtime.Now(),
	}).Update(); err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
	}
	return
}

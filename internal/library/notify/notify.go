package notify

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/config"
	emslib "iTi-FrameGo/internal/library/ems"
	smslib "iTi-FrameGo/internal/library/sms"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/utility/crypto"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

const (
	StatusPending = "pending"
	StatusSent    = "sent"
	StatusFailed  = "failed"
)

type EmailInput struct {
	Scene        string
	Receiver     string
	Subject      string
	Body         string
	TemplateCode string
	Payload      map[string]any
	RequestIP    string
}

type SMSInput struct {
	Scene        string
	Receiver     string
	TemplateCode string
	Code         string
	Payload      map[string]any
	RequestIP    string
}

func SendEmail(ctx context.Context, in *EmailInput) error {
	logEntry := &entity.SysNotifyLog{
		Id:           guid.S(),
		Scene:        in.Scene,
		Channel:      "email",
		TemplateCode: in.TemplateCode,
		Receiver:     in.Receiver,
		ReceiverHash: crypto.Md5ToString(in.Receiver),
		RequestIp:    in.RequestIP,
		Status:       StatusPending,
		CreatedAt:    gtime.Now(),
		UpdatedAt:    gtime.Now(),
		SentAt:       gtime.Now(),
	}
	if payload, err := gjson.EncodeString(in.Payload); err == nil {
		logEntry.PayloadJson = gjson.New(payload)
	}
	if _, err := dao.SysNotifyLog.Ctx(ctx).Data(logEntry).Insert(); err != nil {
		return err
	}

	cfg, err := config.GetSmtp(ctx)
	if err != nil {
		markFailed(ctx, logEntry.Id, err)
		return err
	}
	if err = emslib.Send(cfg, in.Receiver, in.Subject, in.Body); err != nil {
		markFailed(ctx, logEntry.Id, err)
		return err
	}
	_, _ = dao.SysNotifyLog.Ctx(ctx).WherePri(logEntry.Id).Data(dao.SysNotifyLog.Columns().Status, StatusSent).Update()
	return nil
}

func SendSMS(ctx context.Context, in *SMSInput) error {
	logEntry := &entity.SysNotifyLog{
		Id:           guid.S(),
		Scene:        in.Scene,
		Channel:      "sms",
		TemplateCode: in.TemplateCode,
		Receiver:     in.Receiver,
		ReceiverHash: crypto.Md5ToString(in.Receiver),
		RequestIp:    in.RequestIP,
		Status:       StatusPending,
		CreatedAt:    gtime.Now(),
		UpdatedAt:    gtime.Now(),
		SentAt:       gtime.Now(),
	}
	if payload, err := gjson.EncodeString(in.Payload); err == nil {
		logEntry.PayloadJson = gjson.New(payload)
	}
	if _, err := dao.SysNotifyLog.Ctx(ctx).Data(logEntry).Insert(); err != nil {
		return err
	}

	cfg, err := config.GetSms(ctx)
	if err != nil {
		markFailed(ctx, logEntry.Id, err)
		return err
	}
	inp := &commondto.SendSmsInp{
		Event:    in.Scene,
		Phone:    in.Receiver,
		Code:     in.Code,
		Template: in.TemplateCode,
	}
	if in.Payload != nil {
		listMap := gjson.New(in.Payload).Map()
		_ = listMap
	}
	if err = smslib.New(cfg.SmsDrive).SendSms(ctx, inp); err != nil {
		markFailed(ctx, logEntry.Id, err)
		return err
	}
	_, _ = dao.SysNotifyLog.Ctx(ctx).WherePri(logEntry.Id).Data(dao.SysNotifyLog.Columns().Status, StatusSent).Update()
	return nil
}

func markFailed(ctx context.Context, id string, err error) {
	if id == "" || err == nil {
		return
	}
	resp := gjson.New(fmt.Sprintf(`{"error":%q}`, err.Error()))
	_, _ = dao.SysNotifyLog.Ctx(ctx).WherePri(id).Data(map[string]any{
		dao.SysNotifyLog.Columns().Status:       StatusFailed,
		dao.SysNotifyLog.Columns().ResponseJson: resp,
		dao.SysNotifyLog.Columns().UpdatedAt:    gtime.Now(),
	}).Update()
}

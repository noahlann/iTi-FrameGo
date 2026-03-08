package sms

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/model/model/commondto"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi20170525 "github.com/alibabacloud-go/dysmsapi-20170525/v3/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type AliYunDrive struct{}

// SendSms 发送短信
func (d *AliYunDrive) SendSms(ctx context.Context, in *commondto.SendSmsInp) (err error) {
	cfg, err := config.GetSms(ctx)
	if err != nil {
		return err
	}

	client, err := d.CreateClient(tea.String(cfg.AliYunAccessKeyID), tea.String(cfg.AliYunAccessKeySecret))
	if err != nil {
		return err
	}

	sendSmsRequest := &dysmsapi20170525.SendSmsRequest{
		PhoneNumbers: tea.String(in.Phone),
		SignName:     tea.String(cfg.AliYunSign),
		TemplateCode: tea.String(in.Template),
	}
	if in.Code != "" {
		sendSmsRequest.TemplateParam = tea.String(fmt.Sprintf("{\"code\":\"%v\"}", in.Code))
	} else if in.Content != nil {
		content, _ := gjson.EncodeString(in.Content)
		sendSmsRequest.TemplateParam = tea.String(content)
	} else {
		err = gerror.New("验证码或内容参数不能为空")
		return
	}

	return func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		// 复制代码运行请自行打印 API 的返回值
		response, err := client.SendSmsWithOptions(sendSmsRequest, &util.RuntimeOptions{})
		if err != nil {
			return err
		}

		g.Log().Debugf(ctx, "aliyun.sendCode response:%+v", response.GoString())

		return nil
	}()
}

// CreateClient 使用AK&SK初始化账号Client
func (d *AliYunDrive) CreateClient(accessKeyId *string, accessKeySecret *string) (result *dysmsapi20170525.Client, err error) {
	conf := &openapi.Config{
		// 必填，您的 AccessKey ID
		AccessKeyId: accessKeyId,
		// 必填，您的 AccessKey Secret
		AccessKeySecret: accessKeySecret,
	}
	// 访问的域名
	conf.Endpoint = tea.String("dysmsapi.aliyuncs.com")
	return dysmsapi20170525.NewClient(conf)
}

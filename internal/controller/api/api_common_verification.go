package api

import (
	"context"

	"iTi-FrameGo/api/api/common"
	"iTi-FrameGo/internal/consts"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/iplocation"
	"iTi-FrameGo/internal/library/verification"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/net/ghttp"
)

var publicVerificationSendScenes = map[string]struct{}{
	consts.VerificationSceneAuthLogin:          {},
	consts.VerificationSceneAuthRegister:       {},
	consts.VerificationSceneAuthPasswordForgot: {},
}

func (c *ControllerCommon) BotInit(ctx context.Context, req *common.BotInitReq) (res *common.BotInitRes, err error) {
	result, err := verification.StartBot(ctx, req.Scene, iplocation.GetClientIp(ghttp.RequestFromCtx(ctx)))
	if err != nil {
		return nil, err
	}
	return &common.BotInitRes{
		ProviderKey:   result.ProviderKey,
		SessionToken:  result.SessionToken,
		CaptchaID:     result.CaptchaID,
		CaptchaBase64: result.CaptchaBase64,
	}, nil
}
func (c *ControllerCommon) BotVerify(ctx context.Context, req *common.BotVerifyReq) (res *common.BotVerifyRes, err error) {
	if err = verification.VerifyBot(ctx, req.SessionToken, req.Answer); err != nil {
		return nil, err
	}
	return &common.BotVerifyRes{Verified: true}, nil
}

func (c *ControllerCommon) VerificationSmsSendCode(ctx context.Context, req *common.VerificationSmsSendCodeReq) (res *common.VerificationSmsSendCodeRes, err error) {
	if err = ensurePublicVerificationSendAllowed(ctx, req.Scene, req.BotSessionToken); err != nil {
		return nil, err
	}
	if err = verification.SendCode(ctx, &verification.SendProofInput{
		Scene:     req.Scene,
		Channel:   consts.ProofChannelSMS,
		Target:    req.Phone,
		RequestIP: iplocation.GetClientIp(ghttp.RequestFromCtx(ctx)),
	}); err != nil {
		return nil, err
	}
	return &common.VerificationSmsSendCodeRes{
		Sent:    true,
		Channel: consts.ProofChannelSMS,
		Scene:   req.Scene,
	}, nil
}

func (c *ControllerCommon) VerificationEmailSendCode(ctx context.Context, req *common.VerificationEmailSendCodeReq) (res *common.VerificationEmailSendCodeRes, err error) {
	if err = ensurePublicVerificationSendAllowed(ctx, req.Scene, req.BotSessionToken); err != nil {
		return nil, err
	}
	if err = verification.SendCode(ctx, &verification.SendProofInput{
		Scene:     req.Scene,
		Channel:   consts.ProofChannelEmail,
		Target:    req.Email,
		RequestIP: iplocation.GetClientIp(ghttp.RequestFromCtx(ctx)),
	}); err != nil {
		return nil, err
	}
	return &common.VerificationEmailSendCodeRes{
		Sent:    true,
		Channel: consts.ProofChannelEmail,
		Scene:   req.Scene,
	}, nil
}

func ensurePublicVerificationSendAllowed(ctx context.Context, scene, botSessionToken string) error {
	if _, ok := publicVerificationSendScenes[scene]; !ok {
		return errs.New(ierrs.ErrAuthProofInvalid)
	}

	authCfg, err := config.GetAuth(ctx)
	if err != nil {
		return errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	requireBot := false
	if authCfg == nil {
		return nil
	}
	switch scene {
	case consts.VerificationSceneAuthLogin:
		requireBot = authCfg.LoginCaptcha
	case consts.VerificationSceneAuthRegister:
		requireBot = authCfg.RegisterCaptcha
	}
	if !requireBot {
		return nil
	}
	if botSessionToken == "" || !verification.IsVerifiedToken(ctx, botSessionToken, consts.VerificationCategoryBot, scene) {
		return errs.New(ierrs.ErrAuthVerificationRequired)
	}
	return nil
}

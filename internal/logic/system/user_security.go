package system

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/passkey"
	"iTi-FrameGo/internal/library/token"
	totplib "iTi-FrameGo/internal/library/totp"
	"iTi-FrameGo/internal/library/verification"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/apidto"
	utilcrypto "iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/gogf/gf/v2/util/guid"
)

func (s *sSysUser) TotpSetup(ctx context.Context, in *apidto.SecurityTotpSetupInp) (res *apidto.SecurityTotpSetupModel, err error) {
	user := token.GetFullUser(ctx)
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	account := user.Username
	if user.Email != "" {
		account = user.Email
	}
	setup, err := totplib.Generate("iTi-FrameGo", account)
	if err != nil {
		return nil, err
	}
	encrypted := utilcrypto.MustAesECBEncryptToString(setup.Secret, string(consts.RequestEncryptKey))
	var security *entity.SysUserSecurity
	if err = dao.SysUserSecurity.Ctx(ctx).
		Where(dao.SysUserSecurity.Columns().UserId, user.Id).
		Limit(1).
		Scan(&security); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	now := gtime.Now()
	if security == nil {
		security = &entity.SysUserSecurity{
			Id:                  guid.S(),
			UserId:              user.Id,
			TotpSecretEncrypted: encrypted,
			TotpIssuer:          "iTi-FrameGo",
			TotpLabel:           account,
			CreatedAt:           now,
			UpdatedAt:           now,
		}
		_, err = dao.SysUserSecurity.Ctx(ctx).Data(security).Insert()
	} else {
		_, err = dao.SysUserSecurity.Ctx(ctx).WherePri(security.Id).Data(g.Map{
			dao.SysUserSecurity.Columns().TotpSecretEncrypted: encrypted,
			dao.SysUserSecurity.Columns().TotpIssuer:          "iTi-FrameGo",
			dao.SysUserSecurity.Columns().TotpLabel:           account,
			dao.SysUserSecurity.Columns().TotpVerifiedAt:      nil,
			dao.SysUserSecurity.Columns().UpdatedAt:           now,
		}).Update()
	}
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return &apidto.SecurityTotpSetupModel{
		Secret: setup.Secret,
		URL:    setup.URL,
	}, nil
}

func (s *sSysUser) TotpConfirm(ctx context.Context, in *apidto.SecurityTotpConfirmInp) (codes []string, err error) {
	user := token.GetFullUser(ctx)
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	secret, securityID, err := s.loadUserTotpSecret(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	if !totplib.ValidateAt(in.Code, secret, time.Now()) {
		return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
	}
	now := gtime.Now()
	if _, err = dao.SysUserSecurity.Ctx(ctx).WherePri(securityID).Data(g.Map{
		dao.SysUserSecurity.Columns().TotpVerifiedAt: now,
		dao.SysUserSecurity.Columns().UpdatedAt:      now,
	}).Update(); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if _, err = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(g.Map{
		dao.SysUser.Columns().MfaEnabled: 1,
		dao.SysUser.Columns().UpdatedAt:  now,
	}).Update(); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return s.regenerateRecoveryCodesByUser(ctx, user.Id)
}

func (s *sSysUser) TotpDisable(ctx context.Context, in *apidto.SecurityTotpDisableInp) (err error) {
	user := token.GetFullUser(ctx)
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
	}
	if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserDisableTotp); err != nil {
		return err
	}
	now := gtime.Now()
	if _, err = dao.SysUserSecurity.Ctx(ctx).Where(dao.SysUserSecurity.Columns().UserId, user.Id).Data(g.Map{
		dao.SysUserSecurity.Columns().TotpSecretEncrypted: nil,
		dao.SysUserSecurity.Columns().TotpVerifiedAt:      nil,
		dao.SysUserSecurity.Columns().UpdatedAt:           now,
	}).Update(); err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	_, err = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(g.Map{
		dao.SysUser.Columns().MfaEnabled: 0,
		dao.SysUser.Columns().UpdatedAt:  now,
	}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sSysUser) RegenerateRecoveryCodes(ctx context.Context, in *apidto.SecurityRecoveryCodesRegenerateInp) (codes []string, err error) {
	user := token.GetFullUser(ctx)
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserRegenRecovery); err != nil {
		return nil, err
	}
	return s.regenerateRecoveryCodesByUser(ctx, user.Id)
}

func (s *sSysUser) PasskeyRegisterOptions(ctx context.Context, in *apidto.SecurityPasskeyRegisterOptionsInp) (res *apidto.SecurityPasskeyOptionsModel, err error) {
	user := token.GetFullUser(ctx)
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	cfg, err := config.GetSocial(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	rows, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	result, err := passkey.BeginRegistration(ctx, cfg.Passkey, &passkey.BeginRegistrationInput{
		UserID:      user.Id,
		Username:    user.Username,
		DisplayName: firstSecurityNonEmpty(in.DisplayName, user.Realname, user.Username),
		Credentials: passkey.FromEntities(rows),
	})
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthPasskeyNotReady, err)
	}
	return &apidto.SecurityPasskeyOptionsModel{
		SessionID: result.SessionID,
		Options:   result.Options,
	}, nil
}

func (s *sSysUser) PasskeyRegisterVerify(ctx context.Context, in *apidto.SecurityPasskeyRegisterVerifyInp) (err error) {
	user := token.GetFullUser(ctx)
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
	}
	rows, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return err
	}
	if len(rows) >= 5 {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.passkey.limit.reached"))
	}
	cfg, err := config.GetSocial(ctx)
	if err != nil {
		return errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	result, err := passkey.FinishRegistration(ctx, cfg.Passkey, &passkey.FinishRegistrationInput{
		SessionID: in.SessionID,
		Response:  in.Response,
	})
	if err != nil {
		return errs.Wrap(ierrs.ErrAuthPasskeyNotReady, err)
	}
	now := gtime.Now()
	record := &entity.SysUserPasskey{
		Id:               guid.S(),
		UserId:           user.Id,
		CredentialId:     gconv.String(result["credentialId"]),
		PublicKey:        gconv.String(result["publicKey"]),
		AttestationType:  gconv.String(result["attestationType"]),
		Aaguid:           gconv.String(result["aaguid"]),
		SignCount:        gconv.Int64(result["signCount"]),
		DeviceType:       gconv.String(result["deviceType"]),
		BackupEligible:   gconv.Int(gconv.Bool(result["backupEligible"])),
		BackupState:      gconv.Int(gconv.Bool(result["backupState"])),
		UserVerification: gconv.String(result["userVerification"]),
		Status:           1,
		LastUsedAt:       now,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if transports, err := gjson.EncodeString(result["transports"]); err == nil {
		record.TransportsJson = gjson.New(transports)
	}
	_, err = dao.SysUserPasskey.Ctx(ctx).Data(record).Insert()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sSysUser) PasskeyDelete(ctx context.Context, in *apidto.SecurityPasskeyDeleteInp) (err error) {
	user := token.GetFullUser(ctx)
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
	}
	if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserDeletePasskey); err != nil {
		return err
	}
	security, err := s.ensureUserSecurity(ctx, user.Id)
	if err != nil {
		return err
	}
	rows, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return err
	}
	if security.PasswordLoginDisabled == 1 && len(rows) <= 1 {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.passkey.required"))
	}
	_, err = dao.SysUserPasskey.Ctx(ctx).
		Where(dao.SysUserPasskey.Columns().UserId, user.Id).
		Where(dao.SysUserPasskey.Columns().CredentialId, in.CredentialId).
		Delete()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sSysUser) loadUserTotpSecret(ctx context.Context, userID string) (secret string, securityID string, err error) {
	var security *entity.SysUserSecurity
	if err = dao.SysUserSecurity.Ctx(ctx).Where(dao.SysUserSecurity.Columns().UserId, userID).Limit(1).Scan(&security); err != nil {
		return "", "", errs.Wrap(ierrs.ErrDB, err)
	}
	if security == nil || security.TotpSecretEncrypted == "" {
		return "", "", errs.New(ierrs.ErrAuthMFACodeInvalid)
	}
	raw, err := base64.StdEncoding.DecodeString(security.TotpSecretEncrypted)
	if err != nil {
		return "", "", err
	}
	decrypted, err := utilcrypto.AesECBDecrypt(raw, consts.RequestEncryptKey)
	if err != nil {
		return "", "", err
	}
	return string(decrypted), security.Id, nil
}

func (s *sSysUser) verifySecurityChallenge(ctx context.Context, userID, method, code, recoveryCode string) error {
	switch method {
	case consts.VerificationMethodTOTP:
		secret, _, err := s.loadUserTotpSecret(ctx, userID)
		if err != nil {
			return err
		}
		if !totplib.ValidateAt(code, secret, time.Now()) {
			return errs.New(ierrs.ErrAuthMFACodeInvalid)
		}
		return nil
	case consts.VerificationMethodRecoveryCode:
		var items []*entity.SysUserRecoveryCode
		if err := dao.SysUserRecoveryCode.Ctx(ctx).
			Where(dao.SysUserRecoveryCode.Columns().UserId, userID).
			Where(dao.SysUserRecoveryCode.Columns().Status, 1).
			Scan(&items); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		for _, item := range items {
			if item != nil && item.CodeHash == securitySecretHash(recoveryCode) {
				_, err := dao.SysUserRecoveryCode.Ctx(ctx).WherePri(item.Id).Data(g.Map{
					dao.SysUserRecoveryCode.Columns().Status:    2,
					dao.SysUserRecoveryCode.Columns().UsedAt:    gtime.Now(),
					dao.SysUserRecoveryCode.Columns().UpdatedAt: gtime.Now(),
				}).Update()
				return errs.Wrap(ierrs.ErrDB, err)
			}
		}
		return errs.New(ierrs.ErrAuthMFACodeInvalid)
	default:
		return errs.New(ierrs.ErrAuthMFAVerifyRequired)
	}
}

func (s *sSysUser) regenerateRecoveryCodesByUser(ctx context.Context, userID string) ([]string, error) {
	if _, err := dao.SysUserRecoveryCode.Ctx(ctx).Where(dao.SysUserRecoveryCode.Columns().UserId, userID).Delete(); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	now := gtime.Now()
	batchNo := guid.S()
	plainCodes := make([]string, 0, 8)
	rows := make([]*entity.SysUserRecoveryCode, 0, 8)
	for i := 0; i < 8; i++ {
		code := grand.Digits(6)
		plainCodes = append(plainCodes, code)
		rows = append(rows, &entity.SysUserRecoveryCode{
			Id:        guid.S(),
			UserId:    userID,
			BatchNo:   batchNo,
			CodeHash:  securitySecretHash(code),
			CodeMask:  maskRecoveryCode(code),
			Status:    1,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}
	if _, err := dao.SysUserRecoveryCode.Ctx(ctx).Data(rows).Insert(); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return plainCodes, nil
}

func securitySecretHash(secret string) string {
	sum := sha256.Sum256([]byte(secret + string(consts.RequestEncryptKey)))
	return hex.EncodeToString(sum[:])
}

func maskRecoveryCode(code string) string {
	if len(code) <= 4 {
		return "••••" + code
	}
	return "••" + code[len(code)-4:]
}

func (s *sSysUser) loadUserPasskeys(ctx context.Context, userID string) ([]*entity.SysUserPasskey, error) {
	rows := make([]*entity.SysUserPasskey, 0)
	if err := dao.SysUserPasskey.Ctx(ctx).
		Where(dao.SysUserPasskey.Columns().UserId, userID).
		Where(dao.SysUserPasskey.Columns().Status, 1).
		Scan(&rows); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return rows, nil
}

func firstSecurityNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

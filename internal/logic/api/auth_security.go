package api

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/authdto"
	"iTi-FrameGo/utility/errs"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

func (s *sApiAuth) loadUserSecurity(ctx context.Context, userID string) (*entity.SysUserSecurity, error) {
	var security *entity.SysUserSecurity
	if err := dao.SysUserSecurity.Ctx(ctx).
		Where(dao.SysUserSecurity.Columns().UserId, userID).
		Limit(1).
		Scan(&security); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return security, nil
}

func (s *sApiAuth) loadAuthStepUpMethods(ctx context.Context, user *entity.SysUser, security *entity.SysUserSecurity) ([]string, error) {
	methods := make([]string, 0, 5)
	passkeys, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	if len(passkeys) > 0 {
		methods = append(methods, consts.VerificationMethodPasskey)
	}
	if security != nil && security.TotpVerifiedAt != nil {
		methods = append(methods, consts.VerificationMethodTOTP)
	}
	if user.Phone != "" && user.PhoneVerifiedAt != nil {
		methods = append(methods, consts.VerificationMethodSMSCode)
	}
	if user.Email != "" && user.EmailVerifiedAt != nil {
		methods = append(methods, consts.VerificationMethodEmailCode)
	}

	count, err := dao.SysUserRecoveryCode.Ctx(ctx).
		Where(dao.SysUserRecoveryCode.Columns().UserId, user.Id).
		Where(dao.SysUserRecoveryCode.Columns().Status, 1).
		Count()
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if count > 0 {
		methods = append(methods, consts.VerificationMethodRecoveryCode)
	}
	return methods, nil
}

func (s *sApiAuth) isAllowedChallengeMethod(session *entity.SysVerificationSession, method string) bool {
	if session == nil || session.MethodsJson == nil || method == "" {
		return false
	}
	for _, item := range session.MethodsJson.Array() {
		if gconv.String(item) == method {
			return true
		}
	}
	return false
}

func (s *sApiAuth) buildClosureState(security *entity.SysUserSecurity) *authdto.ClosureStateModel {
	if security == nil {
		return nil
	}
	state := &authdto.ClosureStateModel{
		Status:      firstAuthNonEmpty(security.AccountClosureStatus, consts.AccountClosureStatusNone),
		RequestedAt: security.AccountClosureRequestedAt,
		EffectiveAt: security.AccountClosureEffectiveAt,
		CanCancel:   security.AccountClosureStatus == consts.AccountClosureStatusPending,
	}
	if security.AccountClosureStatus == consts.AccountClosureStatusPending && security.AccountClosureEffectiveAt != nil {
		remaining := int(time.Until(security.AccountClosureEffectiveAt.Time).Hours() / 24)
		if remaining < 0 {
			remaining = 0
		}
		state.RemainingDays = remaining
	}
	return state
}

func (s *sApiAuth) cancelAccountClosure(ctx context.Context, userID string) error {
	var security *entity.SysUserSecurity
	if err := dao.SysUserSecurity.Ctx(ctx).
		Where(dao.SysUserSecurity.Columns().UserId, userID).
		Limit(1).
		Scan(&security); err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	if security == nil {
		return nil
	}
	now := gtime.Now()
	_, err := dao.SysUserSecurity.Ctx(ctx).
		WherePri(security.Id).
		Data(g.Map{
			dao.SysUserSecurity.Columns().AccountClosureStatus:      consts.AccountClosureStatusCancelled,
			dao.SysUserSecurity.Columns().AccountClosureCancelledAt: now,
			dao.SysUserSecurity.Columns().UpdatedAt:                 now,
		}).
		Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

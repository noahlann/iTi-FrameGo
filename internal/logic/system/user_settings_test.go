package system

import (
	"testing"

	"iTi-FrameGo/internal/consts"
)

func TestIsAllowedUserOperationScene(t *testing.T) {
	t.Parallel()

	allowed := []string{
		consts.VerificationSceneUserChangeUsername,
		consts.VerificationSceneUserReplacePhone,
		consts.VerificationSceneUserReplaceEmail,
		consts.VerificationSceneUserUnbindPhone,
		consts.VerificationSceneUserUnbindEmail,
		consts.VerificationSceneUserUnbindSocial,
		consts.VerificationSceneUserDisableTotp,
		consts.VerificationSceneUserRegenRecovery,
		consts.VerificationSceneUserDeletePasskey,
		consts.VerificationSceneUserDisablePwd,
		consts.VerificationSceneUserChangePassword,
		consts.VerificationSceneUserRequestClosure,
	}
	for _, scene := range allowed {
		if !isAllowedUserOperationScene(scene) {
			t.Fatalf("expected scene %q to be allowed", scene)
		}
	}

	disallowed := []string{
		"",
		consts.VerificationSceneAuthLogin,
		consts.VerificationSceneAuthRegister,
		consts.VerificationSceneBusinessSensitive,
	}
	for _, scene := range disallowed {
		if isAllowedUserOperationScene(scene) {
			t.Fatalf("expected scene %q to be rejected", scene)
		}
	}
}

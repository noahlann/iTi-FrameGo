package api_test

import (
	"reflect"
	"testing"

	apiroot "iTi-FrameGo/api/api"
	"iTi-FrameGo/api/api/common"
	"iTi-FrameGo/api/api/user"

	"github.com/gogf/gf/v2/util/gmeta"
)

func TestCommonInterfaceRemovesLegacyVerificationMethods(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeOf((*apiroot.IApiCommon)(nil)).Elem()
	if _, ok := typ.MethodByName("SendSmsCode"); ok {
		t.Fatal("expected SendSmsCode to be removed from IApiCommon")
	}
	if _, ok := typ.MethodByName("OperationStart"); ok {
		t.Fatal("expected OperationStart to be removed from IApiCommon")
	}
	if _, ok := typ.MethodByName("OperationVerify"); ok {
		t.Fatal("expected OperationVerify to be removed from IApiCommon")
	}
	if _, ok := typ.MethodByName("VerificationSmsSendCode"); !ok {
		t.Fatal("expected VerificationSmsSendCode to exist on IApiCommon")
	}
	if _, ok := typ.MethodByName("VerificationEmailSendCode"); !ok {
		t.Fatal("expected VerificationEmailSendCode to exist on IApiCommon")
	}
}

func TestUserInterfaceRemovesLegacySelfServiceMethods(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeOf((*apiroot.IApiUser)(nil)).Elem()
	legacy := []string{
		"SettingsPhoneStart",
		"SettingsPhoneConfirm",
		"SettingsPhoneUnbindStart",
		"SettingsPhoneDelete",
		"SettingsEmailStart",
		"SettingsEmailConfirm",
		"SettingsEmailUnbindStart",
		"SettingsEmailDelete",
		"SettingsSocialBindStart",
		"SettingsSocialBindComplete",
		"ResetPassword",
		"BindPhone",
		"BindEmail",
		"BindSocial",
		"UnbindSocial",
		"SecurityBindSocial",
	}
	for _, name := range legacy {
		if _, ok := typ.MethodByName(name); ok {
			t.Fatalf("expected %s to be removed from IApiUser", name)
		}
	}

	current := []string{
		"SettingsPhoneCodeSend",
		"SettingsPhoneUpdate",
		"SettingsEmailCodeSend",
		"SettingsEmailUpdate",
		"SecurityVerificationStart",
		"SecurityVerificationVerify",
		"SecuritySocialStart",
		"SecuritySocialComplete",
		"SecurityUnbindSocial",
	}
	for _, name := range current {
		if _, ok := typ.MethodByName(name); !ok {
			t.Fatalf("expected %s to exist on IApiUser", name)
		}
	}
}

func TestVerificationRoutePaths(t *testing.T) {
	t.Parallel()

	if path := gmeta.Data(common.VerificationSmsSendCodeReq{})["path"]; path != "/verification/sms/send-code" {
		t.Fatalf("unexpected sms verification path: %q", path)
	}
	if path := gmeta.Data(common.VerificationEmailSendCodeReq{})["path"]; path != "/verification/email/send-code" {
		t.Fatalf("unexpected email verification path: %q", path)
	}
	if path := gmeta.Data(user.SecurityVerificationStartReq{})["path"]; path != "/user/security/verification/start" {
		t.Fatalf("unexpected security verification start path: %q", path)
	}
	if path := gmeta.Data(user.SecurityVerificationVerifyReq{})["path"]; path != "/user/security/verification/verify" {
		t.Fatalf("unexpected security verification verify path: %q", path)
	}
	if path := gmeta.Data(user.SecuritySocialStartReq{})["path"]; path != "/user/security/social/start" {
		t.Fatalf("unexpected security social start path: %q", path)
	}
	if path := gmeta.Data(user.SecuritySocialCompleteReq{})["path"]; path != "/user/security/social/complete" {
		t.Fatalf("unexpected security social complete path: %q", path)
	}
}

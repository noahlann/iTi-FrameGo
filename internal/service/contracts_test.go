package service

import (
	"reflect"
	"testing"
)

func TestIApiAuthRemovesLegacySendCode(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeOf((*IApiAuth)(nil)).Elem()
	if _, ok := typ.MethodByName("SendCode"); ok {
		t.Fatal("expected SendCode to be removed from IApiAuth")
	}
}

func TestISysUserRemovesLegacyBindMethods(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeOf((*ISysUser)(nil)).Elem()
	legacy := []string{
		"BindPhone",
		"BindEmail",
		"BindSocial",
		"UnbindSocial",
		"SecurityBindSocial",
		"SecurityUnbindSocial",
	}
	for _, name := range legacy {
		if _, ok := typ.MethodByName(name); ok {
			t.Fatalf("expected %s to be removed from ISysUser", name)
		}
	}

	current := []string{
		"SendPhoneCode",
		"UpdateOwnPhone",
		"SendEmailCode",
		"UpdateOwnEmail",
		"SocialBindStart",
		"SocialBindComplete",
		"SecurityUnbindSocialV2",
	}
	for _, name := range current {
		if _, ok := typ.MethodByName(name); !ok {
			t.Fatalf("expected %s to remain on ISysUser", name)
		}
	}
}

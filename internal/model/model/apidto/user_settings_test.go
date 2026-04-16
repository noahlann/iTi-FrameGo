package apidto

import (
	"context"
	"testing"
)

func TestUserSettingsPhoneUpdateInpFilter(t *testing.T) {
	t.Parallel()

	if err := (&UserSettingsPhoneUpdateInp{
		Action: UserContactActionReplace,
		Phone:  "13800138000",
		Code:   "123456",
	}).Filter(context.Background()); err == nil {
		t.Fatal("expected replace action without operation token to fail")
	}

	if err := (&UserSettingsPhoneUpdateInp{
		Action:         UserContactActionUnbind,
		OperationToken: "verified-token",
	}).Filter(context.Background()); err != nil {
		t.Fatalf("expected unbind action with operation token to pass, got %v", err)
	}
}

func TestUserSettingsEmailCodeSendInpFilter(t *testing.T) {
	t.Parallel()

	if err := (&UserSettingsEmailCodeSendInp{
		Action: UserContactActionReplace,
		Email:  "demo@example.com",
	}).Filter(context.Background()); err == nil {
		t.Fatal("expected replace email code send without operation token to fail")
	}

	if err := (&UserSettingsEmailCodeSendInp{
		Action:         UserContactActionBind,
		Email:          "demo@example.com",
		OperationToken: "",
	}).Filter(context.Background()); err != nil {
		t.Fatalf("expected bind email code send to pass, got %v", err)
	}
}

package authdto

import (
	"context"
	"testing"
)

func TestPasswordLoginFilterRequiresSubject(t *testing.T) {
	t.Parallel()

	in := &PasswordLoginInp{
		Password: "plain-text",
		Device:   "web",
	}
	if err := in.Filter(context.Background()); err == nil {
		t.Fatal("expected password login without subject to fail")
	}
}

func TestCodeLoginFilterRequiresSubject(t *testing.T) {
	t.Parallel()

	in := &CodeLoginInp{
		Code:   "123456",
		Device: "web",
	}
	if err := in.Filter(context.Background()); err == nil {
		t.Fatal("expected code login without subject to fail")
	}
}

func TestRegisterFilterRequiresCredential(t *testing.T) {
	t.Parallel()

	in := &RegisterInp{
		Username: "tester",
	}
	if err := in.Filter(context.Background()); err == nil {
		t.Fatal("expected register without password/code to fail")
	}
}

func TestRegisterFilterRequiresUsernameForPasswordRegister(t *testing.T) {
	t.Parallel()

	in := &RegisterInp{
		Phone:    "13800000000",
		Password: "plain-text",
	}
	if err := in.Filter(context.Background()); err == nil {
		t.Fatal("expected password register without username to fail")
	}
}

func TestResetPasswordFilterRequiresSubjectWhenTicketMissing(t *testing.T) {
	t.Parallel()

	in := &ResetPasswordInp{}
	if err := in.Filter(context.Background()); err == nil {
		t.Fatal("expected reset password without ticket/subject to fail")
	}
}

func TestResetPasswordFilterRequiresCodeWhenTicketMissing(t *testing.T) {
	t.Parallel()

	in := &ResetPasswordInp{
		Phone: "13800000000",
	}
	if err := in.Filter(context.Background()); err == nil {
		t.Fatal("expected reset password without code to fail")
	}
}

func TestExtractRefreshToken(t *testing.T) {
	t.Parallel()

	if got := extractRefreshToken("Bearer refresh-token"); got != "refresh-token" {
		t.Fatalf("unexpected bearer token parse result: %q", got)
	}
	if got := extractRefreshToken(" raw-token "); got != "raw-token" {
		t.Fatalf("unexpected raw token parse result: %q", got)
	}
	if got := extractRefreshToken(""); got != "" {
		t.Fatalf("expected empty token, got %q", got)
	}
}

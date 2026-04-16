package api

import (
	"context"
	"testing"

	"iTi-FrameGo/internal/consts"
	ierrs "iTi-FrameGo/internal/errors"

	"github.com/gogf/gf/v2/errors/gerror"
)

func TestEnsurePublicVerificationSendAllowedRejectsUnsupportedScene(t *testing.T) {
	t.Parallel()

	err := ensurePublicVerificationSendAllowed(context.Background(), consts.VerificationSceneUserReplacePhone, "")
	if err == nil {
		t.Fatal("expected unsupported public verification scene to fail")
	}
	if code := gerror.Code(err); code == nil || code.Code() != ierrs.ErrAuthProofInvalid.Code() {
		t.Fatalf("expected auth proof invalid, got %v", err)
	}
}

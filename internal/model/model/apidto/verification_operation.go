package apidto

import (
	"context"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/os/gtime"
)

type VerificationOperationStartInp struct {
	Scene  string `json:"scene" v:"required"`
	Method string `json:"method" v:"required"`
}

type VerificationOperationStartModel struct {
	ChallengeToken string      `json:"challengeToken"`
	Method         string      `json:"method"`
	MaskedTarget   string      `json:"maskedTarget,omitempty"`
	ExpiresAt      *gtime.Time `json:"expiresAt,omitempty"`
}

type VerificationOperationVerifyInp struct {
	ChallengeToken   string `json:"challengeToken" v:"required"`
	Method           string `json:"method" v:"required"`
	Code             string `json:"code"`
	RecoveryCode     string `json:"recoveryCode"`
	PasskeySessionID string `json:"passkeySessionId"`
	PasskeyResponse  string `json:"passkeyResponse"`
}

func (in *VerificationOperationVerifyInp) Filter(ctx context.Context) error {
	if in.Method == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.code.required"))
	}
	return nil
}

type VerificationOperationVerifyModel struct {
	OperationToken string `json:"operationToken"`
	Method         string `json:"method"`
}

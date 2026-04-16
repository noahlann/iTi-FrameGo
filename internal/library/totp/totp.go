package totp

import (
	"fmt"
	"time"

	otpPkg "github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

type SetupResult struct {
	Secret string
	URL    string
}

func Generate(issuer, accountName string) (*SetupResult, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: accountName,
		Period:      30,
		SecretSize:  20,
		Digits:      otpPkg.DigitsSix,
		Algorithm:   otpPkg.AlgorithmSHA1,
	})
	if err != nil {
		return nil, fmt.Errorf("generate totp key: %w", err)
	}
	return &SetupResult{
		Secret: key.Secret(),
		URL:    key.URL(),
	}, nil
}

func Validate(code, secret string) bool {
	if code == "" || secret == "" {
		return false
	}
	return totp.Validate(code, secret)
}

func ValidateAt(code, secret string, at time.Time) bool {
	if code == "" || secret == "" {
		return false
	}
	ok, err := totp.ValidateCustom(code, secret, at, totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    otpPkg.DigitsSix,
		Algorithm: otpPkg.AlgorithmSHA1,
	})
	return err == nil && ok
}

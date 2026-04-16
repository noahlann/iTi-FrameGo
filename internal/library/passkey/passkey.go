package passkey

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	wa "github.com/go-webauthn/webauthn/webauthn"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/util/guid"
)

var sessionCache = gcache.New()

type StoredCredential struct {
	CredentialID     string
	PublicKey        string
	AttestationType  string
	AAGUID           string
	SignCount        uint32
	Transports       []string
	DeviceType       string
	BackupEligible   bool
	BackupState      bool
	UserVerification string
}

type BeginRegistrationInput struct {
	UserID      string
	Username    string
	DisplayName string
	Credentials []StoredCredential
}

type BeginRegistrationResult struct {
	SessionID string         `json:"sessionId"`
	Options   map[string]any `json:"options"`
}

type FinishRegistrationInput struct {
	SessionID string
	Response  string
}

type BeginLoginInput struct {
	UserID      string
	Username    string
	DisplayName string
	Credentials []StoredCredential
}

type DiscoverableAccount struct {
	UserID      string
	Username    string
	DisplayName string
	Credentials []StoredCredential
}

type DiscoverableResolver func(rawID, userHandle []byte) (*DiscoverableAccount, error)

type BeginLoginResult struct {
	SessionID string         `json:"sessionId"`
	Options   map[string]any `json:"options"`
}

type FinishLoginInput struct {
	SessionID string
	Response  string
}

type sessionState struct {
	UserID      string
	Username    string
	DisplayName string
	SessionData wa.SessionData
	Credentials []StoredCredential
}

type userAccount struct {
	ID          []byte
	Name        string
	DisplayName string
	Credentials []wa.Credential
}

func (u *userAccount) WebAuthnID() []byte {
	return u.ID
}

func (u *userAccount) WebAuthnName() string {
	return u.Name
}

func (u *userAccount) WebAuthnDisplayName() string {
	return u.DisplayName
}

func (u *userAccount) WebAuthnCredentials() []wa.Credential {
	return u.Credentials
}

func BeginRegistration(ctx context.Context, cfg *model.PasskeyConfig, in *BeginRegistrationInput) (*BeginRegistrationResult, error) {
	web, err := newWebAuthn(cfg)
	if err != nil {
		return nil, err
	}
	account, err := newUserAccount(in.UserID, in.Username, in.DisplayName, in.Credentials)
	if err != nil {
		return nil, err
	}
	creation, session, err := web.BeginRegistration(
		account,
		wa.WithExclusions(wa.Credentials(account.Credentials).CredentialDescriptors()),
		wa.WithResidentKeyRequirement(residentKeyRequirement(cfg)),
	)
	if err != nil {
		return nil, err
	}
	options, err := structToMap(creation)
	if err != nil {
		return nil, err
	}
	sessionID := guid.S()
	if err = sessionCache.Set(ctx, cacheKey(sessionID), &sessionState{
		UserID:      in.UserID,
		Username:    in.Username,
		DisplayName: in.DisplayName,
		SessionData: *session,
		Credentials: in.Credentials,
	}, cacheTTL()); err != nil {
		return nil, err
	}
	return &BeginRegistrationResult{
		SessionID: sessionID,
		Options:   options,
	}, nil
}

func FinishRegistration(ctx context.Context, cfg *model.PasskeyConfig, in *FinishRegistrationInput) (map[string]any, error) {
	web, err := newWebAuthn(cfg)
	if err != nil {
		return nil, err
	}
	state, err := loadSession(ctx, in.SessionID)
	if err != nil {
		return nil, err
	}
	account, err := newUserAccount(state.UserID, state.Username, state.DisplayName, state.Credentials)
	if err != nil {
		return nil, err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes([]byte(in.Response))
	if err != nil {
		return nil, err
	}
	credential, err := web.CreateCredential(account, state.SessionData, parsed)
	if err != nil {
		return nil, err
	}
	_, _ = sessionCache.Remove(ctx, cacheKey(in.SessionID))
	return credentialToMap(credential), nil
}

func BeginLogin(ctx context.Context, cfg *model.PasskeyConfig, in *BeginLoginInput) (*BeginLoginResult, error) {
	web, err := newWebAuthn(cfg)
	if err != nil {
		return nil, err
	}
	account, err := newUserAccount(in.UserID, in.Username, in.DisplayName, in.Credentials)
	if err != nil {
		return nil, err
	}
	assertion, session, err := web.BeginLogin(account)
	if err != nil {
		return nil, err
	}
	options, err := structToMap(assertion)
	if err != nil {
		return nil, err
	}
	sessionID := guid.S()
	if err = sessionCache.Set(ctx, cacheKey(sessionID), &sessionState{
		UserID:      in.UserID,
		Username:    in.Username,
		DisplayName: in.DisplayName,
		SessionData: *session,
		Credentials: in.Credentials,
	}, cacheTTL()); err != nil {
		return nil, err
	}
	return &BeginLoginResult{
		SessionID: sessionID,
		Options:   options,
	}, nil
}

func BeginDiscoverableLogin(ctx context.Context, cfg *model.PasskeyConfig) (*BeginLoginResult, error) {
	web, err := newWebAuthn(cfg)
	if err != nil {
		return nil, err
	}
	assertion, session, err := web.BeginDiscoverableLogin()
	if err != nil {
		return nil, err
	}
	options, err := structToMap(assertion)
	if err != nil {
		return nil, err
	}
	sessionID := guid.S()
	if err = sessionCache.Set(ctx, cacheKey(sessionID), &sessionState{
		SessionData: *session,
	}, cacheTTL()); err != nil {
		return nil, err
	}
	return &BeginLoginResult{
		SessionID: sessionID,
		Options:   options,
	}, nil
}

func FinishLogin(ctx context.Context, cfg *model.PasskeyConfig, in *FinishLoginInput) (map[string]any, error) {
	web, err := newWebAuthn(cfg)
	if err != nil {
		return nil, err
	}
	state, err := loadSession(ctx, in.SessionID)
	if err != nil {
		return nil, err
	}
	account, err := newUserAccount(state.UserID, state.Username, state.DisplayName, state.Credentials)
	if err != nil {
		return nil, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes([]byte(in.Response))
	if err != nil {
		return nil, err
	}
	credential, err := web.ValidateLogin(account, state.SessionData, parsed)
	if err != nil {
		return nil, err
	}
	_, _ = sessionCache.Remove(ctx, cacheKey(in.SessionID))
	result := credentialToMap(credential)
	result["userId"] = state.UserID
	return result, nil
}

func FinishDiscoverableLogin(ctx context.Context, cfg *model.PasskeyConfig, in *FinishLoginInput, resolver DiscoverableResolver) (map[string]any, error) {
	web, err := newWebAuthn(cfg)
	if err != nil {
		return nil, err
	}
	state, err := loadSession(ctx, in.SessionID)
	if err != nil {
		return nil, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes([]byte(in.Response))
	if err != nil {
		return nil, err
	}
	accountUser, credential, err := web.ValidatePasskeyLogin(func(rawID, userHandle []byte) (wa.User, error) {
		account, err := resolver(rawID, userHandle)
		if err != nil {
			return nil, err
		}
		if account == nil {
			return nil, fmt.Errorf("discoverable account not found")
		}
		return newUserAccount(account.UserID, account.Username, account.DisplayName, account.Credentials)
	}, state.SessionData, parsed)
	if err != nil {
		return nil, err
	}
	_, _ = sessionCache.Remove(ctx, cacheKey(in.SessionID))
	result := credentialToMap(credential)
	result["userId"] = string(accountUser.WebAuthnID())
	return result, nil
}

func IsDiscoverableSession(ctx context.Context, sessionID string) bool {
	state, err := loadSession(ctx, sessionID)
	if err != nil || state == nil {
		return false
	}
	return len(state.UserID) == 0
}

func newWebAuthn(cfg *model.PasskeyConfig) (*wa.WebAuthn, error) {
	if cfg == nil || !cfg.Enabled {
		return nil, fmt.Errorf("passkey config disabled")
	}
	return wa.New(&wa.Config{
		RPID:          cfg.RPID,
		RPDisplayName: cfg.RPDisplayName,
		RPOrigins:     cfg.RPOrigins,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			UserVerification: userVerificationRequirement(cfg),
		},
	})
}

func newUserAccount(userID, username, displayName string, creds []StoredCredential) (*userAccount, error) {
	result := &userAccount{
		ID:          []byte(userID),
		Name:        username,
		DisplayName: firstNonEmpty(displayName, username),
		Credentials: make([]wa.Credential, 0, len(creds)),
	}
	for _, cred := range creds {
		converted, err := decodeCredential(cred)
		if err != nil {
			return nil, err
		}
		result.Credentials = append(result.Credentials, converted)
	}
	return result, nil
}

func decodeCredential(in StoredCredential) (wa.Credential, error) {
	id, err := base64.RawURLEncoding.DecodeString(in.CredentialID)
	if err != nil {
		return wa.Credential{}, err
	}
	publicKey, err := base64.RawURLEncoding.DecodeString(in.PublicKey)
	if err != nil {
		return wa.Credential{}, err
	}
	var aaguid []byte
	if in.AAGUID != "" {
		aaguid, err = base64.RawURLEncoding.DecodeString(in.AAGUID)
		if err != nil {
			return wa.Credential{}, err
		}
	}
	transports := make([]protocol.AuthenticatorTransport, 0, len(in.Transports))
	for _, transport := range in.Transports {
		if transport != "" {
			transports = append(transports, protocol.AuthenticatorTransport(transport))
		}
	}
	return wa.Credential{
		ID:              id,
		PublicKey:       publicKey,
		AttestationType: in.AttestationType,
		Transport:       transports,
		Flags: wa.CredentialFlags{
			BackupEligible: in.BackupEligible,
			BackupState:    in.BackupState,
			UserVerified:   in.UserVerification == "verified",
		},
		Authenticator: wa.Authenticator{
			AAGUID:     aaguid,
			SignCount:  in.SignCount,
			Attachment: protocol.AuthenticatorAttachment(in.DeviceType),
		},
	}, nil
}

func credentialToMap(credential *wa.Credential) map[string]any {
	if credential == nil {
		return nil
	}
	transports := make([]string, 0, len(credential.Transport))
	for _, transport := range credential.Transport {
		transports = append(transports, string(transport))
	}
	return map[string]any{
		"credentialId":     base64.RawURLEncoding.EncodeToString(credential.ID),
		"publicKey":        base64.RawURLEncoding.EncodeToString(credential.PublicKey),
		"attestationType":  credential.AttestationType,
		"aaguid":           base64.RawURLEncoding.EncodeToString(credential.Authenticator.AAGUID),
		"signCount":        credential.Authenticator.SignCount,
		"transports":       transports,
		"deviceType":       string(credential.Authenticator.Attachment),
		"backupEligible":   credential.Flags.BackupEligible,
		"backupState":      credential.Flags.BackupState,
		"userVerification": map[bool]string{true: "verified", false: "preferred"}[credential.Flags.UserVerified],
	}
}

func structToMap(v any) (map[string]any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	result := make(map[string]any)
	if err = json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func loadSession(ctx context.Context, sessionID string) (*sessionState, error) {
	value, err := sessionCache.Get(ctx, cacheKey(sessionID))
	if err != nil || value.IsNil() {
		return nil, fmt.Errorf("passkey session not found")
	}
	state, ok := value.Val().(*sessionState)
	if !ok || state == nil {
		return nil, fmt.Errorf("passkey session invalid")
	}
	return state, nil
}

func cacheKey(sessionID string) string {
	return "passkey:" + sessionID
}

func cacheTTL() time.Duration {
	return 10 * time.Minute
}

func residentKeyRequirement(cfg *model.PasskeyConfig) protocol.ResidentKeyRequirement {
	if cfg != nil && cfg.RequireResident {
		return protocol.ResidentKeyRequirementRequired
	}
	return protocol.ResidentKeyRequirementPreferred
}

func userVerificationRequirement(cfg *model.PasskeyConfig) protocol.UserVerificationRequirement {
	if cfg == nil {
		return protocol.VerificationPreferred
	}
	switch cfg.RequireUserVerification {
	case "required":
		return protocol.VerificationRequired
	case "discouraged":
		return protocol.VerificationDiscouraged
	default:
		return protocol.VerificationPreferred
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func FromEntities(rows []*entity.SysUserPasskey) []StoredCredential {
	result := make([]StoredCredential, 0, len(rows))
	for _, row := range rows {
		if row == nil || row.CredentialId == "" || row.PublicKey == "" {
			continue
		}
		transports := make([]string, 0)
		if row.TransportsJson != nil {
			_ = row.TransportsJson.Scan(&transports)
		}
		result = append(result, StoredCredential{
			CredentialID:     row.CredentialId,
			PublicKey:        row.PublicKey,
			AttestationType:  row.AttestationType,
			AAGUID:           row.Aaguid,
			SignCount:        uint32(row.SignCount),
			Transports:       transports,
			DeviceType:       row.DeviceType,
			BackupEligible:   row.BackupEligible == 1,
			BackupState:      row.BackupState == 1,
			UserVerification: row.UserVerification,
		})
	}
	return result
}

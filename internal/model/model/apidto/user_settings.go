package apidto

import (
	"context"
	"iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type UserSettingsOverviewModel struct {
	Header       *UserSettingsHeaderModel       `json:"header"`
	Summary      *UserSettingsSummaryModel      `json:"summary"`
	Profile      *UserSettingsProfileModel      `json:"profile"`
	Contacts     *UserSettingsContactsModel     `json:"contacts"`
	Security     *UserSettingsSecurityModel     `json:"security"`
	AuditPreview *UserSettingsAuditPreviewModel `json:"auditPreview"`
	Closure      *UserSettingsClosureModel      `json:"closure"`
}

type UserSettingsHeaderModel struct {
	Avatar          string                         `json:"avatar"`
	Description     string                         `json:"description,omitempty"`
	DisplayName     string                         `json:"displayName"`
	LastLoginAt     *gtime.Time                    `json:"lastLoginAt,omitempty"`
	LastLoginMethod string                         `json:"lastLoginMethod,omitempty"`
	Roles           []*UserSettingsHeaderRoleModel `json:"roles"`
	UserId          string                         `json:"userId"`
	Username        string                         `json:"username"`
}

type UserSettingsHeaderRoleModel struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type UserSettingsSummaryModel struct {
	ContactsCard       *UserSettingsSummaryContactsModel    `json:"contactsCard"`
	SecurityAssessment *UserSettingsSecurityAssessmentModel `json:"securityAssessment"`
	AccessCard         *UserSettingsAccessCardModel         `json:"accessCard"`
}

type UserSettingsSummaryContactsModel struct {
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

type UserSettingsSecurityAssessmentModel struct {
	Level       string   `json:"level"`
	Score       int      `json:"score"`
	Suggestions []string `json:"suggestions"`
}

type UserSettingsAccessCardModel struct {
	LastLoginMethod string `json:"lastLoginMethod,omitempty"`
	LinkedDevices   int    `json:"linkedDevices"`
}

type UserSettingsProfileModel struct {
	Username                    string                             `json:"username"`
	Realname                    string                             `json:"realname"`
	Avatar                      string                             `json:"avatar"`
	Bio                         string                             `json:"bio"`
	Gender                      string                             `json:"gender"`
	UsernameChangeCount         int                                `json:"usernameChangeCount"`
	UsernameChangeCooldownUntil *gtime.Time                        `json:"usernameChangeCooldownUntil,omitempty"`
	NextUsernameCooldownDays    int                                `json:"nextUsernameCooldownDays"`
	Attributes                  []*UserSettingsAttributeGroupModel `json:"attributes"`
}

type UserSettingsAttributeGroupModel struct {
	Group string                            `json:"group"`
	Items []*UserSettingsAttributeItemModel `json:"items"`
}

type UserSettingsAttributeItemModel struct {
	Id                  string `json:"id"`
	AttrKey             string `json:"attrKey"`
	AttrType            string `json:"attrType"`
	AttrValue           string `json:"attrValue"`
	Description         string `json:"description,omitempty"`
	Remark              string `json:"remark,omitempty"`
	Sort                int    `json:"sort"`
	SelfServiceEditable bool   `json:"selfServiceEditable"`
}

type UserSettingsContactsModel struct {
	Phone           *UserSettingsContactModel          `json:"phone"`
	Email           *UserSettingsContactModel          `json:"email"`
	SocialProviders []*UserSettingsSocialProviderModel `json:"socialProviders"`
	Socials         []*UserSettingsSocialBindingModel  `json:"socials"`
}

type UserSettingsContactModel struct {
	Type        string      `json:"type"`
	Value       string      `json:"value,omitempty"`
	MaskedValue string      `json:"maskedValue,omitempty"`
	Bound       bool        `json:"bound"`
	Pending     bool        `json:"pending"`
	VerifiedAt  *gtime.Time `json:"verifiedAt,omitempty"`
}

type UserSettingsSocialProviderModel struct {
	ProviderKey          string `json:"providerKey"`
	ProviderType         string `json:"providerType,omitempty"`
	DisplayName          string `json:"displayName"`
	Enabled              bool   `json:"enabled"`
	SupportsAuthorize    bool   `json:"supportsAuthorize"`
	SupportsCodeExchange bool   `json:"supportsCodeExchange"`
}

type UserSettingsSocialBindingModel struct {
	Id          string      `json:"id,omitempty"`
	ProviderKey string      `json:"providerKey"`
	DisplayName string      `json:"displayName"`
	Nickname    string      `json:"nickname,omitempty"`
	Avatar      string      `json:"avatar,omitempty"`
	Subject     string      `json:"subject,omitempty"`
	BoundAt     *gtime.Time `json:"boundAt,omitempty"`
	LastLoginAt *gtime.Time `json:"lastLoginAt,omitempty"`
}

type UserSettingsSecurityModel struct {
	MFAEnabled            bool                            `json:"mfaEnabled"`
	PreferredStepupMethod string                          `json:"preferredStepupMethod,omitempty"`
	AvailableMethods      []string                        `json:"availableMethods"`
	PasswordLoginDisabled bool                            `json:"passwordLoginDisabled"`
	LastLoginMethod       string                          `json:"lastLoginMethod,omitempty"`
	LastLoginAt           *gtime.Time                     `json:"lastLoginAt,omitempty"`
	Totp                  *UserSettingsTotpModel          `json:"totp"`
	Passkeys              []*UserSettingsPasskeyModel     `json:"passkeys"`
	RecoveryCodes         *UserSettingsRecoveryCodesModel `json:"recoveryCodes"`
}

type UserSettingsTotpModel struct {
	Enabled    bool        `json:"enabled"`
	VerifiedAt *gtime.Time `json:"verifiedAt,omitempty"`
	Label      string      `json:"label,omitempty"`
}

type UserSettingsPasskeyModel struct {
	CredentialId string      `json:"credentialId"`
	DisplayName  string      `json:"displayName,omitempty"`
	DeviceType   string      `json:"deviceType,omitempty"`
	LastUsedAt   *gtime.Time `json:"lastUsedAt,omitempty"`
	CreatedAt    *gtime.Time `json:"createdAt,omitempty"`
}

type UserSettingsRecoveryCodesModel struct {
	Enabled         bool        `json:"enabled"`
	RemainingCount  int         `json:"remainingCount"`
	LastGeneratedAt *gtime.Time `json:"lastGeneratedAt,omitempty"`
	MaskedCodes     []string    `json:"maskedCodes"`
}

type UserSettingsAuditPreviewModel struct {
	Device      string      `json:"device,omitempty"`
	LoginAt     *gtime.Time `json:"loginAt,omitempty"`
	LoginIp     string      `json:"loginIp,omitempty"`
	LoginMethod string      `json:"loginMethod,omitempty"`
	Location    string      `json:"location,omitempty"`
}

type UserSettingsClosureModel struct {
	Status        string      `json:"status"`
	RequestedAt   *gtime.Time `json:"requestedAt,omitempty"`
	EffectiveAt   *gtime.Time `json:"effectiveAt,omitempty"`
	CancelledAt   *gtime.Time `json:"cancelledAt,omitempty"`
	RemainingDays int         `json:"remainingDays"`
	Reason        string      `json:"reason,omitempty"`
}

type UserSettingsProfileUpdateInp struct {
	Realname *string `json:"realname"`
	Avatar   *string `json:"avatar"`
	Bio      *string `json:"bio"`
	Gender   *string `json:"gender"`
}

type UserSettingsUsernameChangeInp struct {
	Username       string `json:"username" v:"required"`
	OperationToken string `json:"operationToken" v:"required"`
}

const (
	UserContactActionBind    = "bind"
	UserContactActionReplace = "replace"
	UserContactActionUnbind  = "unbind"
)

type UserSettingsPhoneCodeSendInp struct {
	Action         string `json:"action" v:"required|in:bind,replace"`
	Phone          string `json:"phone" v:"required"`
	OperationToken string `json:"operationToken"`
}

func (in *UserSettingsPhoneCodeSendInp) Filter(ctx context.Context) error {
	if in.Action == UserContactActionReplace && in.OperationToken == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.verification.required"))
	}
	return nil
}

type UserSettingsPhoneUpdateInp struct {
	Action         string `json:"action" v:"required|in:bind,replace,unbind"`
	Phone          string `json:"phone"`
	Code           string `json:"code"`
	OperationToken string `json:"operationToken"`
}

func (in *UserSettingsPhoneUpdateInp) Filter(ctx context.Context) error {
	switch in.Action {
	case UserContactActionBind:
		if in.Phone == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.phone.required"))
		}
		if in.Code == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.code.required"))
		}
	case UserContactActionReplace:
		if in.OperationToken == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.verification.required"))
		}
		if in.Phone == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.phone.required"))
		}
		if in.Code == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.code.required"))
		}
	case UserContactActionUnbind:
		if in.OperationToken == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.verification.required"))
		}
	}
	return nil
}

type UserSettingsPhoneStartInp struct {
	Phone          string `json:"phone" v:"required"`
	OperationToken string `json:"operationToken"`
}

type UserSettingsPhoneConfirmInp struct {
	Phone          string `json:"phone" v:"required"`
	Code           string `json:"code" v:"required"`
	OperationToken string `json:"operationToken"`
}

type UserSettingsPhoneDeleteInp struct {
	Code           string `json:"code"`
	OperationToken string `json:"operationToken"`
}

type UserSettingsEmailStartInp struct {
	Email          string `json:"email" v:"required"`
	OperationToken string `json:"operationToken"`
}

type UserSettingsEmailCodeSendInp struct {
	Action         string `json:"action" v:"required|in:bind,replace"`
	Email          string `json:"email" v:"required"`
	OperationToken string `json:"operationToken"`
}

func (in *UserSettingsEmailCodeSendInp) Filter(ctx context.Context) error {
	if in.Action == UserContactActionReplace && in.OperationToken == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.verification.required"))
	}
	return nil
}

type UserSettingsEmailUnbindStartInp struct{}

type UserSettingsEmailConfirmInp struct {
	Email          string `json:"email" v:"required"`
	Code           string `json:"code" v:"required"`
	OperationToken string `json:"operationToken"`
}

type UserSettingsEmailUpdateInp struct {
	Action         string `json:"action" v:"required|in:bind,replace,unbind"`
	Email          string `json:"email"`
	Code           string `json:"code"`
	OperationToken string `json:"operationToken"`
}

func (in *UserSettingsEmailUpdateInp) Filter(ctx context.Context) error {
	switch in.Action {
	case UserContactActionBind:
		if in.Email == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.email.required"))
		}
		if in.Code == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.code.required"))
		}
	case UserContactActionReplace:
		if in.OperationToken == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.verification.required"))
		}
		if in.Email == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.email.required"))
		}
		if in.Code == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.code.required"))
		}
	case UserContactActionUnbind:
		if in.OperationToken == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.verification.required"))
		}
	}
	return nil
}

type UserSettingsEmailDeleteInp struct {
	Code           string `json:"code"`
	OperationToken string `json:"operationToken"`
}

type UserSettingsPhoneUnbindStartInp struct{}

type UserSettingsSocialBindStartInp struct {
	ProviderKey string `json:"providerKey" v:"required"`
	RedirectURI string `json:"redirectUri"`
	AppID       string `json:"appId"`
}

type UserSettingsSocialBindStartModel struct {
	ProviderKey  string `json:"providerKey"`
	AuthorizeURL string `json:"authorizeUrl,omitempty"`
	FlowType     string `json:"flowType"`
}

type UserSettingsSocialBindCompleteInp struct {
	ProviderKey  string `json:"providerKey" v:"required"`
	Code         string `json:"code"`
	RedirectURI  string `json:"redirectUri"`
	State        string `json:"state"`
	CodeVerifier string `json:"codeVerifier"`
	AppID        string `json:"appId"`
}

type UserSettingsSocialUnbindInp struct {
	ProviderKey    string `json:"providerKey" p:"providerKey" v:"required"`
	OperationToken string `json:"operationToken" v:"required"`
}

type UserSettingsLoginPreferencesUpdateInp struct {
	MFAEnabled            *bool  `json:"mfaEnabled"`
	PreferredStepupMethod string `json:"preferredStepupMethod"`
	PasswordLoginDisabled *bool  `json:"passwordLoginDisabled"`
	OperationToken        string `json:"operationToken"`
}

type UserSettingsLoginPreferencesUpdateModel struct {
	Codes []string `json:"codes,omitempty"`
}

type UserSettingsPasswordChangeInp struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword" v:"required"`
	OperationToken  string `json:"operationToken"`
}

func (in *UserSettingsPasswordChangeInp) Filter(ctx context.Context) error {
	if in.NewPassword == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.password.required"))
	}
	if password, err := crypto.DecryptText(in.NewPassword); err == nil {
		in.NewPassword = password
	}
	if in.CurrentPassword != "" {
		if password, err := crypto.DecryptText(in.CurrentPassword); err == nil {
			in.CurrentPassword = password
		}
	}
	return g.Validator().Data(in.NewPassword).Rules("password").Messages("auth.password.rule.invalid").Run(ctx)
}

type UserSettingsPasskeyUpdateInp struct {
	CredentialId string `json:"credentialId" p:"credentialId" v:"required"`
	DisplayName  string `json:"displayName" v:"required"`
}

type UserSettingsAttributesReqInp struct{}

type UserSettingsAttributeUpdateInp struct {
	Id        string  `json:"id" p:"id" v:"required"`
	AttrValue *string `json:"attrValue"`
}

type UserSettingsLoginAuditPageInp struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type UserSettingsLoginAuditRecordModel struct {
	Id          string      `json:"id"`
	LoginAt     *gtime.Time `json:"loginAt,omitempty"`
	Device      string      `json:"device,omitempty"`
	LoginMethod string      `json:"loginMethod,omitempty"`
	LoginIp     string      `json:"loginIp,omitempty"`
	Location    string      `json:"location,omitempty"`
	UserAgent   string      `json:"userAgent,omitempty"`
}

type UserSettingsAccountClosureRequestInp struct {
	OperationToken string `json:"operationToken" v:"required"`
	Reason         string `json:"reason"`
}

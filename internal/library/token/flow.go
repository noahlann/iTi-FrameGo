package token

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/utility/errs"

	"github.com/click33/sa-token-go/core/adapter"
	"github.com/click33/sa-token-go/core/manager"
	"github.com/click33/sa-token-go/core/security"
	"github.com/gogf/gf/v2/errors/gcode"
)

const accessRefreshBindingPrefix = "refresh-bind:"

// AuthResult Token认证结果。
type AuthResult struct {
	Token            string
	TokenName        string
	AutoRenew        bool
	ExpiresIn        int64
	UserType         string
	Device           string
	RefreshToken     string
	RefreshExpiresIn int64
}

// DetectUserType 从上下文中识别 userType。
func DetectUserType(ctx context.Context) string {
	return resolveUserType(ctx)
}

// IssueToken 签发登录令牌并写入项目会话缓存。
func IssueToken(ctx context.Context, loginID, userType, device string) (*AuthResult, error) {
	plugin, cfg, err := getPluginConfig(userType)
	if err != nil {
		return nil, err
	}

	fullUser, err := loadAvailableFullUser(ctx, loginID)
	if err != nil {
		return nil, err
	}

	device = normalizeDevice(device)
	var refreshInfo *security.RefreshTokenInfo
	accessToken := ""
	if cfg.RefreshEnabled {
		refreshInfo, err = plugin.Logic().LoginWithRefreshToken(loginID, device)
		if err != nil {
			return nil, WrapSaError(err)
		}
		accessToken = refreshInfo.AccessToken
	} else {
		accessToken, err = plugin.Logic().Login(loginID, device)
		if err != nil {
			return nil, WrapSaError(err)
		}
	}

	if err = cacheFullUserByToken(plugin, accessToken, fullUser); err != nil {
		_ = cleanupIssuedToken(plugin, loginID, device, accessToken, refreshInfo)
		return nil, err
	}
	if refreshInfo != nil {
		if err = bindAccessRefresh(plugin, accessToken, refreshInfo.RefreshToken, refreshInfo.ExpireTime); err != nil {
			_ = cleanupIssuedToken(plugin, loginID, device, accessToken, refreshInfo)
			return nil, err
		}
	}

	return buildAuthResult(cfg, userType, device, accessToken, refreshInfo), nil
}

// RefreshToken 使用 refresh token 刷新访问令牌。
func RefreshToken(ctx context.Context, refreshToken string, userType ...string) (*AuthResult, error) {
	ut := resolveUserType(ctx, userType...)
	plugin, cfg, err := getPluginConfig(ut)
	if err != nil {
		return nil, err
	}
	if !cfg.RefreshEnabled {
		return nil, ErrRefreshDisabled
	}

	refreshManager := newRefreshManager(plugin)
	oldInfo, err := refreshManager.GetRefreshTokenInfo(refreshToken)
	if err != nil {
		return nil, WrapSaError(err)
	}

	fullUser, err := loadAvailableFullUser(ctx, oldInfo.LoginID)
	if err != nil {
		return nil, err
	}

	switch GetRefreshStrategy(ut) {
	case RefreshStrategyReuse:
		return refreshWithReuse(plugin, cfg, oldInfo, fullUser)
	default:
		return refreshWithRotate(plugin, cfg, oldInfo, fullUser)
	}
}

// LogoutCurrent 注销当前 access token，并联动撤销关联 refresh token。
func LogoutCurrent(ctx context.Context) error {
	plugin, _, err := getPluginConfig(resolveUserType(ctx))
	if err != nil {
		return err
	}

	saCtx := plugin.GetSaContext(ctx)
	if saCtx == nil {
		return ErrContextNotInit
	}

	accessToken := saCtx.GetTokenValue()
	if accessToken == "" {
		return nil
	}

	refreshToken, err := getRefreshByAccess(plugin, accessToken)
	if err != nil {
		return err
	}
	if refreshToken != "" {
		if err = plugin.Logic().RevokeRefreshToken(refreshToken); err != nil {
			return WrapSaError(err)
		}
	}
	_ = deleteAccessRefreshBinding(plugin, accessToken)

	if err = plugin.Logic().LogoutByToken(accessToken); err != nil {
		return WrapSaError(err)
	}
	return nil
}

func refreshWithRotate(plugin *Plugin, cfg *model.SaTokenConfig, oldInfo *security.RefreshTokenInfo, fullUser *model.FullUserModel) (*AuthResult, error) {
	device := normalizeDevice(oldInfo.Device)
	needPreRelease := cfg.IsShare || hitLoginLimit(plugin, oldInfo.LoginID, cfg)
	if needPreRelease {
		if err := deleteAccessState(plugin, oldInfo.AccessToken, oldInfo.LoginID, device, true); err != nil {
			return nil, errs.Wrap(errs.Code(CodeRefreshFailed, I18nRefreshFailed), err)
		}
	}

	newInfo, err := plugin.Logic().LoginWithRefreshToken(oldInfo.LoginID, device)
	if err != nil {
		return nil, WrapSaError(err)
	}

	cleanupNew := func() {
		_ = plugin.Logic().RevokeRefreshToken(newInfo.RefreshToken)
		_ = deleteAccessState(plugin, newInfo.AccessToken, oldInfo.LoginID, device, true)
	}

	if err = cacheFullUserByToken(plugin, newInfo.AccessToken, fullUser); err != nil {
		cleanupNew()
		return nil, err
	}
	if err = bindAccessRefresh(plugin, newInfo.AccessToken, newInfo.RefreshToken, newInfo.ExpireTime); err != nil {
		cleanupNew()
		return nil, err
	}
	if err = plugin.Logic().RevokeRefreshToken(oldInfo.RefreshToken); err != nil {
		cleanupNew()
		return nil, WrapSaError(err)
	}
	if !needPreRelease && oldInfo.AccessToken != "" && oldInfo.AccessToken != newInfo.AccessToken {
		if err = deleteAccessState(plugin, oldInfo.AccessToken, oldInfo.LoginID, device, false); err != nil {
			cleanupNew()
			return nil, errs.Wrap(errs.Code(CodeRefreshFailed, I18nRefreshFailed), err)
		}
	}

	return buildAuthResult(cfg, plugin.UserType(), device, newInfo.AccessToken, newInfo), nil
}

func refreshWithReuse(plugin *Plugin, cfg *model.SaTokenConfig, oldInfo *security.RefreshTokenInfo, fullUser *model.FullUserModel) (*AuthResult, error) {
	storage := plugin.GetManager().GetStorage()
	device := normalizeDevice(oldInfo.Device)
	accountKey := accountStorageKey(plugin, oldInfo.LoginID, device)
	oldAccountValue, _ := storage.Get(accountKey)

	newInfo, err := plugin.Logic().RefreshAccessToken(oldInfo.RefreshToken)
	if err != nil {
		return nil, WrapSaError(err)
	}

	rollback := func(cause error) (*AuthResult, error) {
		_ = deleteAccessState(plugin, newInfo.AccessToken, oldInfo.LoginID, device, false)
		_ = restoreAccountMapping(storage, accountKey, oldAccountValue, accessTTL(cfg))
		_ = restoreRefreshInfo(plugin, oldInfo)
		return nil, errs.WrapIfNoCode(errs.Code(CodeRefreshFailed, I18nRefreshFailed), cause)
	}

	tokenInfo, err := loadTokenInfoTemplate(plugin, oldInfo)
	if err != nil {
		return rollback(err)
	}
	if err = writeTokenInfo(plugin, newInfo.AccessToken, tokenInfo, accessTTL(cfg)); err != nil {
		return rollback(err)
	}
	if err = storage.Set(accountKey, newInfo.AccessToken, accessTTL(cfg)); err != nil {
		return rollback(err)
	}
	if err = writeSessionBase(plugin, oldInfo.LoginID, device, accessTTL(cfg)); err != nil {
		return rollback(err)
	}
	if err = cacheFullUserByToken(plugin, newInfo.AccessToken, fullUser); err != nil {
		return rollback(err)
	}
	if err = ensureRefreshPostCondition(plugin, newInfo.AccessToken); err != nil {
		return rollback(err)
	}
	if err = bindAccessRefresh(plugin, newInfo.AccessToken, oldInfo.RefreshToken, newInfo.ExpireTime); err != nil {
		return rollback(err)
	}
	if oldInfo.AccessToken != "" && oldInfo.AccessToken != newInfo.AccessToken {
		if err = deleteAccessState(plugin, oldInfo.AccessToken, oldInfo.LoginID, device, false); err != nil {
			return rollback(err)
		}
	}

	return buildAuthResult(cfg, plugin.UserType(), device, newInfo.AccessToken, newInfo), nil
}

func getPluginConfig(userType string) (*Plugin, *model.SaTokenConfig, error) {
	plugin := GetPlugin(userType)
	if plugin == nil {
		return nil, nil, ErrPluginNotFound
	}
	cfg := GetConfig(userType)
	if cfg == nil || cfg.Config == nil {
		return nil, nil, ErrPluginNotFound
	}
	return plugin, cfg, nil
}

func loadAvailableFullUser(ctx context.Context, loginID string) (*model.FullUserModel, error) {
	if fullUserLoader == nil {
		return nil, errs.New(errs.Code(CodeInvalidParam, "token.user.loader.unset"))
	}
	fullUser, err := fullUserLoader(ctx, loginID)
	if err != nil {
		return nil, errs.Wrap(errs.Code(CodeStorageError, "token.user.load.failed"), err)
	}
	if fullUser == nil || fullUser.SysUser == nil {
		return nil, errs.New(errs.Code(gcode.CodeNotFound.Code(), "token.user.notfound"))
	}
	if fullUser.Status != consts.StatusEnabled {
		return nil, errs.New(errs.Code(CodeAccountDisabled, I18nAccountDisabled))
	}
	return fullUser, nil
}

func cacheFullUserByToken(plugin *Plugin, accessToken string, fullUser *model.FullUserModel) error {
	sess, err := plugin.Logic().GetSessionByToken(accessToken)
	if err != nil {
		return WrapSaError(err)
	}
	if sess == nil {
		return errs.New(errs.Code(CodeSessionError, I18nSessionError))
	}
	if ttl := accessTTL(GetConfig(plugin.UserType())); ttl > 0 {
		if err = sess.Set(consts.TokenCacheUserKey, fullUser, ttl); err != nil {
			return errs.Wrap(errs.Code(CodeSessionError, I18nSessionError), err)
		}
		return nil
	}
	if err = sess.Set(consts.TokenCacheUserKey, fullUser); err != nil {
		return errs.Wrap(errs.Code(CodeSessionError, I18nSessionError), err)
	}
	return nil
}

func buildAuthResult(cfg *model.SaTokenConfig, userType, device, accessToken string, refreshInfo *security.RefreshTokenInfo) *AuthResult {
	result := &AuthResult{
		Token:     accessToken,
		TokenName: cfg.TokenName,
		AutoRenew: cfg.AutoRenew,
		ExpiresIn: cfg.Timeout,
		UserType:  userType,
		Device:    normalizeDevice(device),
	}
	if refreshInfo != nil {
		result.RefreshToken = refreshInfo.RefreshToken
		result.RefreshExpiresIn = expiresInFromUnix(refreshInfo.ExpireTime)
	}
	return result
}

func cleanupIssuedToken(plugin *Plugin, loginID, device, accessToken string, refreshInfo *security.RefreshTokenInfo) error {
	if refreshInfo != nil {
		_ = plugin.Logic().RevokeRefreshToken(refreshInfo.RefreshToken)
	}
	return deleteAccessState(plugin, accessToken, loginID, normalizeDevice(device), true)
}

func bindAccessRefresh(plugin *Plugin, accessToken, refreshToken string, expireAt int64) error {
	if accessToken == "" || refreshToken == "" {
		return nil
	}
	storage := plugin.GetManager().GetStorage()
	key := accessRefreshBindingKey(plugin, accessToken)
	if current, err := storage.Get(key); err == nil && current != nil {
		if currentRefresh, ok := stringValue(current); ok && currentRefresh != "" && currentRefresh != refreshToken {
			_ = plugin.Logic().RevokeRefreshToken(currentRefresh)
		}
	}
	remain := durationUntil(expireAt)
	if remain <= 0 {
		return errs.New(errs.Code(CodeRefreshExpired, I18nRefreshExpired))
	}
	if err := storage.Set(key, refreshToken, remain); err != nil {
		return errs.Wrap(errs.Code(CodeStorageError, I18nStorageError), err)
	}
	return nil
}

func getRefreshByAccess(plugin *Plugin, accessToken string) (string, error) {
	if accessToken == "" {
		return "", nil
	}
	value, err := plugin.GetManager().GetStorage().Get(accessRefreshBindingKey(plugin, accessToken))
	if err != nil {
		if isStorageKeyNotFound(err) {
			return "", nil
		}
		return "", errs.Wrap(errs.Code(CodeStorageError, I18nStorageError), err)
	}
	if value == nil {
		return "", nil
	}
	if refreshToken, ok := stringValue(value); ok {
		return refreshToken, nil
	}
	return "", nil
}

func deleteAccessRefreshBinding(plugin *Plugin, accessToken string) error {
	if accessToken == "" {
		return nil
	}
	if err := plugin.GetManager().GetStorage().Delete(accessRefreshBindingKey(plugin, accessToken)); err != nil {
		return errs.Wrap(errs.Code(CodeStorageError, I18nStorageError), err)
	}
	return nil
}

func deleteAccessState(plugin *Plugin, accessToken, loginID, device string, deleteAccount bool) error {
	if accessToken == "" {
		return nil
	}
	keys := []string{tokenStorageKey(plugin, accessToken), renewStorageKey(plugin, accessToken), accessRefreshBindingKey(plugin, accessToken)}
	if deleteAccount && loginID != "" {
		keys = append(keys, accountStorageKey(plugin, loginID, device))
	}
	if err := plugin.GetManager().GetStorage().Delete(keys...); err != nil {
		return errs.Wrap(errs.Code(CodeStorageError, I18nStorageError), err)
	}
	return nil
}

func restoreAccountMapping(storage adapter.Storage, accountKey string, oldValue any, ttl time.Duration) error {
	if oldValue == nil {
		return storage.Delete(accountKey)
	}
	return storage.Set(accountKey, oldValue, ttl)
}

func restoreRefreshInfo(plugin *Plugin, oldInfo *security.RefreshTokenInfo) error {
	if oldInfo == nil || oldInfo.RefreshToken == "" {
		return nil
	}
	remain := durationUntil(oldInfo.ExpireTime)
	refreshKey := refreshStorageKey(plugin, oldInfo.RefreshToken)
	if remain <= 0 {
		return plugin.GetManager().GetStorage().Delete(refreshKey)
	}
	return plugin.GetManager().GetStorage().Set(refreshKey, oldInfo, remain)
}

func loadTokenInfoTemplate(plugin *Plugin, oldInfo *security.RefreshTokenInfo) (*manager.TokenInfo, error) {
	now := time.Now().Unix()
	result := &manager.TokenInfo{
		LoginID:    oldInfo.LoginID,
		Device:     normalizeDevice(oldInfo.Device),
		CreateTime: now,
		ActiveTime: now,
	}
	if oldInfo == nil || oldInfo.AccessToken == "" {
		return result, nil
	}
	raw, err := plugin.GetManager().GetStorage().Get(tokenStorageKey(plugin, oldInfo.AccessToken))
	if err != nil || raw == nil {
		return result, nil
	}
	str, ok := stringValue(raw)
	if !ok || str == string(manager.TokenStateKickout) || str == string(manager.TokenStateReplaced) {
		return result, nil
	}
	var parsed manager.TokenInfo
	if err = json.Unmarshal([]byte(str), &parsed); err != nil {
		return result, nil
	}
	if parsed.LoginID == "" {
		parsed.LoginID = oldInfo.LoginID
	}
	if parsed.Device == "" {
		parsed.Device = normalizeDevice(oldInfo.Device)
	}
	parsed.ActiveTime = now
	if parsed.CreateTime == 0 {
		parsed.CreateTime = now
	}
	return &parsed, nil
}

func writeTokenInfo(plugin *Plugin, accessToken string, info *manager.TokenInfo, ttl time.Duration) error {
	data, err := json.Marshal(info)
	if err != nil {
		return errs.Wrap(errs.Code(CodeStorageError, I18nStorageError), err)
	}
	if err = plugin.GetManager().GetStorage().Set(tokenStorageKey(plugin, accessToken), string(data), ttl); err != nil {
		return errs.Wrap(errs.Code(CodeStorageError, I18nStorageError), err)
	}
	return nil
}

func writeSessionBase(plugin *Plugin, loginID, device string, ttl time.Duration) error {
	sess, err := plugin.GetManager().GetSession(loginID)
	if err != nil {
		return errs.Wrap(errs.Code(CodeSessionError, I18nSessionError), err)
	}
	values := map[string]any{
		manager.SessionKeyLoginID:   loginID,
		manager.SessionKeyDevice:    normalizeDevice(device),
		manager.SessionKeyLoginTime: time.Now().Unix(),
	}
	if ttl > 0 {
		if err = sess.SetMulti(values, ttl); err != nil {
			return errs.Wrap(errs.Code(CodeSessionError, I18nSessionError), err)
		}
		return nil
	}
	if err = sess.SetMulti(values); err != nil {
		return errs.Wrap(errs.Code(CodeSessionError, I18nSessionError), err)
	}
	return nil
}

func ensureRefreshPostCondition(plugin *Plugin, accessToken string) error {
	if err := plugin.Logic().CheckLogin(accessToken); err != nil {
		return WrapSaError(err)
	}
	if _, err := plugin.Logic().GetTokenInfo(accessToken); err != nil {
		return WrapSaError(err)
	}
	if _, err := plugin.Logic().GetSessionByToken(accessToken); err != nil {
		return WrapSaError(err)
	}
	return nil
}

func hitLoginLimit(plugin *Plugin, loginID string, cfg *model.SaTokenConfig) bool {
	if cfg == nil || !cfg.IsConcurrent || cfg.MaxLoginCount <= 0 {
		return false
	}
	tokens, err := plugin.Logic().GetTokenValueList(loginID)
	if err != nil {
		return false
	}
	return len(tokens) >= cfg.MaxLoginCount
}

func newRefreshManager(plugin *Plugin) *security.RefreshTokenManager {
	cfg := plugin.GetManager().GetConfig()
	prefix := manager.DefaultPrefix
	if cfg != nil && cfg.KeyPrefix != "" {
		prefix = cfg.KeyPrefix
	}
	return security.NewRefreshTokenManager(plugin.GetManager().GetStorage(), prefix, manager.TokenKeyPrefix, cfg)
}

func accessTTL(cfg *model.SaTokenConfig) time.Duration {
	if cfg == nil || cfg.Timeout <= 0 {
		return 0
	}
	return time.Duration(cfg.Timeout) * time.Second
}

func durationUntil(expireAt int64) time.Duration {
	if expireAt <= 0 {
		return 0
	}
	return time.Until(time.Unix(expireAt, 0))
}

func expiresInFromUnix(expireAt int64) int64 {
	if expireAt <= 0 {
		return 0
	}
	seconds := int64(time.Until(time.Unix(expireAt, 0)).Seconds())
	if seconds < 0 {
		return 0
	}
	return seconds
}

func normalizeDevice(device string) string {
	if device == "" {
		return manager.DefaultDevice
	}
	return device
}

func accessRefreshBindingKey(plugin *Plugin, accessToken string) string {
	return storagePrefix(plugin) + accessRefreshBindingPrefix + accessToken
}

func tokenStorageKey(plugin *Plugin, accessToken string) string {
	return storagePrefix(plugin) + manager.TokenKeyPrefix + accessToken
}

func accountStorageKey(plugin *Plugin, loginID, device string) string {
	return storagePrefix(plugin) + manager.AccountKeyPrefix + loginID + manager.PermissionSeparator + normalizeDevice(device)
}

func renewStorageKey(plugin *Plugin, accessToken string) string {
	return storagePrefix(plugin) + manager.RenewKeyPrefix + accessToken
}

func refreshStorageKey(plugin *Plugin, refreshToken string) string {
	return storagePrefix(plugin) + security.RefreshKeySuffix + refreshToken
}

func storagePrefix(plugin *Plugin) string {
	cfg := plugin.GetManager().GetConfig()
	if cfg != nil && cfg.KeyPrefix != "" {
		return cfg.KeyPrefix
	}
	return manager.DefaultPrefix
}

func stringValue(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case []byte:
		return string(v), true
	default:
		return "", false
	}
}

func isStorageKeyNotFound(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "key not found")
}

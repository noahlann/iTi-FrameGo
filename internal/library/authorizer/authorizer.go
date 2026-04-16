package authorizer

import (
	"context"
	"slices"
	"sort"
	"strings"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/cache"
	"iTi-FrameGo/internal/library/contexts"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/util/gconv"
)

const subjectContextKey = "authorizer.subject"

type Authorizer interface {
	Snapshot(ctx context.Context, userID string) (*model.AuthSnapshot, error)
	BuildSubject(ctx context.Context) (*model.SubjectContext, error)
	HasRole(ctx context.Context, subject *model.SubjectContext, roles ...string) bool
	HasPermission(ctx context.Context, subject *model.SubjectContext, codes ...string) bool
	Authorize(ctx context.Context, subject *model.SubjectContext, req *model.AuthRequest) (*model.Decision, error)
	FilterMenus(ctx context.Context, subject *model.SubjectContext) ([]*systemdto.MenuTreeNode, error)
	ResolveDataScope(ctx context.Context, subject *model.SubjectContext, code string, object map[string]any) (*model.Decision, error)
}

type manager struct {
	cache *gcache.Cache
}

var defaultManager Authorizer = New()

func New() Authorizer {
	return &manager{cache: cache.Memory()}
}

func Default() Authorizer {
	return defaultManager
}

func Snapshot(ctx context.Context, userID string) (*model.AuthSnapshot, error) {
	return Default().Snapshot(ctx, userID)
}

func BuildSubject(ctx context.Context) (*model.SubjectContext, error) {
	return Default().BuildSubject(ctx)
}

func HasRole(ctx context.Context, subject *model.SubjectContext, roles ...string) bool {
	return Default().HasRole(ctx, subject, roles...)
}

func HasPermission(ctx context.Context, subject *model.SubjectContext, codes ...string) bool {
	return Default().HasPermission(ctx, subject, codes...)
}

func Authorize(ctx context.Context, subject *model.SubjectContext, req *model.AuthRequest) (*model.Decision, error) {
	return Default().Authorize(ctx, subject, req)
}

func ResolveDataScope(ctx context.Context, subject *model.SubjectContext, code string, object map[string]any) (*model.Decision, error) {
	return Default().ResolveDataScope(ctx, subject, code, object)
}

func AttachSnapshotToFullUser(ctx context.Context, fullUser *model.FullUserModel) (*model.FullUserModel, error) {
	if fullUser == nil {
		return nil, nil
	}
	snapshot, err := Snapshot(ctx, fullUser.Id)
	if err != nil {
		return nil, err
	}
	fullUser.Permissions = snapshot.Permissions
	fullUser.TenantId = snapshot.TenantID
	fullUser.HomePath = snapshot.HomePath
	fullUser.IsSuper = snapshot.IsSuper
	return fullUser, nil
}

func InvalidateRoleSnapshots(ctx context.Context, roleIDs ...string) {
	local := Default().(*manager)
	for _, roleID := range roleIDs {
		roleID = strings.TrimSpace(roleID)
		if roleID == "" {
			continue
		}
		_, _ = local.cache.Remove(ctx, roleSnapshotCacheKey(roleID))
	}
}

func InvalidateUserSnapshots(ctx context.Context, userIDs ...string) {
	local := Default().(*manager)
	for _, userID := range userIDs {
		userID = strings.TrimSpace(userID)
		if userID == "" {
			continue
		}
		_, _ = local.cache.Remove(ctx, userSnapshotCacheKey(userID))
	}
}

func NormalizePermissionCode(code string) string {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return ""
	}
	separator := ":"
	if strings.Contains(trimmed, ":") {
		separator = ":"
	} else if strings.Contains(trimmed, ".") {
		separator = "."
	}
	parts := strings.Split(trimmed, separator)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return strings.Join(result, ":")
}

func SplitPermissionCode(code string) (module, resource, action string) {
	normalized := NormalizePermissionCode(code)
	if normalized == "" {
		return "", "", ""
	}
	parts := strings.Split(normalized, ":")
	if len(parts) > 0 {
		module = parts[0]
	}
	if len(parts) > 1 {
		resource = parts[1]
	}
	if len(parts) > 2 {
		action = strings.Join(parts[2:], ":")
	}
	return
}

func (m *manager) Snapshot(ctx context.Context, userID string) (*model.AuthSnapshot, error) {
	subject, err := m.subjectForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	roleSnapshots, err := m.roleSnapshots(ctx, subject.RoleIDs)
	if err != nil {
		return nil, err
	}
	menus, err := m.FilterMenus(ctx, subject)
	if err != nil {
		return nil, err
	}
	return &model.AuthSnapshot{
		UserID:      subject.UserID,
		TenantID:    subject.TenantID,
		RoleIDs:     append([]string(nil), subject.RoleIDs...),
		RoleCodes:   append([]string(nil), subject.RoleCodes...),
		DeptIDs:     append([]string(nil), subject.DeptIDs...),
		PostIDs:     append([]string(nil), subject.PostIDs...),
		Permissions: mergePermissionCodes(roleSnapshots),
		HomePath:    pickHomePath(menus),
		IsSuper:     subject.IsSuper,
		Roles:       roleSnapshots,
	}, nil
}

func (m *manager) BuildSubject(ctx context.Context) (*model.SubjectContext, error) {
	if cached := getSubjectFromContext(ctx); cached != nil {
		return cached, nil
	}
	fullUser, err := token.FullUser(ctx)
	if err != nil {
		return nil, err
	}
	subject := buildSubjectFromFullUser(fullUser)
	setSubjectToContext(ctx, subject)
	return subject, nil
}

func (m *manager) HasRole(ctx context.Context, subject *model.SubjectContext, roles ...string) bool {
	if subject == nil {
		var err error
		subject, err = m.BuildSubject(ctx)
		if err != nil {
			return false
		}
	}
	if subject.IsSuper {
		return true
	}
	for _, role := range roles {
		if slices.Contains(subject.RoleCodes, strings.TrimSpace(role)) {
			return true
		}
	}
	return false
}

func (m *manager) HasPermission(ctx context.Context, subject *model.SubjectContext, codes ...string) bool {
	if subject == nil {
		var err error
		subject, err = m.BuildSubject(ctx)
		if err != nil {
			return false
		}
	}
	if subject.IsSuper {
		return true
	}
	roleSnapshots, err := m.roleSnapshots(ctx, subject.RoleIDs)
	if err != nil {
		g.Log().Warningf(ctx, "加载角色权限快照失败: %v", err)
		return false
	}
	permissionSet := make(map[string]struct{}, len(codes))
	for _, code := range mergePermissionCodes(roleSnapshots) {
		permissionSet[code] = struct{}{}
	}
	for _, code := range codes {
		if _, ok := permissionSet[NormalizePermissionCode(code)]; ok {
			return true
		}
	}
	return false
}

func (m *manager) Authorize(ctx context.Context, subject *model.SubjectContext, req *model.AuthRequest) (*model.Decision, error) {
	if req == nil || strings.TrimSpace(req.PermissionCode) == "" {
		return &model.Decision{Allowed: true, Effect: consts.PermissionEffectAllow}, nil
	}
	if subject == nil {
		var err error
		subject, err = m.BuildSubject(ctx)
		if err != nil {
			return nil, err
		}
	}
	if subject.IsSuper {
		return &model.Decision{
			Allowed: true,
			Effect:  consts.PermissionEffectAllow,
			Reason:  "super-admin",
		}, nil
	}

	code := NormalizePermissionCode(req.PermissionCode)
	roleSnapshots, err := m.roleSnapshots(ctx, subject.RoleIDs)
	if err != nil {
		return nil, err
	}

	var allowDecision *model.Decision
	for _, roleSnapshot := range roleSnapshots {
		for _, grant := range roleSnapshot.Grants {
			if NormalizePermissionCode(grant.ResourceCode) != code {
				continue
			}
			matched, err := evaluateGrant(grant, subject, req.ObjectAttrs, req.EnvAttrs)
			if err != nil {
				return nil, err
			}
			if !matched {
				continue
			}

			if normalizeEffect(grant.Effect) == consts.PermissionEffectDeny {
				return &model.Decision{
					Allowed: false,
					Effect:  consts.PermissionEffectDeny,
					Reason:  "deny-grant",
				}, nil
			}

			candidate := resolveScopeDecision(roleSnapshot, grant)
			if allowDecision == nil {
				allowDecision = candidate
				continue
			}
			allowDecision = mergeScopeDecision(allowDecision, candidate)
		}
	}

	if allowDecision != nil {
		allowDecision.Allowed = true
		allowDecision.Effect = consts.PermissionEffectAllow
		if allowDecision.Reason == "" {
			allowDecision.Reason = "allow-grant"
		}
		return allowDecision, nil
	}

	return &model.Decision{
		Allowed: false,
		Effect:  consts.PermissionEffectDeny,
		Reason:  "no-matching-grant",
	}, nil
}

func (m *manager) FilterMenus(ctx context.Context, subject *model.SubjectContext) ([]*systemdto.MenuTreeNode, error) {
	if subject == nil {
		var err error
		subject, err = m.BuildSubject(ctx)
		if err != nil {
			return nil, err
		}
	}
	return service.SysMenu().GetUserMenuTree(ctx, subject.UserID)
}

func (m *manager) ResolveDataScope(ctx context.Context, subject *model.SubjectContext, code string, object map[string]any) (*model.Decision, error) {
	return m.Authorize(ctx, subject, &model.AuthRequest{
		PermissionCode: code,
		ObjectAttrs:    object,
	})
}

func (m *manager) subjectForUser(ctx context.Context, userID string) (*model.SubjectContext, error) {
	if userID == "" {
		return m.BuildSubject(ctx)
	}
	if current, err := m.BuildSubject(ctx); err == nil && current.UserID == userID {
		return current, nil
	}

	cacheKey := userSnapshotCacheKey(userID)
	if cachedValue, err := m.cache.Get(ctx, cacheKey); err == nil && cachedValue != nil {
		if cachedSubject, ok := cachedValue.Val().(*model.SubjectContext); ok {
			return cachedSubject, nil
		}
	}

	fullUser, err := service.SysUser().GetFullUser(ctx, userID, model.FullUserOption{WithAttributes: true})
	if err != nil {
		return nil, err
	}
	subject := buildSubjectFromFullUser(fullUser)
	_ = m.cache.Set(ctx, cacheKey, subject, 0)
	return subject, nil
}

func (m *manager) roleSnapshots(ctx context.Context, roleIDs []string) ([]*model.RoleSnapshot, error) {
	snapshots := make([]*model.RoleSnapshot, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		snapshot, err := m.roleSnapshot(ctx, roleID)
		if err != nil {
			return nil, err
		}
		if snapshot != nil {
			snapshots = append(snapshots, snapshot)
		}
	}
	return snapshots, nil
}

func (m *manager) roleSnapshot(ctx context.Context, roleID string) (*model.RoleSnapshot, error) {
	cacheKey := roleSnapshotCacheKey(roleID)
	if cachedValue, err := m.cache.Get(ctx, cacheKey); err == nil && cachedValue != nil {
		if cachedSnapshot, ok := cachedValue.Val().(*model.RoleSnapshot); ok {
			return cachedSnapshot, nil
		}
	}

	var role *entity.SysRole
	if err := dao.SysRole.Ctx(ctx).WherePri(roleID).Scan(&role); err != nil {
		return nil, err
	}
	if role == nil {
		return nil, nil
	}

	var grants []entity.SysRoleResource
	if err := dao.SysRoleResource.Ctx(ctx).
		Where(dao.SysRoleResource.Columns().RoleId, roleID).
		OrderAsc(dao.SysRoleResource.Columns().ResourceCode).
		Scan(&grants); err != nil {
		return nil, err
	}

	snapshot := &model.RoleSnapshot{
		RoleID:         role.Id,
		RoleCode:       role.Code,
		DataScope:      normalizeScopeMode(role.DataScope),
		DataScopeValue: jsonToMap(role.DataScopeValue),
		Grants:         make([]model.RoleResourceGrant, 0, len(grants)),
	}

	for _, grant := range grants {
		snapshot.Grants = append(snapshot.Grants, model.RoleResourceGrant{
			ResourceCode:  NormalizePermissionCode(grant.ResourceCode),
			Effect:        normalizeEffect(grant.Effect),
			ConditionExpr: strings.TrimSpace(grant.ConditionExpr),
			ScopeMode:     normalizeScopeMode(grant.ScopeMode),
			ScopeValue:    jsonToMap(grant.ScopeValue),
		})
	}

	_ = m.cache.Set(ctx, cacheKey, snapshot, 0)
	return snapshot, nil
}

func buildSubjectFromFullUser(fullUser *model.FullUserModel) *model.SubjectContext {
	if fullUser == nil {
		return nil
	}
	roleIDs := uniqueStrings(fullUser.RoleIds)
	roleCodes := uniqueStrings(fullUser.RoleCodes)
	subject := &model.SubjectContext{
		UserID:    fullUser.Id,
		TenantID:  fullUser.TenantId,
		RoleIDs:   roleIDs,
		RoleCodes: roleCodes,
		DeptIDs:   uniqueStrings(fullUser.DeptIds),
		PostIDs:   uniqueStrings(fullUser.PostIds),
		IsSuper:   slices.Contains(roleCodes, consts.SuperAdminRoleCode),
	}
	return subject
}

func mergePermissionCodes(roleSnapshots []*model.RoleSnapshot) []string {
	allowSet := make(map[string]struct{})
	denySet := make(map[string]struct{})

	for _, roleSnapshot := range roleSnapshots {
		for _, grant := range roleSnapshot.Grants {
			code := NormalizePermissionCode(grant.ResourceCode)
			if code == "" {
				continue
			}
			if normalizeEffect(grant.Effect) == consts.PermissionEffectDeny {
				if isGlobalGrant(grant) {
					denySet[code] = struct{}{}
				}
				continue
			}
			allowSet[code] = struct{}{}
		}
	}

	for code := range denySet {
		delete(allowSet, code)
	}

	result := make([]string, 0, len(allowSet))
	for code := range allowSet {
		result = append(result, code)
	}
	sort.Strings(result)
	return result
}

func resolveScopeDecision(roleSnapshot *model.RoleSnapshot, grant model.RoleResourceGrant) *model.Decision {
	scopeMode := normalizeScopeMode(grant.ScopeMode)
	scopeData := cloneMap(grant.ScopeValue)

	if scopeMode == consts.ScopeModeInherit {
		scopeMode = normalizeScopeMode(roleSnapshot.DataScope)
		scopeData = cloneMap(roleSnapshot.DataScopeValue)
	}
	if scopeMode == "" {
		scopeMode = consts.ScopeModeAll
	}

	return &model.Decision{
		Allowed:   true,
		Effect:    consts.PermissionEffectAllow,
		ScopeMode: scopeMode,
		ScopeData: scopeData,
	}
}

func mergeScopeDecision(current, candidate *model.Decision) *model.Decision {
	if current == nil {
		return candidate
	}
	if candidate == nil {
		return current
	}

	currentPriority := scopePriority(current.ScopeMode)
	candidatePriority := scopePriority(candidate.ScopeMode)
	if candidatePriority > currentPriority {
		return candidate
	}
	if candidatePriority < currentPriority {
		return current
	}

	if current.ScopeMode != consts.ScopeModeCustom {
		return current
	}

	merged := cloneMap(current.ScopeData)
	deptIDs := uniqueStrings(anySliceToStrings(merged["deptIds"]))
	for _, deptID := range anySliceToStrings(candidate.ScopeData["deptIds"]) {
		if !slices.Contains(deptIDs, deptID) {
			deptIDs = append(deptIDs, deptID)
		}
	}
	if len(deptIDs) > 0 {
		merged["deptIds"] = deptIDs
	}
	current.ScopeData = merged
	return current
}

func pickHomePath(menus []*systemdto.MenuTreeNode) string {
	for _, menu := range menus {
		if path := firstMenuPath(menu); path != "" {
			return path
		}
	}
	return ""
}

func firstMenuPath(menu *systemdto.MenuTreeNode) string {
	if menu == nil {
		return ""
	}
	if menu.Path != "" {
		return normalizeRoutePath(menu.Path)
	}
	for _, child := range menu.Children {
		if path := firstMenuPath(child); path != "" {
			return path
		}
	}
	return ""
}

func normalizeRoutePath(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "/") {
		return path
	}
	return "/" + path
}

func roleSnapshotCacheKey(roleID string) string {
	return consts.PermissionCacheRoleSnapshotPrefix + roleID
}

func userSnapshotCacheKey(userID string) string {
	return consts.PermissionCacheUserSnapshotPrefix + userID
}

func getSubjectFromContext(ctx context.Context) *model.SubjectContext {
	data := contexts.GetData(ctx)
	if data == nil {
		return nil
	}
	value, ok := data[subjectContextKey]
	if !ok || value == nil {
		return nil
	}
	if subject, ok := value.(*model.SubjectContext); ok {
		return subject
	}
	if subjectMap, ok := value.(g.Map); ok {
		subject := &model.SubjectContext{}
		if err := gconvStruct(subjectMap, subject); err == nil {
			return subject
		}
	}
	return nil
}

func setSubjectToContext(ctx context.Context, subject *model.SubjectContext) {
	if subject == nil {
		return
	}
	contexts.SetData(ctx, subjectContextKey, subject)
}

func gconvStruct(value any, target any) error {
	return gconv.Scan(value, target)
}

func uniqueStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func cloneMap(in map[string]any) map[string]any {
	if len(in) == 0 {
		return map[string]any{}
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func anySliceToStrings(value any) []string {
	switch typed := value.(type) {
	case []string:
		return append([]string(nil), typed...)
	case []any:
		result := make([]string, 0, len(typed))
		for _, item := range typed {
			if text, ok := item.(string); ok {
				result = append(result, text)
			}
		}
		return result
	default:
		return nil
	}
}

func jsonToMap(value interface{ MapStrAny() map[string]any }) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return cloneMap(value.MapStrAny())
}

func normalizeEffect(effect string) string {
	switch strings.TrimSpace(effect) {
	case consts.PermissionEffectDeny:
		return consts.PermissionEffectDeny
	default:
		return consts.PermissionEffectAllow
	}
}

func normalizeScopeMode(scope string) string {
	switch strings.TrimSpace(scope) {
	case consts.ScopeModeInherit:
		return consts.ScopeModeInherit
	case consts.ScopeModeAll:
		return consts.ScopeModeAll
	case consts.ScopeModeDept:
		return consts.ScopeModeDept
	case consts.ScopeModeDeptAndSub:
		return consts.ScopeModeDeptAndSub
	case consts.ScopeModeSelf:
		return consts.ScopeModeSelf
	case consts.ScopeModeCustom:
		return consts.ScopeModeCustom
	case "":
		return ""
	default:
		return scope
	}
}

func scopePriority(scope string) int {
	switch normalizeScopeMode(scope) {
	case consts.ScopeModeAll:
		return 5
	case consts.ScopeModeCustom:
		return 4
	case consts.ScopeModeDeptAndSub:
		return 3
	case consts.ScopeModeDept:
		return 2
	case consts.ScopeModeSelf:
		return 1
	default:
		return 0
	}
}

func isGlobalGrant(grant model.RoleResourceGrant) bool {
	return strings.TrimSpace(grant.ConditionExpr) == ""
}

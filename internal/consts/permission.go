package consts

const (
	PermissionCacheRoleSnapshotPrefix = "auth:role:snapshot:"
	PermissionCacheUserSnapshotPrefix = "auth:user:snapshot:"
)

const (
	MenuTypeCatalog  = "catalog"
	MenuTypeMenu     = "menu"
	MenuTypeExternal = "external"
)

const (
	ResourceSourceRoute  = "route"
	ResourceSourceManual = "manual"
)

const (
	ResourceMatchTypeAPI    = "api"
	ResourceMatchTypeAction = "action"
)

const (
	PermissionEffectAllow = "allow"
	PermissionEffectDeny  = "deny"
)

const (
	ScopeModeInherit    = "inherit"
	ScopeModeAll        = DataScopeAll
	ScopeModeDept       = DataScopeDept
	ScopeModeDeptAndSub = DataScopeDeptAndSub
	ScopeModeSelf       = DataScopeSelf
	ScopeModeCustom     = DataScopeCustom
)

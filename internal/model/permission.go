package model

type SubjectContext struct {
	UserID    string   `json:"userId"`
	TenantID  string   `json:"tenantId"`
	RoleIDs   []string `json:"roleIds,omitempty"`
	RoleCodes []string `json:"roleCodes"`
	DeptIDs   []string `json:"deptIds"`
	PostIDs   []string `json:"postIds"`
	IsSuper   bool     `json:"isSuper"`
}

type AuthRequest struct {
	PermissionCode string         `json:"permissionCode"`
	ObjectAttrs    map[string]any `json:"objectAttrs,omitempty"`
	EnvAttrs       map[string]any `json:"envAttrs,omitempty"`
}

type Decision struct {
	Allowed   bool           `json:"allowed"`
	Effect    string         `json:"effect"`
	ScopeMode string         `json:"scopeMode,omitempty"`
	ScopeData map[string]any `json:"scopeData,omitempty"`
	Reason    string         `json:"reason,omitempty"`
}

type RoleResourceGrant struct {
	ResourceCode  string         `json:"resourceCode"`
	Effect        string         `json:"effect"`
	ConditionExpr string         `json:"conditionExpr,omitempty"`
	ScopeMode     string         `json:"scopeMode,omitempty"`
	ScopeValue    map[string]any `json:"scopeValue,omitempty"`
}

type RoleSnapshot struct {
	RoleID         string              `json:"roleId"`
	RoleCode       string              `json:"roleCode"`
	DataScope      string              `json:"dataScope"`
	DataScopeValue map[string]any      `json:"dataScopeValue,omitempty"`
	Grants         []RoleResourceGrant `json:"grants"`
}

type AuthSnapshot struct {
	UserID      string          `json:"userId"`
	TenantID    string          `json:"tenantId"`
	RoleIDs     []string        `json:"roleIds"`
	RoleCodes   []string        `json:"roleCodes"`
	DeptIDs     []string        `json:"deptIds"`
	PostIDs     []string        `json:"postIds"`
	Permissions []string        `json:"permissions"`
	HomePath    string          `json:"homePath"`
	IsSuper     bool            `json:"isSuper"`
	Roles       []*RoleSnapshot `json:"-"`
}

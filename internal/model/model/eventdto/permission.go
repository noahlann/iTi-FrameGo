package eventdto

// RolePermissionPayload 角色权限变更载荷
type RolePermissionPayload struct {
	RoleId       string                 `json:"roleId"`       // 角色ID
	RoleCode     string                 `json:"roleCode"`     // 角色代码
	RoleName     string                 `json:"roleName"`     // 角色名称
	Resources    []RoleResourceItem     `json:"resources"`    // 新的权限列表
	OldResources []RoleResourceItem     `json:"oldResources"` // 旧的权限列表（用于审计）
	OperatorId   string                 `json:"operatorId"`   // 操作人ID
	OperatorName string                 `json:"operatorName"` // 操作人名称
	Extra        map[string]interface{} `json:"extra"`        // 额外信息
}

// RoleResourceItem 角色资源项
type RoleResourceItem struct {
	ResourceCode string         `json:"resourceCode"` // 资源代码
	Condition    map[string]any `json:"condition"`    // 条件表达式
}

// RoleCreatedPayload 角色创建载荷
type RoleCreatedPayload struct {
	RoleId       string                 `json:"roleId"`       // 角色ID
	RoleCode     string                 `json:"roleCode"`     // 角色代码
	RoleName     string                 `json:"roleName"`     // 角色名称
	ParentId     string                 `json:"parentId"`     // 父角色ID
	Level        int                    `json:"level"`        // 层级
	OperatorId   string                 `json:"operatorId"`   // 操作人ID
	OperatorName string                 `json:"operatorName"` // 操作人名称
	Extra        map[string]interface{} `json:"extra"`        // 额外信息
}

// RoleDeletedPayload 角色删除载荷
type RoleDeletedPayload struct {
	RoleId         string                 `json:"roleId"`         // 角色ID
	RoleCode       string                 `json:"roleCode"`       // 角色代码
	RoleName       string                 `json:"roleName"`       // 角色名称
	DeleteStrategy string                 `json:"deleteStrategy"` // 删除策略（forbid/cascade/promote）
	AffectedRoles  []string               `json:"affectedRoles"`  // 受影响的角色ID列表
	AffectedUsers  []string               `json:"affectedUsers"`  // 受影响的用户ID列表
	OperatorId     string                 `json:"operatorId"`     // 操作人ID
	OperatorName   string                 `json:"operatorName"`   // 操作人名称
	Extra          map[string]interface{} `json:"extra"`          // 额外信息
}

// UserRoleChangedPayload 用户角色变更载荷
type UserRoleChangedPayload struct {
	UserId       string                 `json:"userId"`       // 用户ID
	Username     string                 `json:"username"`     // 用户名
	AddedRoles   []string               `json:"addedRoles"`   // 新增的角色ID列表
	DeletedRoles []string               `json:"deletedRoles"` // 删除的角色ID列表
	CurrentRoles []string               `json:"currentRoles"` // 当前所有角色ID列表
	OperatorId   string                 `json:"operatorId"`   // 操作人ID
	OperatorName string                 `json:"operatorName"` // 操作人名称
	Extra        map[string]interface{} `json:"extra"`        // 额外信息
}


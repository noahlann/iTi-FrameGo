package consts

// 角色相关常量
const (
	SuperAdminRoleCode = "SUPERADMIN" // 超级管理员角色编码
)

// 数据权限范围
const (
	DataScopeAll        = "all"          // 全部数据
	DataScopeDept       = "dept"         // 本部门数据
	DataScopeDeptAndSub = "dept_and_sub" // 本部门及下级部门
	DataScopeSelf       = "self"         // 仅本人数据
	DataScopeCustom     = "custom"       // 自定义部门
)

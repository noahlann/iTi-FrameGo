# iTi-FrameGo 统一权限架构设计稿

## 摘要
- 采用单一混合模型，不再在 `RBAC / ABAC / Casbin` 之间做“二选一”切换：`RBAC` 负责主体授权骨架，`角色继承` 负责权限聚合，`role-menu` 负责导航，`resource+action` 负责动作权限，`ABAC + data scope` 负责条件与数据边界。
- 不引入 `Casbin` 作为核心依赖，改为内建 `Authorizer` 库，放在 `library` 中，默认可用、接口可扩展。
- 保留 `GET /user` 与 `GET /menu/user-menu-tree` 作为前端主入口；`/user` 直接返回角色与权限快照，`/menu/user-menu-tree` 只负责导航树。
- `sys_menu` 回归“导航”语义，不再承担权限点职责；`button` 与 `authCode` 从菜单领域移除。
- 方案参考 `RuoYi` 的角色/菜单/数据权限思路、`Sa-Token` 的角色+权限双判断方式、`Gin-Vue-Admin` 的菜单与接口权限分离方式，并统一覆盖这几类真实业务：后台导航、页面动作控制、接口访问、本人/本部门/子部门数据、审批状态限制、租户隔离。

## 核心模型
- `User` 只绑定 `Role / Dept / Post`，不在核心设计中做“用户直绑权限”；特殊个例通过特殊角色解决。
- `Role` 是唯一授权载体，保留层级继承；用户的有效角色集 = 直绑角色 + 祖先角色。
- `Menu` 只表示导航节点，保留 `role-menu` 直绑关系。某用户菜单树的计算规则固定为：`有效角色` -> `role-menu` 并集 -> `启用菜单` -> `补齐祖先目录` -> `构建树`。菜单过滤绝不从 permission code 反推。
- `Resource` 升级为统一“资源动作定义”注册表，继续承担当前 `sys_resources` 的角色，但语义明确为“权限点定义”。一个权限点必须显式包含：
  - `code`：固定格式 `module:resource:action`
  - `module`
  - `resource`
  - `action`
  - `matchType`：`api | action`
  - `path/method`：仅 `api` 型需要
  - `source`：`route | manual`
- `action` 是后端通用动作，不是前端按钮概念。前端可以把同一权限码用于按钮、卡片、标签页、表格列、表单项等任意 UI 元素，但后端只建模“动作权限点”。
- `RoleResourceGrant` 作为核心授权表，沿用 `sys_role_resource`，但字段必须升级为：
  - `role_id`
  - `resource_code`
  - `effect`：`allow | deny`
  - `condition`：结构化规则 JSON
  - `condition_expr`：高级表达式
  - `scope_mode`：`inherit | all | dept | dept_and_sub | self | custom`
  - `scope_value`：JSON，自定义部门集、自定义 owner 字段等
- `Role` 保留默认 `data_scope`，并新增 `data_scope_value` JSON。`role_resource` 上的 `scope_mode/scope_value` 可覆盖角色默认数据范围，用于“某角色整体是部门权限，但某个动作仅本人可见”这类场景。
- `Dept / Post` 不作为授权载体，而是 `SubjectContext` 的属性来源，供数据范围和 ABAC 使用。
- 多租户基础规则固定为：
  - `menu` 与 `resource` 定义可为全局字典；
  - `user / role / dept / post / role-menu / role-resource` 均带 `tenant_id`；
  - 普通角色永远受租户边界约束；
  - 平台超管可跨租户，租户管理员仅在本租户内放行。

## 授权判定与库接口
- 新增统一 `Authorizer`，放在 `library`，不依赖 Casbin，核心职责只有五件事：构建主体上下文、做角色判断、做权限判断、做条件判定、解析数据范围。
- 对外接口固定为：

```go
type SubjectContext struct {
    UserID    string
    TenantID  string
    RoleCodes []string
    DeptIDs   []string
    PostIDs   []string
    IsSuper   bool
}

type AuthRequest struct {
    PermissionCode string
    ObjectAttrs    map[string]any
    EnvAttrs       map[string]any
}

type Decision struct {
    Allowed   bool
    Effect    string
    ScopeMode string
    ScopeData map[string]any
}

type Authorizer interface {
    Snapshot(ctx context.Context, userID string) (*AuthSnapshot, error)
    HasRole(ctx context.Context, subject *SubjectContext, roles ...string) bool
    HasPermission(ctx context.Context, subject *SubjectContext, codes ...string) bool
    Authorize(ctx context.Context, subject *SubjectContext, req *AuthRequest) (*Decision, error)
    FilterMenus(ctx context.Context, subject *SubjectContext) ([]*MenuNode, error)
    ResolveDataScope(ctx context.Context, subject *SubjectContext, code string, object map[string]any) (*Decision, error)
}
```

- 判定顺序固定为：`租户边界` -> `平台超管/租户超管` -> `显式 deny` -> `allow grant` -> `无命中即拒绝`。
- 多角色合并规则固定为：
  - 菜单：并集
  - 权限：`allow` 并集
  - 条件：同一权限多条 `allow` 规则按 `OR`
  - `deny`：全局优先
  - 数据范围：`all > custom(部门并集) > dept_and_sub > dept > self`
- `ABAC` 采用“结构化规则 + 表达式”的双层模型：
  - `condition` 处理高频通用规则，如 `subject.deptIds contains resource.deptId`、`resource.ownerId == subject.userId`、`resource.status in ['draft','reject']`
  - `condition_expr` 处理复杂组合表达式
  - 最终规则 = `condition AND condition_expr`
- 表达式可用变量只允许：
  - `subject.*`：用户、角色、部门、岗位、租户
  - `object.*`：业务对象属性，必须由服务端加载后传入
  - `env.*`：请求方法、路径、IP、时间等可信环境信息
  - 不允许直接信任任意请求参数；需要白名单才能进入 `env/request` 上下文
- 中间件只做“路由级权限点”放行，不做记录级 ABAC。涉及具体业务对象时，必须在 service/logic 中显式调用 `Authorize(...ObjectAttrs...)`，避免把 `ownerId/deptId/status` 这类敏感判断交给前端或 URL 参数。

## 接口与管理端契约
- `GET /user` 保持路径不变，但正式承担“权限快照”职责，返回内容至少包含：
  - 基础用户信息
  - `roles` 或 `roleCodes`
  - `permissions`
  - `deptIds`
  - `postIds`
  - `tenantId`
  - `homePath`
- `GET /user` 返回的 `permissions` 必须来自 `role-resource` 的有效授权结果，不能再从 `menu.authCode` 推导。
- `GET /menu/user-menu-tree` 保持路径不变，只返回导航树，不再包含 `authCode`，也不再存在 `button` 节点。
- `sys_menu` 的公开管理 DTO 要同步调整：
  - 移除 `authCode`
  - 移除 `button` 类型
  - `type` 只保留导航语义，如 `catalog | menu | external`
- `sys_resource` 管理接口继续保留，但语义改为“资源动作权限定义管理”：
  - `route` 型权限由后端基于 `g.Meta perm` 自动收集/同步
  - `manual` 型权限用于页面动作、业务动作、非路由型能力点
- `role` 管理接口继续作为授权主入口，但请求/响应模型改为：
  - `menuIds []string`
  - `resourceGrants []RoleResourceGrantDTO`
  - `dataScope`
  - `dataScopeValue`
- 管理端必须具备的能力固定为：
  - 菜单管理：树结构、路由元数据、目录补齐、首页配置
  - 资源动作管理：API 自动收集、手工动作点、启停、分组
  - 角色管理：基础信息、继承关系、菜单授权、动作授权、数据范围
  - 用户管理：绑定角色/部门/岗位
  - 授权模拟：输入用户/角色 + 权限码 + 对象属性，返回允许/拒绝及命中规则
- 前端 `apps/web-go-admin` 的初始化流程固定为：
  - 登录成功后只请求 `GET /user`
  - 将 `roles` 与 `permissions` 缓存进 store
  - 路由守卫再请求 `GET /menu/user-menu-tree` 生成动态菜单/路由
  - `v-access:role` 继续使用角色
  - `v-access:code` 继续使用权限码
  - 不引入 `batch-can` 作为初始化步骤
- 记录级“按钮是否可点”这类场景，不通过全局 `batch-can` 解决。应由业务列表接口直接返回行级 flags，或由业务页按需调用单独的授权判断接口。

## 事件、缓存与一致性
- 事件不做复杂 outbox/revision 设计，默认只承担“提交后缓存失效 + 审计记录”职责。
- 需要发布的领域事件固定为：
  - `UserRolesChanged`
  - `RoleMenusChanged`
  - `RoleResourcesChanged`
  - `RoleDataScopeChanged`
  - `MenuChanged`
  - `ResourceChanged`
  - `DeptChanged`
  - `PostChanged`
- 写流程固定为：`事务提交成功` -> `同步发布事件` -> `失效受影响用户/角色快照缓存`。
- 默认缓存对象固定为 `AuthSnapshot`，内容包括：角色码、权限码、数据范围摘要、首页路径。前端缓存仅用于 UI，后端每次鉴权仍以服务端快照为准，因此不会因前端缓存导致越权。

## 测试场景
- 菜单树：单角色、多角色、祖先目录补齐、禁用菜单过滤、跨租户菜单不可见。
- `/user`：权限码来自角色授权而非菜单；角色继承后权限正确展开；`homePath` 正确落到第一个可达菜单。
- 路由鉴权：`g.Meta perm` 生效；无权限拒绝；超管放行；租户越界拒绝。
- 前端权限：`v-access:role` 与 `v-access:code` 都可直接使用 `/user` 返回结果，不依赖 `/user/codes`。
- ABAC：本人、同部门、部门及子部门、自定义部门、审批状态、租户边界、显式 deny 优先。
- 多角色合并：菜单并集、权限并集、条件 OR、deny 覆盖 allow。
- 管理变更：修改角色菜单、角色权限、角色数据范围、用户角色后，缓存必须失效，下一次 `/user` 与接口鉴权立即体现。

## 默认项与实现约束
- 不使用 Casbin。
- 不拆 `v1/v2`，一次性采用统一混合模型。
- `role-menu` 保留为菜单过滤唯一主链路。
- `menu` 不再承载 `permission_code/authCode/button` 语义。
- `resource+action` 是统一权限点定义模型，前端是否把它渲染为按钮只是消费方式，不是后端模型。
- 核心只支持“角色授权”，不做“用户直绑权限”；确需例外时通过特定角色表达。
- `g.Meta perm` 继续作为 API 权限点声明入口，自动收集进资源动作注册表。

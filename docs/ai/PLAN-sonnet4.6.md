PLAN.md 设计分析与改进建议                                      
                                                                                                           
  一、总体评价                                                                                             

  该方案整体思路清晰，覆盖了主流企业权限场景。但结合你项目的现有代码基础，存在若干值得商榷的设计决策。

  ---
  二、值得肯定的部分

  ┌────────────────────────────────┬────────────────────────────────────────────────────┐
  │             设计点             │                        评价                        │
  ├────────────────────────────────┼────────────────────────────────────────────────────┤
  │ menu 与 resource 职责分离      │ 正确，当前 SysMenu.AuthCode 的存在确实造成职责混乱 │
  ├────────────────────────────────┼────────────────────────────────────────────────────┤
  │ resource+action 作为统一权限点 │ 与现有 SysResources 表结构高度契合，迁移成本低     │
  ├────────────────────────────────┼────────────────────────────────────────────────────┤
  │ AuthSnapshot 缓存模型          │ 合理，避免每次请求走 DB                            │
  ├────────────────────────────────┼────────────────────────────────────────────────────┤
  │ 判定顺序明确 deny > allow      │ 正确，是企业级权限系统的基本原则                   │
  ├────────────────────────────────┼────────────────────────────────────────────────────┤
  │ 菜单树计算规则固定化           │ 消除了当前常见的"菜单过滤逻辑分散"问题             │
  └────────────────────────────────┴────────────────────────────────────────────────────┘

  ---
  三、存在问题与更好的设计建议

  问题 1：完全弃用 Casbin 的代价被低估

  Plan 的立场：不使用 Casbin，自建 Authorizer。

  实际情况：

  - 项目已有完整的 Casbin 适配器 + RBAC3 模型配置，SyncRoleResourcesToCasbin
  在启动时同步策略，RegisterCustomFunctions 支持扩展。
  - Casbin 提供的不只是策略存储，还有角色继承展开（g
  类型策略）和路径模式匹配（keyMatch2），这些手写成本不低。
  - Plan 中的 condition_expr 高级表达式判定，正是 Casbin 自定义函数扩展所擅长的场景。

  更好的设计：保留 Casbin 作为角色继承 + 基础策略引擎，在其上封装 Authorizer
  接口。条件判断、数据范围部分通过 RegisterCustomFunctions 扩展。既有接口抽象，又不重造轮子：

  // 保留 casbin 内核，对外暴露统一接口
  type Authorizer interface {
      Authorize(ctx, subject, req) (*Decision, error)
      ResolveDataScope(ctx, subject, code, obj) (*Decision, error)
  }
  // 内部实现委托给 casbin.Enforcer + 自定义函数

  ---
  问题 2：SubjectContext 缺少构建时机的明确说明

  问题：Plan 定义了 SubjectContext 结构，但没说它由谁在何时构建注入。你的项目中 FullUserModel 通过
  token.GetFullUser(ctx) 从 token 中间件注入，TenantID 的来源完全没有提及。

  更好的设计：明确 SubjectContext 由 TokenMiddleware 构建并写入 ctx，与现有中间件链对齐：

  TokenMiddleware  → 构建 SubjectContext 写入 ctx（含 TenantID）
  AuthMiddleware   → 验证登录态
  PermissionFilter → 从 ctx 取 SubjectContext → 调 Authorizer.Authorize()

  这样 TenantID 从 token payload 或 user 表取一次，全链路复用，不需要每次鉴权时重新查询。

  ---
  问题 3：condition_expr 字段定义模糊，无法落地

  Plan 定义：condition_expr: 高级表达式

  问题：

  - 未定义表达式语言（CEL？govaluate？自研？）
  - 未定义运行时变量绑定规则（ObjectAttrs 哪些字段可用？）
  - 未说明与 condition JSON 字段的优先级关系

  这是"设计了但没设计完"的字段，投产前必须明确，否则成为难以测试的黑盒。

  更好的设计：阶段一仅实现 condition 结构化 JSON（如
  {"field":"dept_id","op":"eq","value":"$subject.dept_id"}），condition_expr
  字段数据库预留但代码不实现，等业务真正需要复杂表达式再引入 CEL。避免过早引入表达式引擎依赖。

  ---
  问题 4：scope_mode=inherit 与 Role.DataScope 的语义关系未厘清

  现状：SysRole 表上已有 DataScope string 字段（见 sys_role.go:20）。

  问题：RoleResourceGrant.scope_mode=inherit 等价于"不覆盖，使用角色级 DataScope"，但 Plan 没有明确：
  - Role.DataScope 的值域与 scope_mode 枚举是否统一？
  - Role.DataScope 是否要改造为与 scope_mode 同枚举，以消除语义漂移？

  更好的设计：明确两层优先级规则并统一值域：

  resource 级 scope_mode（非 inherit）> role 级 data_scope > 系统默认 all

  将 Role.DataScope 的枚举值与 scope_mode 完全对齐，inherit 仅出现在 RoleResourceGrant 层。

  ---
  问题 5：缓存失效在角色继承场景下存在雪崩风险

  Plan 的方案：事件触发 → 失效受影响用户/角色快照缓存。

  问题：修改祖先角色的资源授权，会影响所有子角色的全部用户。租户用户量大时，遍历并失效所有受影响用户的缓存
  会产生大量 Redis 操作，甚至触发缓存雪崩。

  更好的设计：按角色粒度缓存权限快照，用户鉴权时动态合并其所有角色的快照：

  cache key:  auth:role:{role_id}:snapshot
  用户鉴权:   合并 user 所有 role_id 的 snapshot → deny > allow 合并
  角色变更:   只失效一个 role key，不需要遍历用户

  角色变更只失效一个 key，彻底规避雪崩。用户角色变更时失效 user 的角色列表缓存即可。

  ---
  问题 6：SysMenu.AuthCode 字段变更是破坏性迁移，Plan 未提供路径

  现状：sys_menu 表上存在 auth_code 字段（见 sys_menu.go:22），且前端可能有存量依赖。

  问题：Plan 说"menu 不再承载 authCode 语义"，但没有提供：
  - 存量数据如何迁移
  - 前端依赖 authCode 的代码如何过渡
  - 字段是直接删除还是废弃保留

  这是破坏性变更，在 Plan 中完全缺失迁移方案。

  更好的设计：
  1. auth_code 字段加 deprecated 注释，暂不删除
  2. 新增 resource_code 字段作为替代（可选，用于菜单与资源点的松耦合关联）
  3. 前端先同步读新字段，稳定后再清理 auth_code

  ---
  四、设计遗漏项

  ┌─────────────────────────────────────────────┬──────────────────────────────────────────────────────┐
  │                   遗漏点                    │                         影响                         │
  ├─────────────────────────────────────────────┼──────────────────────────────────────────────────────┤
  │ sys_user_dept 支持多部门，dept_and_sub      │ 数据范围 SQL 生成逻辑不完整                          │
  │ 数据范围如何处理多主部门                    │                                                      │
  ├─────────────────────────────────────────────┼──────────────────────────────────────────────────────┤
  │ GET /user 返回全量 permissions 的性能边界   │ 权限码数量大时响应体膨胀，需分页或按模块拆分         │
  ├─────────────────────────────────────────────┼──────────────────────────────────────────────────────┤
  │ matchType:                                  │ Plan 只说前端消费，没说后端如何在 service 层主动调用 │
  │ action（非路由型）的后端主动校验入口        │                                                      │
  ├─────────────────────────────────────────────┼──────────────────────────────────────────────────────┤
  │ 超管标识 IsSuper 的判断依据                 │ 是角色 code 硬编码（如现有                           │
  │                                             │ consts.SuperAdminRoleCode）还是 user 表字段？需统一  │
  ├─────────────────────────────────────────────┼──────────────────────────────────────────────────────┤
  │ 权限拒绝事件写审计日志                      │ 项目有完整审计系统，PermissionFilter                 │
  │                                             │ 的拒绝事件理应接入 AuditLog                          │
  ├─────────────────────────────────────────────┼──────────────────────────────────────────────────────┤
  │ 多端登录（X-Token-Name 机制）与 TenantID    │ 不同端是否属于不同租户需明确                         │
  │ 的关系                                      │                                                      │
  └─────────────────────────────────────────────┴──────────────────────────────────────────────────────┘

  ---
  总结

  Plan 的核心方向正确：menu/resource 职责分离、角色为唯一授权载体、deny 优先、AuthSnapshot
  缓存。主要问题集中在：

  1. 弃用 Casbin 的成本被低估，保留并封装比重写划算
  2. SubjectContext 构建时机和 TenantID 来源没有与现有 token 体系对接
  3. condition_expr 过早设计，阶段一不应实现
  4. 缓存失效粒度应从用户粒度改为角色粒度
  5. 破坏性字段变更缺乏迁移路径
# 数据访问与 ORM

GoFrame 的数据访问层基于 `gdb` ORM，配合 `gf gen dao` 自动生成 DAO/Entity/DO，提供高效、安全的数据库操作体验。

## 核心概念

- **DAO（Data Access Object）**：封装 CRUD 操作，位于 `internal/dao`。
- **Entity**：结构体映射数据库记录，对应 `internal/model/entity`。
- **DO（Data Object）**：写操作结构体，通常用于条件构造。
- **Service/Logic**：调用 DAO，执行业务逻辑。

## 数据源配置

- 在 `manifest/config/config.yaml` 或环境文件中配置 `database` 节点：

  ```yaml
  database:
    default:
      link: "mysql:root:123456@tcp(127.0.0.1:3306)/demo"
      debug: true
      charset: "utf8mb4"
      maxIdle: 10
      maxOpen: 100
  ```

- 支持多数据源（命名分组）、读写分离、链式主从。
- 支持 MySQL、PostgreSQL、SQLite、SQL Server、Oracle、MongoDB 等。

## ORM 特性

- 链式操作：`dao.User.Ctx(ctx).Where("id", 1).Scan(&entity)`.
- 自动字段映射：驼峰与下划线互转，支持结构体标签 `gconv`.
- 事务：`g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {...})`.
- 软删除、乐观锁：通过字段标签与 Hook 实现。
- 字段助手：`dao.User.Columns()` 获取列常量。

## 查询模式

- **结构体扫描**：`Scan`, `ScanList` 支持嵌套、联合。
- **原生 SQL**：`Model` + `WhereBuilder` 或 `Raw` 执行。
- **分页**：`Model.Page(page, size)` 返回分页数据与总数。
- **联合与子查询**：`Model.LeftJoin`, `Model.SubQuery`.
- **数据校验**：结合 `gvalid` 对写入数据规范校验。

## 代码生成

- `gf gen dao` 根据数据库自动生成 DAO/Entity/DO。
- 支持注释同步、字段标签、结构体命名统一。
- 可通过 `removePrefix`、`prefix` 调整命名，`jsonCase` 控制序列化。
- `gf gen service` + `gf gen logic` 进一步生成 Service/Logic 模板。

## 性能与调试

- 开启 `debug` 日志查看 SQL。
- 使用 `SetDryRun(true)` 模式调试 SQL 拼接。
- 结合连接池配置、索引、缓存提升性能。

## 进阶能力

- `gdb` Adapter：自定义驱动，连接非标准数据源。
- 数据分片：通过自定义 DAO 逻辑实现分表。
- 缓存：配合 `gcache` 或 Redis 实现查询缓存。
- 多租户：使用 `Ctx` 注入租户 ID，结合中间件或数据库 View。

更多内容参考官方 ORM 文档：<https://goframe.org/preface>.*** End Patch


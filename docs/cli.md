# GoFrame CLI (`gf`) 指南

GoFrame 提供的 `gf` 命令行工具贯穿项目的创建、开发、构建与发布流程，是框架生产力的核心组成部分。本指南整理了常用命令、参数及最佳实践，结合官方文档 <https://goframe.org/docs/cli>。

## 安装与升级

- 安装：`go install github.com/gogf/gf/v2/cmd/gf@latest` 或下载预编译二进制。
- 升级框架与 CLI：`gf up` 支持同时升级并修复兼容性问题。
- 版本查看：`gf -v` / `gf version` 显示 CLI 与框架版本。

## 项目生命周期命令

- `gf init`：创建新项目。v2 起模板内置于二进制，可选单仓/大仓结构。
- `gf run`：自动编译运行，监视 Go 文件变化以实现类热更新。
- `gf build`：交叉编译，输出携带 Go/GoFrame/Git 信息的可执行文件。
- `gf docker`：基于当前项目生成镜像，推荐配合 `gf build`、`gf gen enums`、`Makefile`。
- `gf pack`：将文件/目录打包为资源文件或 Go 源码，支持与 build 联合使用。
- `gf install`：将 `gf` 安装到系统路径（可能需要管理员权限）。

## 代码生成（`gf gen`）

- `gf gen dao`：按数据库元信息生成 DAO、Entity、Do、Service 接口。
- `gf gen service`：根据 `internal/service` 接口生成 `internal/logic` 模板。
- `gf gen model`：生成数据模型与校验结构体。
- `gf gen pb`：生成 protobuf 及 gRPC 相关代码。
- 命令支持通过 `hack/config.yaml` 或 `manifest/config` 自定义参数，命令行参数优先级更高。

常见参数：

- `--tables/-t` 指定表；`--group` 指定数据库配置分组。
- `--removePrefix` 统一移除表名前缀；`--descriptionTag` 输出列注释。
- `--overwrite` 控制是否覆盖已有文件，结合 Git 管理增量修改。

## 配置与调试

- 支持配置文件 `hack/config.yaml`，示例：

  ```yaml
  gfcli:
    gen:
      dao:
      - link: "mysql:root:123456@tcp(127.0.0.1:3306)/test"
        tables: "user"
        removePrefix: "gf_"
  ```

- 调试模式：任意命令加 `--debug` 输出内部执行日志，有助于定位问题。

## 工程协作建议

- 将 `gf` 放入 CI/CD 流程：如 `gf gen dao` + 单元测试 + `gf build`。
- 使用 `gf run` 结合 `task`/`Makefile` 处理开发环境命令统一。
- 通过 `.gf/config.yaml` 或环境变量注入敏感配置，避免硬编码凭证。
- 针对多模块项目，善用 `--module`、`--path` 限制命令作用范围。

## 常见问题

- **命令找不到**：检查 GOPATH/bin 是否加入 PATH；Windows 需新开终端。
- **生成代码覆盖**：善用 Git 查看差异，必要时通过 `--clear` 清理旧文件。
- **跨平台构建失败**：确保依赖的 CGO、系统库已配置；可使用 Docker 统一构建环境。

更多命令细节可随时执行 `gf COMMAND -h` 查看最新帮助。*** End Patch


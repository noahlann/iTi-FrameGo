# iTi-FrameGo

> 基于 GoFrame V2 的快速开发框架

## 技术栈

|组件|技术选型|说明|
|---|---|---|
|Web框架|GoFrame v2|企业级 Go 框架|
|权限控制|Casbin|RBAC3 + 条件表达式|
|Token管理|Sa-Token-Go|多端登录、Token管理|
|数据库|MySQL|主数据存储|
|缓存|Redis|Token存储、缓存|


## 目录结构

```shell
iTi-FrameGo/
├── api/                    # API 定义层（请求/响应结构体）
│   ├── api/               # 前台 API
│   └── system/            # 后台管理 API
├── internal/
│   ├── cmd/               # 命令入口（HTTP服务启动）
│   ├── consts/            # 常量定义
│   ├── controller/        # 控制器层
│   ├── dao/               # 数据访问层
│   ├── global/            # 全局变量和路由管理
│   ├── library/           # 核心库
│   │   ├── casbin/        # Casbin 权限控制
│   │   ├── permission/    # 权限收集器
│   │   └── token/         # Token 管理（Sa-Token）
│   ├── logic/             # 业务逻辑层
│   │   ├── middleware/    # 中间件
│   │   └── system/        # 系统业务逻辑
│   ├── model/             # 数据模型
│   ├── router/            # 路由注册
│   └── service/           # 服务接口层
└── manifest/config/       # 配置文件
```


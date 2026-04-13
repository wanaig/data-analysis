# 项目导读（新手版）

本文档用于快速理解这个仓库的目录结构、代码分层、请求执行链路，以及本地如何运行与调试。

## 1. 项目是做什么的

这是一个“医院血糖数据分析”后端服务，提供多个统计接口，例如：

- 在管概览统计
- 病人结构统计（性别、年龄）
- 病区预警排行
- 血糖分析占比
- 异常患者面板

技术栈：Go + Gin + GORM + PostgreSQL。

## 2. 目录结构和职责

- `main.go`
  - 程序入口。
  - 负责读取配置、连接数据库、组装依赖、注册路由并启动 HTTP 服务。

- `internal/config/`
  - 配置加载模块。
  - 从环境变量读取端口、数据库 DSN、时区、血糖阈值等。

- `internal/database/`
  - 数据库初始化模块。
  - 创建 GORM 的 PostgreSQL 连接并配置连接池。

- `internal/apperror/`
  - 统一业务错误模块。
  - 定义错误码、错误结构体和封装方法。

- `internal/middleware/`
  - Gin 中间件。
  - 当前提供 `traceId` 注入，便于链路追踪与日志定位。

- `internal/response/`
  - 统一响应格式。
  - 成功和失败都走同一套响应结构：`code/message/data/traceId`。

- `internal/dataanalysis/`
  - 核心业务模块（最重要）。
  - `routes.go`：注册数据分析相关路由。
  - `types.go`：请求参数结构、响应结构、业务常量。
  - `models.go`：GORM 模型与数据库表映射。
  - `handler.go`：HTTP 参数绑定、服务调用、错误转换。
  - `service.go`：业务规则（日期解析、默认值、校验）。
  - `repository.go`：统计查询、聚合计算、通用工具函数。
  - `repository_panels.go`：异常患者面板相关 SQL 查询。

- `sql/`
  - `001_create_tables.sql`：建表脚本。
  - `002_create_indexes.sql`：索引脚本。

- `data_analysis_integration_test.go`
  - 集成测试。
  - 使用 testcontainers 启动真实 PostgreSQL，导入 SQL，插入测试数据，再调用 HTTP 接口断言结果。

- `api.md`
  - API 详细文档（入参、出参、错误码、示例）。

## 3. 分层架构怎么串起来

请求链路（从上到下）：

1. 路由层（`routes.go`）
2. Handler 层（`handler.go`）
3. Service 层（`service.go`）
4. Repository 层（`repository*.go`）
5. PostgreSQL

可以记成一句话：

- **路由找入口，Handler 收参数，Service 管规则，Repository 查数据。**

## 4. 一次请求是如何执行的（以 `/overview` 为例）

1. 客户端请求 `/api/v1/data-analysis/overview`。
2. 中间件生成或透传 `X-Trace-Id`。
3. Handler 绑定 query 参数并做基础校验。
4. Service 校验医院是否存在，解析 `statDate`，计算当天时间范围。
5. Repository 查询多张表得到统计结果。
6. Response 模块按统一格式返回 JSON。

## 5. 关键业务规则（你最需要先理解）

- 时间范围统一使用“左闭右开”：`[dayStart, dayEnd)`。
- 绝大多数接口都先校验医院是否存在，不存在返回 `40401`。
- 日期不传时默认当天（基于 `APP_TIMEZONE`）。
- 血糖高低和严重程度阈值来自配置（环境变量），不是写死在代码里。
- 面板类型支持逗号分隔，非法值会返回枚举错误。

## 6. 数据库表关系（简化理解）

- 一个医院（`hospitals`）有多个病区（`wards`）。
- 一个病区有多个患者（`patients`）。
- 患者有多条血糖记录（`glucose_records`）。
- 预警事件记录在 `warning_events`。

## 7. 本地运行步骤

### 7.1 准备 PostgreSQL

你可以本地装 PostgreSQL，或者用 Docker 启动一个。

### 7.2 建表与索引

按顺序执行：

1. `sql/001_create_tables.sql`
2. `sql/002_create_indexes.sql`

### 7.3 设置环境变量（示例）

```bash
export SERVER_PORT=8080
export APP_TIMEZONE=Asia/Shanghai
export POSTGRES_DSN='host=127.0.0.1 user=postgres password=postgres dbname=data_analysis port=5432 sslmode=disable TimeZone=Asia/Shanghai'

export GLUCOSE_HIGH_THRESHOLD=10.0
export GLUCOSE_LOW_THRESHOLD=3.9
export GLUCOSE_HIGH_MODERATE=13.9
export GLUCOSE_HIGH_SEVERE=16.7
export GLUCOSE_LOW_MODERATE=3.3
export GLUCOSE_LOW_SEVERE=2.8
```

### 7.4 启动服务

```bash
go run .
```

默认监听：`http://localhost:8080`。

## 8. 如何快速开始读代码

建议阅读顺序：

1. `main.go`（先看系统怎么启动）
2. `internal/dataanalysis/routes.go`（看有哪些接口）
3. `internal/dataanalysis/handler.go`（看每个接口入口）
4. `internal/dataanalysis/service.go`（看业务规则）
5. `internal/dataanalysis/repository.go` 与 `repository_panels.go`（看 SQL/统计逻辑）
6. `data_analysis_integration_test.go`（看真实调用示例与预期结果）

## 9. 常见问题

- 为什么有些接口默认统计“当天”？
  - 因为 Service 层里对空日期做了兜底处理。

- 为什么要返回 `traceId`？
  - 方便日志追踪同一次请求，定位问题更快。

- 为什么同时有 HTTP 状态码和业务 `code`？
  - HTTP 状态码表示协议层结果；业务 `code` 表示业务语义，前端更容易统一处理。

## 10. 下一步建议

- 先跑一次集成测试，建立“接口结果长什么样”的直觉。
- 再挑一个接口（如 `/overview`）从 Handler 一路跟到 Repository，完整走一遍。
- 最后再改一个小需求（如新增一个筛选条件），巩固分层修改思路。

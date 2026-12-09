# Exporter 脚手架实施计划

## 1. 目标与范围

在 `github.com/tiamxu/kit/exporter` 中提供可复用的 Go Exporter 框架，支持：

- 注册一个或多个 Collector。
- 暴露 Prometheus 指标和健康检查端点。
- 控制采集超时与最大并发数。
- 隔离采集错误、超时和 panic。
- 独立启动或挂载到已有 HTTP 服务。

不包含 Nacos、Redis 等具体采集逻辑，也不处理 CLI、YAML 或环境变量解析。

## 2. 文件清单

新增：

- `exporter/collector.go`：Collector 接口。
- `exporter/config.go`：配置、默认值和校验。
- `exporter/adapter.go`：采集适配、超时、并发、异常隔离和自监控。
- `exporter/exporter.go`：注册、HTTP Handler 和服务生命周期。
- `exporter/config_test.go`、`exporter/exporter_test.go`：功能测试。
- `exporter/example_test.go`：公开 API 示例。

修改：

- `go.mod`、`go.sum`：加入 Prometheus Go 客户端。
- `README.md`、`doc/设计文档.md`：补充模块说明。

## 3. 实施任务

### 任务一：配置

- 定义 `Config` 和 `DefaultConfig`。
- 校验监听地址、端点路径、超时和并发数。
- Go Runtime 与 Process 指标默认关闭。

### 任务二：Collector 注册

- 定义 `Collector` 接口。
- 使用私有 `prometheus.Registry`。
- 拒绝 nil、空名称和重复名称。

### 任务三：采集控制

- 为每次采集设置 Context 超时。
- 使用共享 semaphore 限制最大并发数。
- 捕获 error、timeout 和 panic；失败时丢弃本次业务指标。
- 输出 Collector 自监控指标。

### 任务四：HTTP 生命周期

- 提供 `Handler()`、`Start()` 和 `Shutdown(ctx)`。
- 默认暴露 `/metrics` 和 `/healthz`。
- 支持自定义端点和 HTTP 超时配置。

### 任务五：示例与文档

- 提供可编译的 Collector 示例。
- 更新 README、总体设计文档和 Exporter 设计文档。
- 执行模块测试、静态检查和变更检查。

## 4. 验收标准

- Collector 注册、成功采集、错误、超时、panic 和并发限制均有测试覆盖。
- `/metrics` 可输出业务指标及 `exporter_collector_success`、`exporter_collector_duration_seconds`、`exporter_collector_errors_total`、`exporter_collector_timeouts_total`。
- `/healthz` 返回 Exporter 进程存活状态，不探测外部数据源。
- Collector 必须响应 `context.Context` 取消。
- 不使用包级可变全局状态，不修改无关模块。

## 5. 验证

```bash
go test -count=1 ./exporter
go vet ./exporter
git diff --check
```

项目全量测试若出现既有失败，只记录命令、包名和证据，不修改无关模块。不执行提交、推送或部署。

当前验证：以上三项均已通过。

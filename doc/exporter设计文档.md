# Exporter 脚手架设计

## 1. 定位与边界

`kit/exporter` 提供通用 Go Exporter 运行框架，负责 Collector 注册、Prometheus 指标暴露、超时、并发、异常隔离和 HTTP 生命周期。

脚手架不处理具体数据源，不负责 CLI、配置文件、业务指标命名和告警规则。Nacos、Redis 等采集逻辑由业务项目实现。

## 2. 核心接口

```go
type Collector interface {
	Name() string
	Describe(chan<- *prometheus.Desc)
	Collect(context.Context) ([]prometheus.Metric, error)
}

func New(cfg Config) (*Exporter, error)
func (e *Exporter) Register(collector Collector) error
func (e *Exporter) Handler() http.Handler
func (e *Exporter) Start() error
func (e *Exporter) Shutdown(ctx context.Context) error
```

约束：

- Collector 名称必须唯一。
- `Describe` 和 `Collect` 必须并发安全。
- `Collect` 必须响应 Context 取消。
- 采集失败、超时或 panic 时，本次业务指标整体丢弃。
- 指标直接使用 `prometheus.Metric`，支持 Counter、Gauge、Histogram、Summary 和 Untyped。

## 3. 配置

| 配置 | 默认值 | 说明 |
|---|---|---|
| `Address` | `:9108` | 监听地址 |
| `MetricsPath` | `/metrics` | 指标端点 |
| `HealthPath` | `/healthz` | 存活检查端点 |
| `CollectorTimeout` | `10s` | 等待并发名额和实际采集的总超时 |
| `MaxConcurrency` | `4` | 最大并发 Collector 数 |
| `ReadHeaderTimeout` | `5s` | HTTP Header 超时 |
| `ReadTimeout` | `15s` | HTTP 读取超时 |
| `WriteTimeout` | `15s` | HTTP 写入超时 |
| `IdleTimeout` | `60s` | HTTP 空闲超时 |
| `EnableGoMetrics` | `false` | Go Runtime 指标 |
| `EnableProcessMetrics` | `false` | 进程指标 |

具体数据源配置由各 Collector 独立定义。

## 4. 模块结构

```text
exporter/
├── collector.go      # Collector 接口
├── config.go         # 配置与校验
├── adapter.go        # 采集隔离与自监控
├── exporter.go       # 注册、HTTP 与生命周期
├── config_test.go
├── exporter_test.go
└── example_test.go
```

每个 Exporter 使用独立 `prometheus.Registry`，不污染全局注册器。`Handler` 可挂载到已有 HTTP 服务，`Start` 用于独立运行。

## 5. 采集流程

```text
Prometheus 请求 /metrics
        ↓
按 MaxConcurrency 执行 Collector
        ↓
设置独立超时并捕获 error、timeout、panic
        ↓
成功：输出业务指标
失败：丢弃业务指标
        ↓
输出 Collector 自监控指标
```

Collector 通过缓冲结果通道返回数据。超时从等待并发名额时开始计算；超时后不会继续写入 Prometheus 通道。若 Collector 忽略 Context，其内部协程可能继续运行，因此实现方必须正确处理取消。

## 6. 自监控指标

| 指标 | 类型 | 说明 |
|---|---|---|
| `exporter_collector_success` | Gauge | 本次采集成功为 1，失败为 0 |
| `exporter_collector_duration_seconds` | Gauge | 本次采集耗时 |
| `exporter_collector_errors_total` | Counter | 错误和 panic 累计次数 |
| `exporter_collector_timeouts_total` | Counter | 超时累计次数 |

`/healthz` 只表示 Exporter 进程存活，数据源状态通过 `exporter_collector_success` 判断。

## 7. 依赖与验证

新增直接依赖：`github.com/prometheus/client_golang v1.21.1`。

验证范围：

- 配置默认值与非法输入。
- Collector 注册、重复名称和 nil 校验。
- 成功、错误、超时和 panic 场景。
- 并发限制、HTTP 路由和服务生命周期。
- Go Runtime 与 Process 指标开关。

```bash
go test -count=1 ./exporter
go vet ./...
```

## 8. 主要风险

- Collector 忽略 Context 会导致后台协程延迟退出。
- 无界标签会造成 Prometheus 高基数。
- 单次返回大量指标会增加内存占用。
- 重复或不一致的描述符由 Prometheus Registry 校验。

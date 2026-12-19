# kit - Go 通用工具库

`kit` 提供错误处理、日志、HTTP、数据库、Redis、Kafka、分页、脱敏和 Prometheus Exporter 等基础能力。

## 安装

```bash
go get github.com/tiamxu/kit
```

## 模块

| 模块 | 说明 |
|---|---|
| `errors` | 错误包装、错误码和错误分类 |
| `exporter` | Prometheus Collector 注册、采集控制和 HTTP 暴露 |
| `http` | 基于 Gin 的 HTTP Server 和中间件 |
| `kafka` | Kafka 生产者和消费者 |
| `log` | 基于 zap 的结构化日志 |
| `mask` | 常见敏感信息脱敏 |
| `page` | 分页参数规范化 |
| `redis` | Redis 客户端、缓存和分布式锁 |
| `sql` | 基于 sqlx 的数据库连接和事务封装 |

## 快速开始

### errors

```go
import "github.com/tiamxu/kit/errors"

err := errors.Wrap("USER_NOT_FOUND", "user does not exist", cause)
code := errors.GetCode(err)

if errors.IsNotFound(err) {
    // handle not found
}
```

### log

```go
import "github.com/tiamxu/kit/log"

err := log.InitLogger(&log.Config{
    Level:  "info",
    Type:   "stdout",
    Format: "json",
})
if err != nil {
    return err
}
defer log.Sync()

log.WithFields(log.Fields{"user_id": 1}).Info("user login")
```

`InitLogger` 只允许成功初始化一次。`Format` 支持 `json` 和 `console`。

### http

```go
import kithttp "github.com/tiamxu/kit/http"

srv := kithttp.NewServer(kithttp.ServerConfig{Address: ":8080"})
srv.GET("/health", healthHandler)

if err := srv.Start(); err != nil {
    return err
}
<-ctx.Done()
return srv.Shutdown(context.Background())
```

`NewServer` 只创建实例。调用方应先注册路由，再调用 `Start`。

### sql

```go
import "github.com/tiamxu/kit/sql"

db, err := sql.Connect(&sql.Config{
    Driver:   "mysql",
    Host:     "localhost",
    Port:     3306,
    Database: "test",
    Username: "root",
    Password: "password",
})
if err != nil {
    return err
}

var users []User
err = db.Select(&users, "SELECT * FROM users WHERE age > ?", 18)
```

支持 MySQL、PostgreSQL 和 ClickHouse，并兼容 sqlx 常用 API。

MySQL 的 `ReadTimeout`、`WriteTimeout`（YAML：`read_timeout`、`write_timeout`）以秒为单位，必须为非负整数，默认 `0` 表示不设置对应的驱动 I/O 超时。这两个字段不限制连接池排队，也不代表整条 SQL 或请求的总时限；需要整体取消或截止时间时，应使用带 Context 的查询或事务方法。ClickHouse 两项默认值为 10 秒，PostgreSQL 不使用这两个字段。

### redis

```go
import "github.com/tiamxu/kit/redis"

client, err := redis.NewClientCtx(ctx, &redis.Config{
    Address: "localhost:6379",
})
if err != nil {
    return err
}

if err := client.Set(ctx, "key", "value", 10*time.Minute); err != nil {
    return err
}
value, err := client.Get(ctx, "key")
```

分布式锁：

```go
lock, err := client.TryLock(ctx, "resource:1", 10*time.Second)
if err != nil {
    return err
}
defer lock.Unlock(ctx)
```

新代码优先使用 `NewClientCtx`，锁等待会响应 Context 取消。

### kafka

```go
import "github.com/tiamxu/kit/kafka"

producer, err := kafka.NewKafkaProducer(&kafka.Config{
    Brokers: []string{"localhost:9092"},
    Topic:   "events",
})
if err != nil {
    return err
}
defer producer.Close()

err = producer.SendMessageCtx(ctx, "", []byte("key"), []byte("value"))
```

Producer 默认同步发送；topic 为空时使用 `Config.Topic`，重试等待会响应 Context 取消。

### page 与 mask

```go
import (
    "github.com/tiamxu/kit/mask"
    "github.com/tiamxu/kit/page"
)

p := page.Normalize(req.Page, req.PageSize)
limit, offset := p.Limit(), p.Offset()

phone := mask.Phone("13812345678")
email := mask.Email("test@example.com")
```

分页默认值为 `Page=1`、`PageSize=20`、`MaxPageSize=100`。

### exporter

业务数据源通过实现 `Collector` 接口接入：

```go
type Collector interface {
    Name() string
    Describe(chan<- *prometheus.Desc)
    Collect(context.Context) ([]prometheus.Metric, error)
}
```

```go
func run(ctx context.Context) error {
    exp, err := exporter.New(exporter.Config{Address: ":9108"})
    if err != nil {
        return err
    }
    if err := exp.Register(nacosCollector); err != nil {
        return err
    }
    if err := exp.Start(); err != nil {
        return err
    }
    <-ctx.Done()
    return exp.Shutdown(context.Background())
}
```

默认端点：

- `/metrics`：业务指标和 Collector 自监控指标。
- `/healthz`：Exporter 进程存活检查。

自监控指标：

- `exporter_collector_success`
- `exporter_collector_duration_seconds`
- `exporter_collector_errors_total`
- `exporter_collector_timeouts_total`

Collector 的 `Describe` 和 `Collect` 必须并发安全，`Collect` 还必须响应 Context 取消。`CollectorTimeout` 包含等待并发名额和实际采集时间。脚手架不处理具体数据源配置、CLI、YAML 或环境变量解析。

## gogen

`gogen new api` 用于生成 API 项目，详细用法见 [gogen/README.md](./gogen/README.md)。

- 默认不写入本地 kit `replace`；本地联调时使用 `--local-kit-replace`。
- 默认不生成数据库初始化；需要时使用 `--with-db`。
- 健康检查不依赖本地数据库连接。

## 文档

- [接口文档](./doc/接口文档.md)
- [基础库设计](./doc/设计文档.md)
- [Exporter 设计](./doc/exporter设计文档.md)
- [Exporter 实施计划](./doc/exporter实施计划.md)

依赖版本以 `go.mod` 为准。

# go-redix

[![Go Reference](https://pkg.go.dev/badge/github.com/VanDuc0209/go-redix.svg)](https://pkg.go.dev/github.com/VanDuc0209/go-redix)

**go-redix** là thư viện Redis client bậc cao (high-level) dành cho Go, gói (wrap) thư viện [go-redis/v9](https://github.com/redis/go-redis). Thư viện cung cấp một interface thống nhất hỗ trợ tự điều hướng các lệnh Đọc/Ghi (Read/Write routing), có tích hợp middleware, và hoạt động trơn tru với nhiều mô hình triển khai của Redis.

*Đọc tài liệu ngôn ngữ khác: [English](README.md)*

## Các tính năng chính

- **Giao Diện Thống Nhất** — Sử dụng một client duy nhất để thực hiện mọi thao tác gọi tới Redis.
- **Tự Động Định Tuyến Đọc/Ghi** — Các dòng lệnh tự động định tuyến tới Master (lệnh Ghi) và Replica (lệnh Đọc).
- **Đa Mô Hình Triển Khai** — Hỗ trợ Standalone, Sentinel, và Cluster.
- **Chuỗi Middleware** — Mở rộng theo kiểu pipeline, hỗ trợ tự động Retry, Logging, Metrics, và tuỳ chỉnh (custom).
- **Thoát Tầng Ảo Hoá Dễ Dàng** — Khi cần dùng các lệnh Native chưa được hỗ trợ, bạn dễ dàng tiếp cận với go-redis client gốc.
- **Sẵn Sàng Cho Production** — Có retry sử dụng Exponential backoff, logging có cấu trúc và metrics dễ dàng tích hợp.

## Tài liệu mở rộng & Ví dụ

- [Hướng dẫn Tích hợp](docs/INTEGRATION.vi.md) (Chi tiết khởi tạo và các Design Patterns)
- [Thư mục Ví dụ](examples/) (Chứa mã nguồn chạy được cho Standalone, Sentinel, Cluster, và Middleware)

## Cài Đặt

```bash
go get github.com/VanDuc0209/go-redix
```

## Bắt Đầu Nhanh

### Chế Độ Standalone

```go
package main

import (
    "context"
    "fmt"
    "time"

    redix "github.com/VanDuc0209/go-redix"
)

func main() {
    cfg := redix.DefaultConfig("localhost:6379")

    client, err := redix.New(cfg)
    if err != nil {
        panic(err)
    }
    defer client.Close()

    ctx := context.Background()

    // Ghi dữ liệu -> tự động gửi lệnh vào Node Ghi
    client.Set(ctx, "hello", "world", time.Hour)

    // Đọc dữ liệu -> tự động lấy dữ liệu từ Node Đọc (ở TH này vẫn là 1 Node Standalone)
    val, _ := client.Get(ctx, "hello").Result()
    fmt.Println(val) // "world"
}
```

### Chế Độ Sentinel (Cho Phép Scale Node Đọc)

```go
cfg := redix.DefaultConfig("").WithSentinel("mymaster", []string{
    "sentinel1:26379",
    "sentinel2:26379",
    "sentinel3:26379",
})
cfg.ReadOnly = true // Quan trọng: Bật tính năng này để phép lệnh Đọc tới Node Replica

client, err := redix.New(cfg)
// SET → qua master, GET → qua replica
```

### Chế Độ Cluster (Phân Mảnh)

```go
cfg := redix.DefaultConfig("").WithCluster([]string{
    "node1:7000",
    "node2:7001",
    "node3:7002",
})
cfg.ReadOnly = true
cfg.RouteByLatency = true

client, err := redix.New(cfg)
// go-redis tự động route đọc/ghi theo hash slots được tích hợp bên trong
```

## Middleware

```go
import "github.com/VanDuc0209/go-redix/middleware"

client, err := redix.New(cfg,
    middleware.Retry(middleware.DefaultRetryConfig()),
    middleware.Logging(&middleware.LoggingConfig{
        SlowThreshold: 50 * time.Millisecond,
    }),
    middleware.Metrics(&middleware.MetricsConfig{
        Collector: myPrometheusCollector,
        Prefix:    "myapp.redis",
    }),
)
```

### Tự Tạo Custom Middleware

```go
func RateLimiter(next redix.Handler) redix.Handler {
    return func(info *redix.CommandInfo) *redix.Result {
        if !limiter.Allow() {
            return &redix.Result{Err: errors.New("rate limited")}
        }
        return next(info)
    }
}
```

## Khả Năng Sử Dụng Lệnh Mặc Định Của go-redis (Native API)

Nếu bạn gặp phải một lệnh mà thư viện `go-redix` chưa bổ sung convenience method (ví dụ Stream), bạn không lo bị chặn giới hạn bởi vì thư viện xuất sẵn client của `go-redis`.

```go
// Tương tác thẳng qua go-redis khách (client)
client.ReadClient().GeoAdd(ctx, "locations", &redis.GeoLocation{...})
client.WriteClient().XAdd(ctx, &redis.XAddArgs{...})

// Hoặc sử dụng client.Do() để thư viện tự định tuyến đọc/ghi
client.Do(ctx, "XADD", "mystream", "*", "field", "value")

// Hỗ trợ dùng Pipeline
pipe := client.Pipeline()         // write pipeline
readPipe := client.ReadPipeline() // read pipeline
txPipe := client.TxPipeline()     // transactions pipeline
```

## Bản Phác Thảo Cấu Trúc Architecture

```
User Code → Client → Middleware Chain → Router → Read/Write Client → go-redis
```

| Mô Hình    | Write Client (Lệnh Ghi) | Read Client  (Lệnh Đọc) |
|------------|-----------------------|-------------------------|
| Standalone | `redis.Client`        | Tương tự Write           |
| Sentinel   | `FailoverClient`      | `FailoverClient` (replica) |
| Cluster    | `ClusterClient`       | Tương tự (go-redis tự route) |

## Giấy Phép License

Sử dụng theo giấy phép của MIT License - chi tiết xem tại [LICENSE](LICENSE).

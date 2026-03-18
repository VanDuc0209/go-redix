# Hướng Dẫn Tích Hợp

Tài liệu này hướng dẫn cách tích hợp `go-redix` vào ứng dụng Go hiện tại của bạn.
Thư viện này đơn giản hóa việc tương tác với Redis bằng cách tự động điều hướng luồng lệnh đọc/ghi (read/write routing) và giảm thiểu các mã lặp (boilerplate).

## 1. Cài Đặt

Cài đặt thư viện thông qua `go get`:
```bash
go get github.com/VanDuc0209/go-redix
```

## 2. Chọn Chế Độ Triển Khai (Deployment Mode)

Redis thường có ba kiến trúc triển khai chính. `go-redix` hỗ trợ cả ba thông qua một interface thống nhất duy nhất (`redix.Client`).

### 2.1. Standalone
Sử dụng một máy chủ Redis duy nhất. Thường được sử dụng cho môi trường phát triển (development), caching không cần high-availability cao, hoặc các ứng dụng đơn giản.

```go
cfg := redix.DefaultConfig("localhost:6379")
cfg.Password = "secret"
cfg.DB = 0
```

### 2.2. Sentinel
Cung cấp high availability (tính sẵn sàng cao) và khả năng chuyển đổi dự phòng (failover). Sentinel giúp theo dõi các node master và replica.

```go
cfg := redix.DefaultConfig("").WithSentinel("mymaster", []string{
    "sentinel1:26379",
    "sentinel2:26379",
})
cfg.Password = "redis_secret"
cfg.SentinelPassword = "sentinel_secret" // Nếu sentinel có mật khẩu riêng
cfg.ReadOnly = true // Quan trọng: Bật tính năng này để read command đi vào các node replica!
```

### 2.3. Cluster
Dành cho tính khả dụng cao và khả năng mở rộng ngang (horizontal scaling) thông qua phân mảnh dữ liệu (data sharding).

```go
cfg := redix.DefaultConfig("").WithCluster([]string{
    "node1:7000",
    "node2:7001",
    "node3:7002",
})
// Bật đọc dữ liệu từ các node replica để chia tải
cfg.ReadOnly = true
cfg.RouteByLatency = true // Điều hướng tới node có độ trễ thấp nhất
```

## 3. Khởi Tạo Client

Thông thường, bạn nên khởi tạo `redix.Client` một lần khi ứng dụng khởi động và tái sử dụng thông qua injection hoặc biến toàn cục.

```go
import "github.com/VanDuc0209/go-redix"

func InitRedis() (*redix.Client, error) {
    cfg := redix.DefaultConfig("redis:6379")
    
    // Tùy chỉnh pool kết nối tùy thuộc vào tải của ứng dụng
    cfg.PoolSize = 100
    cfg.MinIdleConns = 10
    
    return redix.New(cfg)
}
```

## 4. Tự Động Định Tuyến (Auto Routing)

`go-redix` duy trì một danh sách để phân định các lệnh Đọc (Read) và Ghi (Write).

* **Lệnh Đọc**: `GET`, `HGET`, `SMEMBERS`, `LRANGE`, `ZCARD`, `EXISTS`, v.v.
* **Lệnh Ghi**: `SET`, `HSET`, `DEL`, `SADD`, `LPUSH`, `EXPIRE`, v.v.

Khi bạn sử dụng các hàm tiện ích wrap sẵn hoặc dùng `client.Do()`, `go-redix` sẽ tự động kiểm tra loại lệnh:
- **Lệnh Ghi**: Chạy trên Write Client (Node Master).
- **Lệnh Đọc**: Chạy trên Read Client (Nếu `ReadOnly` được bật trong mode Sentinel/Cluster, lệnh sẽ đi tới Replica nodes. Nếu chạy Standalone, lệnh sẽ đi về Master).

### Cách sử dụng:

```go
ctx := context.Background()

// Chạy an toàn trên node Ghi (Master)
client.Set(ctx, "session:123", "data", 1*time.Hour)

// Chạy an toàn trên node Đọc (Replica)
val, err := client.Get(ctx, "session:123").Result() 
```

## 5. Sử Dụng Middlewares

Bạn có thể chặn mọi lệnh (intercept) trước khi chúng được gửi tới Redis. Tính năng này vô cùng quan trọng để ghi log, thử lại khi có lỗi mạng chập chờn (retry), và thu thập metrics.

Thư viện tích hợp sẵn một số middlewares phổ biến:
* `redix/middleware/retry`: Chiến lược Retry với Exponential backoff.
* `redix/middleware/logging`: Logging có cấu trúc (Structured logging).
* `redix/middleware/metrics`: Tracking metrics có thể custom gắn với backend bất kì.

```go
import (
    "time"
    redix "github.com/VanDuc0209/go-redix"
    redixmw "github.com/VanDuc0209/go-redix/middleware"
)

client, err := redix.New(cfg, 
    redixmw.Retry(&redixmw.RetryConfig{ MaxRetries: 3 }),
    redixmw.Logging(redixmw.DefaultLoggingConfig()),
)
```

## 6. Lấy Go-Redis Client Nguyên Gốc

`go-redix` không làm lại (reinvent) tất cả mọi thứ. Nếu bạn cần truy vấn một lệnh mà thư viện `redix.Client` chưa gói (wrap), bạn có thể lấy client gốc của go-redis.

```go
// Đối với lệnh ghi mà chưa được gói sẵn
client.WriteClient().GeoAdd(ctx, "locations", &redis.GeoLocation{
    Name:      "station",
    Longitude: -122.27652,
    Latitude:  37.805186,
})

// Đối với lệnh đọc
client.ReadClient().GeoDist(ctx, "locations", "station", "station2", "km")
```

## 7. Làm Việc Với Pipeline Và Transactions

Pipeline giúp giảm thời gian di chuyển (Round-trip time - RTT) bằng cách gộp các lệnh (batching). Lưu ý rằng pipeline gắn với một kết nối cố định (chỉ read hoặc chỉ write).

```go
// Write Pipeline
pipe := client.TxPipeline()
pipe.Incr(ctx, "tx_pipeline_counter")
pipe.Expire(ctx, "tx_pipeline_counter", time.Hour)
_, err := pipe.Exec(ctx)

// Read Pipeline (Dùng để lấy hàng loạt dữ liệu)
readPipe := client.ReadPipeline()
cmd1 := readPipe.Get(ctx, "key1")
cmd2 := readPipe.Get(ctx, "key2")
_, err := readPipe.Exec(ctx)
```

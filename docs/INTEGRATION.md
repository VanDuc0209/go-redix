# Integration Guide

This guide explains how to properly integrate `go-redix` into your existing Go application. 
The library simplifies interacting with Redis by providing automatic read/write command routing and reducing boilerplate.

## 1. Installation

Install the library using `go get`:
```bash
go get github.com/VanDuc0209/go-redix
```

## 2. Choosing the Deployment Mode

Redis has three common deployment architectures. `go-redix` supports all three with a unified interface (`redix.Client`).

### 2.1. Standalone
A single Redis server. Often used for local development, caching without high-availability needs, or simple apps.

```go
cfg := redix.DefaultConfig("localhost:6379")
cfg.Password = "secret"
cfg.DB = 0
```

### 2.2. Sentinel
Provides high availability and failover. Sentinel monitors master and replica instances.

```go
cfg := redix.DefaultConfig("").WithSentinel("mymaster", []string{
    "sentinel1:26379",
    "sentinel2:26379",
})
cfg.Password = "redis_secret"
cfg.SentinelPassword = "sentinel_secret" // If sentinel requires a different password
cfg.ReadOnly = true // Important: Enable this to route read commands to replicas!
```

### 2.3. Cluster
For high availability and horizontal scaling via data sharding. 

```go
cfg := redix.DefaultConfig("").WithCluster([]string{
    "node1:7000",
    "node2:7001",
    "node3:7002",
})
// Enable read from replica nodes to distribute read traffic
cfg.ReadOnly = true
cfg.RouteByLatency = true // Route to the closest node
```

## 3. Initializing the Client

Usually, you should initialize `redix.Client` once when your application starts and pass it via dependency injection or a global variable.

```go
import "github.com/VanDuc0209/go-redix"

func InitRedis() (*redix.Client, error) {
    cfg := redix.DefaultConfig("redis:6379")
    
    // Add custom connection pool settings based on your app's load
    cfg.PoolSize = 100
    cfg.MinIdleConns = 10
    
    return redix.New(cfg)
}
```

## 4. Automatic Read/Write Routing

`go-redix` maintains a curated list of Read vs Write commands.

* **Read Commands**: `GET`, `HGET`, `SMEMBERS`, `LRANGE`, `ZCARD`, `EXISTS`, etc.
* **Write Commands**: `SET`, `HSET`, `DEL`, `SADD`, `LPUSH`, `EXPIRE`, etc.

When you call a convenience method or use `client.Do()`, `go-redix` automatically checks if the command is a read or write operation:
- **Write Command**: Executes on the Write Client (Master node).
- **Read Command**: Executes on the Read Client (If `ReadOnly` is enabled in Sentinel/Cluster mode, this will target Replica nodes. If Standalone, it falls back to the Master node).

### Usage:

```go
ctx := context.Background()

// Safely executed on the Write (Master) node
client.Set(ctx, "session:123", "data", 1*time.Hour)

// Safely executed on the Read (Replica) node
val, err := client.Get(ctx, "session:123").Result() 
```

## 5. Adding Middlewares

You can intercept all commands before they are sent to Redis. This is incredibly useful for logging, retrying transient errors, and capturing metrics.

The library ships with built-in middlewares:
* `redix/middleware/retry`: Exponential backoff retries.
* `redix/middleware/logging`: Structured logging.
* `redix/middleware/metrics`: Pluggable metrics tracking.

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

## 6. Accessing the Underlying `go-redis` Client

`go-redix` does not reinvent the wheel. If you need a specific native `go-redis` command that isn't wrapped by `redix.Client`, you can grab the underlying client.

```go
// For a write command not yet wrapped natively
client.WriteClient().GeoAdd(ctx, "locations", &redis.GeoLocation{
    Name:      "station",
    Longitude: -122.27652,
    Latitude:  37.805186,
})

// For a read command
client.ReadClient().GeoDist(ctx, "locations", "station", "station2", "km")
```

## 7. Working with Pipelines and Transactions

Pipelines reduce round-trip time (RTT) by batching commands. Note that pipelines are inherently bound to a specific connection (either Read or Write connection).

```go
// Write Pipeline
pipe := client.TxPipeline()
pipe.Incr(ctx, "tx_pipeline_counter")
pipe.Expire(ctx, "tx_pipeline_counter", time.Hour)
_, err := pipe.Exec(ctx)

// Read Pipeline (For batch fetching data)
readPipe := client.ReadPipeline()
cmd1 := readPipe.Get(ctx, "key1")
cmd2 := readPipe.Get(ctx, "key2")
_, err := readPipe.Exec(ctx)
```

# go-redix

[![Go Reference](https://pkg.go.dev/badge/github.com/VanDuc0209/go-redix.svg)](https://pkg.go.dev/github.com/VanDuc0209/go-redix)
[![Go Report Card](https://goreportcard.com/badge/github.com/vanduc0209/go-redix)](https://goreportcard.com/report/github.com/vanduc0209/go-redix)
[![Go Version](https://img.shields.io/github/go-mod/go-version/vanduc0209/go-redix)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**go-redix** is a high-level Redis client for Go that wraps [go-redis/v9](https://github.com/redis/go-redis) and provides a unified interface with automatic read/write routing, middleware support, and multi-mode deployment.

*Read this in other languages: [Vietnamese](README.vi.md)*

## Features

- **Unified Interface** — Single client for all Redis operations
- **Auto Read/Write Routing** — Commands automatically route to master (write) or replica (read)
- **Multiple Deployment Modes** — Standalone, Sentinel, and Cluster support
- **Middleware Chain** — Extensible pipeline for retry, logging, metrics, and custom logic
- **Full Native Access** — Escape hatch to underlying go-redis clients when needed
- **Production Ready** — Exponential backoff retry, structured logging, pluggable metrics

## Documentation & Examples

- [Integration Guide](docs/INTEGRATION.md) (Deep dive into initialization and patterns)
- [Examples Repository](examples/) (Runnable code for Standalone, Sentinel, Cluster, and Middleware)

## Installation

```bash
go get github.com/VanDuc0209/go-redix
```

## Quick Start

### Standalone Mode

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

    // Write → routes to write client
    client.Set(ctx, "hello", "world", time.Hour)

    // Read → routes to read client
    val, _ := client.Get(ctx, "hello").Result()
    fmt.Println(val) // "world"
}
```

### Sentinel Mode (with Read Replicas)

```go
cfg := redix.DefaultConfig("").WithSentinel("mymaster", []string{
    "sentinel1:26379",
    "sentinel2:26379",
    "sentinel3:26379",
})
cfg.ReadOnly = true // Enable read from replicas

client, err := redix.New(cfg)
// SET → master, GET → replica
```

### Cluster Mode

```go
cfg := redix.DefaultConfig("").WithCluster([]string{
    "node1:7000",
    "node2:7001",
    "node3:7002",
})
cfg.ReadOnly = true
cfg.RouteByLatency = true

client, err := redix.New(cfg)
// go-redis handles slot-based routing internally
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

### Custom Middleware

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

## Native Access

For any command not covered by convenience methods:

```go
// Direct access to underlying go-redis clients
client.ReadClient().GeoAdd(ctx, "locations", &redis.GeoLocation{...})
client.WriteClient().XAdd(ctx, &redis.XAddArgs{...})

// Or use Do() with auto-routing
client.Do(ctx, "XADD", "mystream", "*", "field", "value")

// Pipeline support
pipe := client.Pipeline()          // write pipeline
readPipe := client.ReadPipeline()  // read pipeline
txPipe := client.TxPipeline()     // transactional pipeline
```

## Architecture

```
User Code → Client → Middleware Chain → Router → Read/Write Client → go-redis
```

| Mode       | Write Client          | Read Client             |
|------------|-----------------------|-------------------------|
| Standalone | `redis.Client`        | Same as write           |
| Sentinel   | `FailoverClient`      | `FailoverClient` (replica) |
| Cluster    | `ClusterClient`       | Same (go-redis routes internally) |

## License

MIT License - see [LICENSE](LICENSE) for details.

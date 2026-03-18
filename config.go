// Package redix provides a high-level Redis client for Go that supports
// read/write splitting, high availability, and multiple deployment modes
// including standalone, sentinel, and cluster.
package redix

import (
	"crypto/tls"
	"time"
)

// Mode represents the Redis deployment mode.
type Mode string

const (
	// ModeStandalone connects to a single Redis server.
	ModeStandalone Mode = "standalone"
	// ModeSentinel uses Redis Sentinel for automatic failover and optional read replicas.
	ModeSentinel Mode = "sentinel"
	// ModeCluster connects to a Redis Cluster with automatic sharding.
	ModeCluster Mode = "cluster"
)

// Config holds the unified configuration for all Redis deployment modes.
type Config struct {
	// Mode determines the Redis deployment topology.
	// Default: ModeStandalone.
	Mode Mode

	// Addrs specifies the Redis addresses.
	// Standalone: single address (e.g., "localhost:6379").
	// Sentinel: sentinel addresses (e.g., "localhost:26379", "localhost:26380").
	// Cluster: cluster node addresses (e.g., "localhost:7000", "localhost:7001").
	Addrs []string

	// MasterName is the name of the Redis master (Sentinel mode only).
	MasterName string

	// Password for Redis server authentication.
	Password string

	// SentinelPassword for authenticating with Sentinel instances.
	SentinelPassword string

	// Username for Redis ACL authentication (Redis 6.0+).
	Username string

	// DB selects the Redis database (Standalone and Sentinel only).
	DB int

	// PoolSize is the maximum number of connections in the pool.
	// Default: 10 * GOMAXPROCS.
	PoolSize int

	// MinIdleConns is the minimum number of idle connections.
	MinIdleConns int

	// MaxIdleConns is the maximum number of idle connections.
	MaxIdleConns int

	// MaxActiveConns is the maximum number of active connections.
	MaxActiveConns int

	// DialTimeout is the timeout for establishing new connections.
	// Default: 5s.
	DialTimeout time.Duration

	// ReadTimeout is the timeout for reading from a connection.
	// Default: 3s.
	ReadTimeout time.Duration

	// WriteTimeout is the timeout for writing to a connection.
	// Default: 3s.
	WriteTimeout time.Duration

	// PoolTimeout is the timeout for getting a connection from the pool.
	// Default: ReadTimeout + 1s.
	PoolTimeout time.Duration

	// MaxRetries is the maximum number of retries before giving up.
	// Default: 3.
	MaxRetries int

	// MinRetryBackoff is the minimum backoff between retries.
	// Default: 8ms.
	MinRetryBackoff time.Duration

	// MaxRetryBackoff is the maximum backoff between retries.
	// Default: 512ms.
	MaxRetryBackoff time.Duration

	// ReadOnly enables routing read commands to replica nodes.
	// Applies to Cluster and Sentinel modes.
	ReadOnly bool

	// RouteByLatency routes read commands to the node with lowest latency.
	RouteByLatency bool

	// RouteRandomly routes read commands to a random node.
	RouteRandomly bool

	// TLSConfig enables TLS connections.
	TLSConfig *tls.Config
}

// DefaultConfig returns a Config with sensible defaults for standalone mode.
func DefaultConfig(addr string) *Config {
	return &Config{
		Mode:            ModeStandalone,
		Addrs:           []string{addr},
		DialTimeout:     5 * time.Second,
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    3 * time.Second,
		MaxRetries:      3,
		MinRetryBackoff: 8 * time.Millisecond,
		MaxRetryBackoff: 512 * time.Millisecond,
		PoolSize:        10,
		MinIdleConns:    5,
	}
}

// WithSentinel configures the Config for Sentinel mode.
func (c *Config) WithSentinel(masterName string, sentinelAddrs []string) *Config {
	c.Mode = ModeSentinel
	c.MasterName = masterName
	c.Addrs = sentinelAddrs
	return c
}

// WithCluster configures the Config for Cluster mode.
func (c *Config) WithCluster(addrs []string) *Config {
	c.Mode = ModeCluster
	c.Addrs = addrs
	return c
}

func (c *Config) addr() string {
	if len(c.Addrs) > 0 {
		return c.Addrs[0]
	}
	return "localhost:6379"
}

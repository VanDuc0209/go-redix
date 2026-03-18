package redix

import (
	"fmt"

	"github.com/redis/go-redis/v9"
)

// NewClientsFromConfig creates the underlying go-redis clients based on the
// given Config. It returns a write client and a read client.
//
// For Standalone mode, both clients are the same instance.
// For Sentinel mode, the write client connects to master and the read client
// connects to a replica (if ReadOnly is true).
// For Cluster mode, a single ClusterClient handles both read and write routing.
func NewClientsFromConfig(cfg *Config) (writeClient, readClient redis.UniversalClient, err error) {
	switch cfg.Mode {
	case ModeStandalone:
		return newStandaloneClients(cfg)
	case ModeSentinel:
		return newSentinelClients(cfg)
	case ModeCluster:
		return newClusterClients(cfg)
	default:
		return nil, nil, fmt.Errorf("redix: unsupported mode %q", cfg.Mode)
	}
}

func newStandaloneClients(cfg *Config) (redis.UniversalClient, redis.UniversalClient, error) {
	opts := &redis.Options{
		Addr:     cfg.addr(),
		Username: cfg.Username,
		Password: cfg.Password,
		DB:       cfg.DB,

		PoolSize:       cfg.PoolSize,
		MinIdleConns:   cfg.MinIdleConns,
		MaxIdleConns:   cfg.MaxIdleConns,
		MaxActiveConns: cfg.MaxActiveConns,

		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		PoolTimeout:  cfg.PoolTimeout,

		MaxRetries:      cfg.MaxRetries,
		MinRetryBackoff: cfg.MinRetryBackoff,
		MaxRetryBackoff: cfg.MaxRetryBackoff,

		TLSConfig: cfg.TLSConfig,
	}

	client := redis.NewClient(opts)
	// In standalone mode, read and write use the same client.
	return client, client, nil
}

func newSentinelClients(cfg *Config) (redis.UniversalClient, redis.UniversalClient, error) {
	if cfg.MasterName == "" {
		return nil, nil, fmt.Errorf("redix: MasterName is required for sentinel mode")
	}
	if len(cfg.Addrs) == 0 {
		return nil, nil, fmt.Errorf("redix: at least one sentinel address is required")
	}

	baseOpts := &redis.FailoverOptions{
		MasterName:    cfg.MasterName,
		SentinelAddrs: cfg.Addrs,

		SentinelPassword: cfg.SentinelPassword,
		Username:         cfg.Username,
		Password:         cfg.Password,
		DB:               cfg.DB,

		PoolSize:       cfg.PoolSize,
		MinIdleConns:   cfg.MinIdleConns,
		MaxIdleConns:   cfg.MaxIdleConns,
		MaxActiveConns: cfg.MaxActiveConns,

		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		PoolTimeout:  cfg.PoolTimeout,

		MaxRetries:      cfg.MaxRetries,
		MinRetryBackoff: cfg.MinRetryBackoff,
		MaxRetryBackoff: cfg.MaxRetryBackoff,

		TLSConfig: cfg.TLSConfig,
	}

	// Write client always connects to master.
	writeClient := redis.NewFailoverClient(baseOpts)

	// If ReadOnly is enabled, create a separate read client targeting replicas.
	var readClient redis.UniversalClient
	if cfg.ReadOnly {
		readOpts := *baseOpts
		readOpts.ReplicaOnly = true
		readOpts.RouteByLatency = cfg.RouteByLatency
		readOpts.RouteRandomly = cfg.RouteRandomly
		readClient = redis.NewFailoverClient(&readOpts)
	} else {
		readClient = writeClient
	}

	return writeClient, readClient, nil
}

func newClusterClients(cfg *Config) (redis.UniversalClient, redis.UniversalClient, error) {
	if len(cfg.Addrs) == 0 {
		return nil, nil, fmt.Errorf("redix: at least one cluster node address is required")
	}

	opts := &redis.ClusterOptions{
		Addrs:    cfg.Addrs,
		Username: cfg.Username,
		Password: cfg.Password,

		PoolSize:       cfg.PoolSize,
		MinIdleConns:   cfg.MinIdleConns,
		MaxIdleConns:   cfg.MaxIdleConns,
		MaxActiveConns: cfg.MaxActiveConns,

		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		PoolTimeout:  cfg.PoolTimeout,

		MaxRetries:      cfg.MaxRetries,
		MinRetryBackoff: cfg.MinRetryBackoff,
		MaxRetryBackoff: cfg.MaxRetryBackoff,

		ReadOnly:       cfg.ReadOnly,
		RouteByLatency: cfg.RouteByLatency,
		RouteRandomly:  cfg.RouteRandomly,

		TLSConfig: cfg.TLSConfig,
	}

	// In cluster mode, go-redis handles read/write routing internally.
	client := redis.NewClusterClient(opts)
	return client, client, nil
}

package redix

import (
	"context"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client is the main entry point for the go-redix library.
// It provides a unified interface for Redis operations with automatic
// read/write routing and middleware support.
type Client struct {
	router      *Router
	middlewares []Middleware
	chain       Middleware
	config      *Config
}

// New creates a new redix Client from the given configuration.
// Optional middlewares are applied to all command executions in order.
func New(cfg *Config, middlewares ...Middleware) (*Client, error) {
	writeClient, readClient, err := NewClientsFromConfig(cfg)
	if err != nil {
		return nil, err
	}

	c := &Client{
		router:      NewRouter(writeClient, readClient),
		middlewares: middlewares,
		config:      cfg,
	}

	if len(middlewares) > 0 {
		c.chain = Chain(middlewares...)
	}

	return c, nil
}

// Close closes the underlying Redis connections.
func (c *Client) Close() error {
	return c.router.Close()
}

// Ping verifies connectivity to both read and write Redis instances.
func (c *Client) Ping(ctx context.Context) error {
	if err := c.router.WriteClient().Ping(ctx).Err(); err != nil {
		return err
	}
	// Only ping read client separately if it's a different instance.
	if c.router.ReadClient() != c.router.WriteClient() {
		if err := c.router.ReadClient().Ping(ctx).Err(); err != nil {
			return err
		}
	}
	return nil
}

// ReadClient returns the underlying go-redis read client for direct access.
// Use this when you need native go-redis features not covered by convenience methods.
func (c *Client) ReadClient() redis.UniversalClient {
	return c.router.ReadClient()
}

// WriteClient returns the underlying go-redis write client for direct access.
// Use this when you need native go-redis features not covered by convenience methods.
func (c *Client) WriteClient() redis.UniversalClient {
	return c.router.WriteClient()
}

// Config returns the Config used to create this Client.
func (c *Client) Config() *Config {
	return c.config
}

// --- Convenience Methods: Strings ---

// Get retrieves the value of a key. Routes to read client.
func (c *Client) Get(ctx context.Context, key string) *redis.StringCmd {
	return c.router.ReadClient().Get(ctx, key)
}

// Set sets a key-value pair with optional expiration. Routes to write client.
func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	return c.router.WriteClient().Set(ctx, key, value, expiration)
}

// SetNX sets a key only if it does not exist. Routes to write client.
func (c *Client) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.BoolCmd {
	return c.router.WriteClient().SetNX(ctx, key, value, expiration)
}

// SetEx sets a key with an expiration time. Routes to write client.
func (c *Client) SetEx(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	return c.router.WriteClient().SetEx(ctx, key, value, expiration)
}

// MGet retrieves values for multiple keys. Routes to read client.
func (c *Client) MGet(ctx context.Context, keys ...string) *redis.SliceCmd {
	return c.router.ReadClient().MGet(ctx, keys...)
}

// MSet sets multiple key-value pairs. Routes to write client.
func (c *Client) MSet(ctx context.Context, values ...interface{}) *redis.StatusCmd {
	return c.router.WriteClient().MSet(ctx, values...)
}

// Incr increments a key by 1. Routes to write client.
func (c *Client) Incr(ctx context.Context, key string) *redis.IntCmd {
	return c.router.WriteClient().Incr(ctx, key)
}

// Decr decrements a key by 1. Routes to write client.
func (c *Client) Decr(ctx context.Context, key string) *redis.IntCmd {
	return c.router.WriteClient().Decr(ctx, key)
}

// IncrBy increments a key by the given amount. Routes to write client.
func (c *Client) IncrBy(ctx context.Context, key string, value int64) *redis.IntCmd {
	return c.router.WriteClient().IncrBy(ctx, key, value)
}

// Append appends a value to a key. Routes to write client.
func (c *Client) Append(ctx context.Context, key string, value string) *redis.IntCmd {
	return c.router.WriteClient().Append(ctx, key, value)
}

// --- Convenience Methods: Keys ---

// Del deletes one or more keys. Routes to write client.
func (c *Client) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	return c.router.WriteClient().Del(ctx, keys...)
}

// Exists checks if one or more keys exist. Routes to read client.
func (c *Client) Exists(ctx context.Context, keys ...string) *redis.IntCmd {
	return c.router.ReadClient().Exists(ctx, keys...)
}

// Expire sets a timeout on a key. Routes to write client.
func (c *Client) Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd {
	return c.router.WriteClient().Expire(ctx, key, expiration)
}

// ExpireAt sets an absolute expiration time on a key. Routes to write client.
func (c *Client) ExpireAt(ctx context.Context, key string, tm time.Time) *redis.BoolCmd {
	return c.router.WriteClient().ExpireAt(ctx, key, tm)
}

// TTL returns the remaining time to live of a key. Routes to read client.
func (c *Client) TTL(ctx context.Context, key string) *redis.DurationCmd {
	return c.router.ReadClient().TTL(ctx, key)
}

// Persist removes the expiration from a key. Routes to write client.
func (c *Client) Persist(ctx context.Context, key string) *redis.BoolCmd {
	return c.router.WriteClient().Persist(ctx, key)
}

// Type returns the type of a key. Routes to read client.
func (c *Client) Type(ctx context.Context, key string) *redis.StatusCmd {
	return c.router.ReadClient().Type(ctx, key)
}

// Scan iterates keys matching a pattern. Routes to read client.
func (c *Client) Scan(ctx context.Context, cursor uint64, match string, count int64) *redis.ScanCmd {
	return c.router.ReadClient().Scan(ctx, cursor, match, count)
}

// Keys returns all keys matching a pattern. Routes to read client.
func (c *Client) Keys(ctx context.Context, pattern string) *redis.StringSliceCmd {
	return c.router.ReadClient().Keys(ctx, pattern)
}

// --- Convenience Methods: Hash ---

// HSet sets fields in a hash. Routes to write client.
func (c *Client) HSet(ctx context.Context, key string, values ...interface{}) *redis.IntCmd {
	return c.router.WriteClient().HSet(ctx, key, values...)
}

// HGet retrieves a field from a hash. Routes to read client.
func (c *Client) HGet(ctx context.Context, key, field string) *redis.StringCmd {
	return c.router.ReadClient().HGet(ctx, key, field)
}

// HGetAll retrieves all fields and values in a hash. Routes to read client.
func (c *Client) HGetAll(ctx context.Context, key string) *redis.MapStringStringCmd {
	return c.router.ReadClient().HGetAll(ctx, key)
}

// HDel deletes fields from a hash. Routes to write client.
func (c *Client) HDel(ctx context.Context, key string, fields ...string) *redis.IntCmd {
	return c.router.WriteClient().HDel(ctx, key, fields...)
}

// HExists checks if a field exists in a hash. Routes to read client.
func (c *Client) HExists(ctx context.Context, key, field string) *redis.BoolCmd {
	return c.router.ReadClient().HExists(ctx, key, field)
}

// HLen returns the number of fields in a hash. Routes to read client.
func (c *Client) HLen(ctx context.Context, key string) *redis.IntCmd {
	return c.router.ReadClient().HLen(ctx, key)
}

// HMGet retrieves multiple fields from a hash. Routes to read client.
func (c *Client) HMGet(ctx context.Context, key string, fields ...string) *redis.SliceCmd {
	return c.router.ReadClient().HMGet(ctx, key, fields...)
}

// --- Convenience Methods: Set ---

// SAdd adds members to a set. Routes to write client.
func (c *Client) SAdd(ctx context.Context, key string, members ...interface{}) *redis.IntCmd {
	return c.router.WriteClient().SAdd(ctx, key, members...)
}

// SRem removes members from a set. Routes to write client.
func (c *Client) SRem(ctx context.Context, key string, members ...interface{}) *redis.IntCmd {
	return c.router.WriteClient().SRem(ctx, key, members...)
}

// SMembers returns all members of a set. Routes to read client.
func (c *Client) SMembers(ctx context.Context, key string) *redis.StringSliceCmd {
	return c.router.ReadClient().SMembers(ctx, key)
}

// SIsMember checks if a member exists in a set. Routes to read client.
func (c *Client) SIsMember(ctx context.Context, key string, member interface{}) *redis.BoolCmd {
	return c.router.ReadClient().SIsMember(ctx, key, member)
}

// SCard returns the number of members in a set. Routes to read client.
func (c *Client) SCard(ctx context.Context, key string) *redis.IntCmd {
	return c.router.ReadClient().SCard(ctx, key)
}

// --- Convenience Methods: Sorted Set ---

// ZAdd adds members to a sorted set. Routes to write client.
func (c *Client) ZAdd(ctx context.Context, key string, members ...redis.Z) *redis.IntCmd {
	return c.router.WriteClient().ZAdd(ctx, key, members...)
}

// ZRem removes members from a sorted set. Routes to write client.
func (c *Client) ZRem(ctx context.Context, key string, members ...interface{}) *redis.IntCmd {
	return c.router.WriteClient().ZRem(ctx, key, members...)
}

// ZRange returns members in a sorted set by rank range. Routes to read client.
func (c *Client) ZRange(ctx context.Context, key string, start, stop int64) *redis.StringSliceCmd {
	return c.router.ReadClient().ZRange(ctx, key, start, stop)
}

// ZScore returns the score of a member in a sorted set. Routes to read client.
func (c *Client) ZScore(ctx context.Context, key, member string) *redis.FloatCmd {
	return c.router.ReadClient().ZScore(ctx, key, member)
}

// ZCard returns the number of members in a sorted set. Routes to read client.
func (c *Client) ZCard(ctx context.Context, key string) *redis.IntCmd {
	return c.router.ReadClient().ZCard(ctx, key)
}

// ZRank returns the rank of a member in a sorted set. Routes to read client.
func (c *Client) ZRank(ctx context.Context, key, member string) *redis.IntCmd {
	return c.router.ReadClient().ZRank(ctx, key, member)
}

// --- Convenience Methods: List ---

// LPush prepends values to a list. Routes to write client.
func (c *Client) LPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd {
	return c.router.WriteClient().LPush(ctx, key, values...)
}

// RPush appends values to a list. Routes to write client.
func (c *Client) RPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd {
	return c.router.WriteClient().RPush(ctx, key, values...)
}

// LPop removes and returns the first element of a list. Routes to write client.
func (c *Client) LPop(ctx context.Context, key string) *redis.StringCmd {
	return c.router.WriteClient().LPop(ctx, key)
}

// RPop removes and returns the last element of a list. Routes to write client.
func (c *Client) RPop(ctx context.Context, key string) *redis.StringCmd {
	return c.router.WriteClient().RPop(ctx, key)
}

// LRange returns a range of elements from a list. Routes to read client.
func (c *Client) LRange(ctx context.Context, key string, start, stop int64) *redis.StringSliceCmd {
	return c.router.ReadClient().LRange(ctx, key, start, stop)
}

// LLen returns the length of a list. Routes to read client.
func (c *Client) LLen(ctx context.Context, key string) *redis.IntCmd {
	return c.router.ReadClient().LLen(ctx, key)
}

// --- Convenience Methods: Pub/Sub ---

// Publish publishes a message to a channel. Routes to write client.
func (c *Client) Publish(ctx context.Context, channel string, message interface{}) *redis.IntCmd {
	return c.router.WriteClient().Publish(ctx, channel, message)
}

// Subscribe subscribes to channels for messages.
func (c *Client) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	return c.router.ReadClient().Subscribe(ctx, channels...)
}

// --- Generic Command Execution ---

// Do executes an arbitrary Redis command with automatic read/write routing.
// The first argument should be the command name.
func (c *Client) Do(ctx context.Context, args ...interface{}) *redis.Cmd {
	if len(args) == 0 {
		cmd := redis.NewCmd(ctx)
		cmd.SetErr(redis.Nil)
		return cmd
	}

	cmdName := ""
	if s, ok := args[0].(string); ok {
		cmdName = strings.ToUpper(s)
	}

	client := c.router.Route(cmdName)
	return client.Do(ctx, args...)
}

// --- Pipeline & Transaction ---

// Pipeline creates a pipeline on the write client for batching write commands.
func (c *Client) Pipeline() redis.Pipeliner {
	return c.router.WriteClient().Pipeline()
}

// ReadPipeline creates a pipeline on the read client for batching read commands.
func (c *Client) ReadPipeline() redis.Pipeliner {
	return c.router.ReadClient().Pipeline()
}

// TxPipeline creates a transactional pipeline on the write client.
func (c *Client) TxPipeline() redis.Pipeliner {
	return c.router.WriteClient().TxPipeline()
}

// Watch watches keys for changes and executes a transaction function.
// Routes to the write client since transactions involve writes.
func (c *Client) Watch(ctx context.Context, fn func(*redis.Tx) error, keys ...string) error {
	return c.router.WriteClient().Watch(ctx, fn, keys...)
}

// --- Server Commands ---

// DBSize returns the number of keys in the current database. Routes to read client.
func (c *Client) DBSize(ctx context.Context) *redis.IntCmd {
	return c.router.ReadClient().DBSize(ctx)
}

// FlushDB deletes all keys in the current database. Routes to write client.
func (c *Client) FlushDB(ctx context.Context) *redis.StatusCmd {
	return c.router.WriteClient().FlushDB(ctx)
}

// FlushAll deletes all keys in all databases. Routes to write client.
func (c *Client) FlushAll(ctx context.Context) *redis.StatusCmd {
	return c.router.WriteClient().FlushAll(ctx)
}

// Info returns information and statistics about the server. Routes to read client.
func (c *Client) Info(ctx context.Context, sections ...string) *redis.StringCmd {
	return c.router.ReadClient().Info(ctx, sections...)
}

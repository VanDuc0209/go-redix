package redix

import "strings"

// readCommands is a set of Redis commands classified as read-only operations.
// These commands can safely be routed to replica nodes.
var readCommands = map[string]struct{}{
	// String
	"GET":      {},
	"GETRANGE": {},
	"MGET":     {},
	"STRLEN":   {},
	"GETDEL":   {},
	"GETEX":    {},
	"SUBSTR":   {},
	"LCS":      {},

	// Key
	"EXISTS":      {},
	"TTL":         {},
	"PTTL":        {},
	"TYPE":        {},
	"DUMP":        {},
	"OBJECT":      {},
	"RANDOMKEY":   {},
	"SCAN":        {},
	"KEYS":        {},
	"DBSIZE":      {},
	"EXPIRETIME":  {},
	"PEXPIRETIME": {},

	// Hash
	"HGET":         {},
	"HGETALL":      {},
	"HMGET":        {},
	"HEXISTS":      {},
	"HLEN":         {},
	"HKEYS":        {},
	"HVALS":        {},
	"HSCAN":        {},
	"HRANDFIELD":   {},

	// Set
	"SISMEMBER":  {},
	"SMISMEMBER": {},
	"SMEMBERS":   {},
	"SCARD":      {},
	"SRANDMEMBER":{},
	"SINTER":     {},
	"SUNION":     {},
	"SDIFF":      {},
	"SSCAN":      {},

	// Sorted Set
	"ZRANGE":            {},
	"ZRANGEBYSCORE":     {},
	"ZRANGEBYLEX":       {},
	"ZREVRANGE":         {},
	"ZREVRANGEBYSCORE":  {},
	"ZREVRANGEBYLEX":    {},
	"ZRANK":             {},
	"ZREVRANK":          {},
	"ZSCORE":            {},
	"ZMSCORE":           {},
	"ZCARD":             {},
	"ZCOUNT":            {},
	"ZLEXCOUNT":         {},
	"ZRANDMEMBER":       {},
	"ZSCAN":             {},

	// List
	"LRANGE": {},
	"LLEN":   {},
	"LINDEX": {},
	"LPOS":   {},

	// Stream
	"XRANGE":     {},
	"XREVRANGE":  {},
	"XLEN":       {},
	"XINFO":      {},
	"XPENDING":   {},
	"XREAD":      {},

	// HyperLogLog
	"PFCOUNT": {},

	// Geo
	"GEOPOS":          {},
	"GEODIST":         {},
	"GEOHASH":         {},
	"GEORADIUS_RO":    {},
	"GEORADIUSBYMEMBER_RO": {},
	"GEOSEARCH":       {},

	// Server / Connection
	"PING":   {},
	"ECHO":   {},
	"INFO":   {},
	"TIME":   {},
	"CONFIG": {},

	// Pub/Sub (read-like)
	"PUBSUB": {},

	// Cluster
	"CLUSTER": {},
}

// IsReadCommand returns true if the given Redis command name is a read-only operation.
// Command names are case-insensitive.
func IsReadCommand(cmd string) bool {
	_, ok := readCommands[strings.ToUpper(cmd)]
	return ok
}

// IsWriteCommand returns true if the given Redis command name modifies data.
// Any command not classified as read is considered a write command.
func IsWriteCommand(cmd string) bool {
	return !IsReadCommand(cmd)
}

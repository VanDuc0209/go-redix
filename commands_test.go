package redix

import "testing"

func TestIsReadCommand(t *testing.T) {
	readCmds := []string{
		"GET", "get", "Get",
		"MGET", "EXISTS", "TTL", "PTTL", "TYPE",
		"SCAN", "HSCAN", "SSCAN", "ZSCAN",
		"HGET", "HGETALL", "HMGET", "HEXISTS", "HLEN", "HKEYS", "HVALS",
		"SISMEMBER", "SMEMBERS", "SCARD", "SRANDMEMBER",
		"ZRANGE", "ZRANGEBYSCORE", "ZRANK", "ZSCORE", "ZCARD",
		"LRANGE", "LLEN", "LINDEX",
		"DBSIZE", "INFO", "PING", "ECHO",
		"XRANGE", "XREVRANGE", "XLEN",
		"PFCOUNT",
		"GEOPOS", "GEODIST", "GEOHASH",
		"KEYS",
	}

	for _, cmd := range readCmds {
		if !IsReadCommand(cmd) {
			t.Errorf("expected %q to be classified as read command", cmd)
		}
	}
}

func TestIsWriteCommand(t *testing.T) {
	writeCmds := []string{
		"SET", "set", "Set",
		"DEL", "MSET", "SETNX", "SETEX",
		"HSET", "HDEL",
		"SADD", "SREM",
		"ZADD", "ZREM",
		"LPUSH", "RPUSH", "LPOP", "RPOP",
		"EXPIRE", "PERSIST",
		"INCR", "DECR", "INCRBY", "DECRBY",
		"APPEND",
		"FLUSHDB", "FLUSHALL",
		"PUBLISH",
		"XADD", "XDEL", "XTRIM",
	}

	for _, cmd := range writeCmds {
		if !IsWriteCommand(cmd) {
			t.Errorf("expected %q to be classified as write command", cmd)
		}
	}
}

func TestIsReadCommandCaseInsensitive(t *testing.T) {
	cases := []struct {
		cmd    string
		isRead bool
	}{
		{"get", true},
		{"GET", true},
		{"Get", true},
		{"gEt", true},
		{"set", false},
		{"SET", false},
		{"Set", false},
	}

	for _, tc := range cases {
		got := IsReadCommand(tc.cmd)
		if got != tc.isRead {
			t.Errorf("IsReadCommand(%q) = %v, want %v", tc.cmd, got, tc.isRead)
		}
	}
}

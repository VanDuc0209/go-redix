package redix

import (
	"testing"
)

// mockClient is a minimal mock implementing redis.UniversalClient for testing.
// We only need identity checks (pointer equality) for router tests,
// so we use the real factory with standalone config pointing to a dummy address.

func TestRouterRoutesReadToReadClient(t *testing.T) {
	// Create two distinct mock-like objects.
	cfg := DefaultConfig("localhost:6379")
	writeClient, readClient, err := NewClientsFromConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer writeClient.Close()

	// In standalone mode, both are the same.
	router := NewRouter(writeClient, readClient)

	readCmds := []string{"GET", "HGET", "SMEMBERS", "ZRANGE", "LRANGE", "EXISTS", "TTL"}
	for _, cmd := range readCmds {
		got := router.Route(cmd)
		if got != router.ReadClient() {
			t.Errorf("Route(%q) should return read client", cmd)
		}
	}
}

func TestRouterRoutesWriteToWriteClient(t *testing.T) {
	cfg := DefaultConfig("localhost:6379")
	writeClient, readClient, err := NewClientsFromConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer writeClient.Close()

	router := NewRouter(writeClient, readClient)

	writeCmds := []string{"SET", "DEL", "HSET", "SADD", "ZADD", "LPUSH", "RPUSH"}
	for _, cmd := range writeCmds {
		got := router.Route(cmd)
		if got != router.WriteClient() {
			t.Errorf("Route(%q) should return write client", cmd)
		}
	}
}

func TestRouterNilReadClientFallsBackToWrite(t *testing.T) {
	cfg := DefaultConfig("localhost:6379")
	writeClient, _, err := NewClientsFromConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer writeClient.Close()

	router := NewRouter(writeClient, nil)

	if router.ReadClient() != writeClient {
		t.Error("nil readClient should fall back to writeClient")
	}
	if router.Route("GET") != writeClient {
		t.Error("read command with nil readClient should route to writeClient")
	}
}

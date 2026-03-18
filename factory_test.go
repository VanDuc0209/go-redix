package redix

import "testing"

func TestNewClientsFromConfigStandalone(t *testing.T) {
	cfg := DefaultConfig("localhost:6379")
	write, read, err := NewClientsFromConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer write.Close()

	// In standalone mode, read and write should be the same client.
	if write != read {
		t.Error("standalone: expected read and write to be the same client")
	}
}

func TestNewClientsFromConfigSentinel(t *testing.T) {
	cfg := &Config{
		Mode:       ModeSentinel,
		MasterName: "mymaster",
		Addrs:      []string{"localhost:26379"},
		ReadOnly:   true,
	}

	write, read, err := NewClientsFromConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer write.Close()
	defer read.Close()

	// With ReadOnly=true, read and write should be different clients.
	if write == read {
		t.Error("sentinel with ReadOnly: expected read and write to be different clients")
	}
}

func TestNewClientsFromConfigSentinelNoReadOnly(t *testing.T) {
	cfg := &Config{
		Mode:       ModeSentinel,
		MasterName: "mymaster",
		Addrs:      []string{"localhost:26379"},
		ReadOnly:   false,
	}

	write, read, err := NewClientsFromConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer write.Close()

	// Without ReadOnly, read and write should be the same client.
	if write != read {
		t.Error("sentinel without ReadOnly: expected read and write to be the same client")
	}
}

func TestNewClientsFromConfigCluster(t *testing.T) {
	cfg := &Config{
		Mode:  ModeCluster,
		Addrs: []string{"localhost:7000", "localhost:7001"},
	}

	write, read, err := NewClientsFromConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer write.Close()

	// In cluster mode, go-redis handles routing internally.
	if write != read {
		t.Error("cluster: expected read and write to be the same client")
	}
}

func TestNewClientsFromConfigSentinelMissingMaster(t *testing.T) {
	cfg := &Config{
		Mode:  ModeSentinel,
		Addrs: []string{"localhost:26379"},
	}

	_, _, err := NewClientsFromConfig(cfg)
	if err == nil {
		t.Error("expected error for sentinel mode without MasterName")
	}
}

func TestNewClientsFromConfigSentinelMissingAddrs(t *testing.T) {
	cfg := &Config{
		Mode:       ModeSentinel,
		MasterName: "mymaster",
	}

	_, _, err := NewClientsFromConfig(cfg)
	if err == nil {
		t.Error("expected error for sentinel mode without addresses")
	}
}

func TestNewClientsFromConfigClusterMissingAddrs(t *testing.T) {
	cfg := &Config{
		Mode: ModeCluster,
	}

	_, _, err := NewClientsFromConfig(cfg)
	if err == nil {
		t.Error("expected error for cluster mode without addresses")
	}
}

func TestNewClientsFromConfigUnsupportedMode(t *testing.T) {
	cfg := &Config{
		Mode: "invalid",
	}

	_, _, err := NewClientsFromConfig(cfg)
	if err == nil {
		t.Error("expected error for unsupported mode")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig("redis.example.com:6379")

	if cfg.Mode != ModeStandalone {
		t.Errorf("expected mode %q, got %q", ModeStandalone, cfg.Mode)
	}

	if len(cfg.Addrs) != 1 || cfg.Addrs[0] != "redis.example.com:6379" {
		t.Errorf("unexpected addrs: %v", cfg.Addrs)
	}

	if cfg.MaxRetries != 3 {
		t.Errorf("expected MaxRetries=3, got %d", cfg.MaxRetries)
	}

	if cfg.PoolSize != 10 {
		t.Errorf("expected PoolSize=10, got %d", cfg.PoolSize)
	}
}

func TestConfigWithSentinel(t *testing.T) {
	cfg := DefaultConfig("").WithSentinel("mymaster", []string{"s1:26379", "s2:26379"})

	if cfg.Mode != ModeSentinel {
		t.Errorf("expected mode %q, got %q", ModeSentinel, cfg.Mode)
	}
	if cfg.MasterName != "mymaster" {
		t.Errorf("expected MasterName 'mymaster', got %q", cfg.MasterName)
	}
	if len(cfg.Addrs) != 2 {
		t.Errorf("expected 2 addrs, got %d", len(cfg.Addrs))
	}
}

func TestConfigWithCluster(t *testing.T) {
	cfg := DefaultConfig("").WithCluster([]string{"n1:7000", "n2:7001", "n3:7002"})

	if cfg.Mode != ModeCluster {
		t.Errorf("expected mode %q, got %q", ModeCluster, cfg.Mode)
	}
	if len(cfg.Addrs) != 3 {
		t.Errorf("expected 3 addrs, got %d", len(cfg.Addrs))
	}
}

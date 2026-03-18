package main

import (
	"context"
	"fmt"
	"log"
	"time"

	redix "github.com/VanDuc0209/go-redix"
)

func main() {
	// 1. Create a Sentinel configuration
	cfg := redix.DefaultConfig("") // dummy address, overridden by WithSentinel
	cfg.WithSentinel("mymaster", []string{
		"localhost:26379",
		"localhost:26380",
		"localhost:26381",
	})
	
	// Enable read from replicas to scale reads
	cfg.ReadOnly = true
	// Route reads to the node with the lowest latency
	cfg.RouteByLatency = true

	// 2. Initialize the client
	client, err := redix.New(cfg)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 3. Verify connection
	if err := client.Ping(ctx); err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	fmt.Println("Successfully connected to Redis Sentinel!")

	// 4. Perform write operations (automatically routed to the Master node)
	err = client.Set(ctx, "sentinel_mode", "active", 1*time.Minute).Err()
	if err != nil {
		log.Fatalf("failed to set key: %v", err)
	}
	fmt.Println("Write command routed to Master node successfully.")

	// 5. Perform read operations (automatically routed to Replica nodes)
	val, err := client.Get(ctx, "sentinel_mode").Result()
	if err != nil {
		log.Fatalf("failed to get key: %v", err)
	}
	fmt.Printf("Read command routed to Replica node. Retrieved value: %s\n", val)
}

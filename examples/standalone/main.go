package main

import (
	"context"
	"fmt"
	"log"
	"time"

	redix "github.com/VanDuc0209/go-redix"
)

func main() {
	// 1. Create a standalone configuration
	cfg := redix.DefaultConfig("localhost:6379")
	cfg.Password = "your_password" // if any
	cfg.DB = 0                     // default DB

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
	fmt.Println("Successfully connected to Redis Standalone!")

	// 4. Perform write operations (routed to write client)
	err = client.Set(ctx, "greeting", "Hello, Redix!", 1*time.Minute).Err()
	if err != nil {
		log.Fatalf("failed to set key: %v", err)
	}

	// 5. Perform read operations (routed to read client - same as write in standalone)
	val, err := client.Get(ctx, "greeting").Result()
	if err != nil {
		log.Fatalf("failed to get key: %v", err)
	}
	fmt.Printf("Retrieved value: %s\n", val)
}

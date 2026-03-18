package main

import (
	"context"
	"fmt"
	"log"
	"time"

	redix "github.com/VanDuc0209/go-redix"
)

func main() {
	// 1. Create a Cluster configuration
	cfg := redix.DefaultConfig("").WithCluster([]string{
		"localhost:7000",
		"localhost:7001",
		"localhost:7002",
		"localhost:7003",
		"localhost:7004",
		"localhost:7005",
	})
	
	// Optional: Enable reading from replica nodes in the cluster
	cfg.ReadOnly = true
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
		log.Fatalf("failed to connect to Redis Cluster: %v", err)
	}
	fmt.Println("Successfully connected to Redis Cluster!")

	// 4. Perform write operations (automatically routed to the correct hash slot on a master node)
	err = client.Set(ctx, "cluster_key_1", "value1", 1*time.Minute).Err()
	if err != nil {
		log.Fatalf("failed to set key: %v", err)
	}

	err = client.Set(ctx, "cluster_key_2", "value2", 1*time.Minute).Err()
	if err != nil {
		log.Fatalf("failed to set key: %v", err)
	}

	// 5. Perform read operations (routed to replicas if ReadOnly is true, otherwise masters)
	val, err := client.Get(ctx, "cluster_key_1").Result()
	if err != nil {
		log.Fatalf("failed to get key: %v", err)
	}
	fmt.Printf("Retrieved value: %s\n", val)
	
	// 6. Use Pipeline (automatically handles routing in cluster mode)
	pipe := client.TxPipeline()
	pipe.Set(ctx, "pipe_key_1", "pipe_val_1", 0)
	pipe.Set(ctx, "pipe_key_2", "pipe_val_2", 0)
	_, err = pipe.Exec(ctx)
	if err != nil {
		log.Printf("pipeline err: %v", err)
	} else {
		fmt.Println("Pipeline executed successfully!")
	}
}

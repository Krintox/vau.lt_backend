package main

import (
	"context"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	// 🔹 Change IP if needed
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // WSL IP
		Password: "",                    // no password set
		DB:       0,                     // default DB
	})

	// Test connection
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	fmt.Println("Connected to Redis:", pong)

	// Example Set/Get
	err = rdb.Set(ctx, "name", "Shashank", 0).Err()
	if err != nil {
		log.Fatalf("Set failed: %v", err)
	}

	val, err := rdb.Get(ctx, "name").Result()
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}
	fmt.Println("Value from Redis:", val)
}

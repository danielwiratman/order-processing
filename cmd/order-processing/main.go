package main

import (
	"log/slog"

	"github.com/redis/go-redis/v9"
)

func main() {
	slog.Info("=== ORDER PROCESSING PROJECT === ")

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
}

package main

import (
	"context"
	"log/slog"
	"net/http"

	"order-processing/internal/notification"
	"order-processing/internal/order"
	"order-processing/internal/payment"
	"order-processing/pkg/betools"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
)

func main() {
	slog.Info("=== ORDER PROCESSING PROJECT === ")

	go notification.StartWorker()
	go payment.StartWorker()

	slog.Info("redis connecting...")
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		slog.Error("redis connection error", "error", err)
		return
	}
	slog.Info("redis connected")

	orderService := order.NewService(rdb)
	orderController := order.NewController(orderService)

	r := chi.NewRouter()

	apiRouter := betools.NewRouter(
		orderController,
	)

	r.Route("/api", apiRouter.Route)

	slog.Info("server listening", "port", ":3000")
	http.ListenAndServe(":3000", r)
}

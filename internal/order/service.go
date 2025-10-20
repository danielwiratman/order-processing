package order

import (
	"log/slog"

	"order-processing/internal/models"

	"github.com/redis/go-redis/v9"
)

type Service struct {
	rdb *redis.Client
}

func NewService(rdb *redis.Client) *Service {
	return &Service{rdb: rdb}
}

func (s *Service) CreateOrder(req models.CreateOrderRequest) error {
	slog.Info("create order service", "request", req)
	return nil
}

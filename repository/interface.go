package repository

import (
	"context"
	"wb-l0-orders-service/domain"
)

type OrderRepository interface {
	Save(ctx context.Context, order *domain.Order) error
	GetByUID(ctx context.Context, uid string) (*domain.Order, error)
	ListAll(ctx context.Context) ([]*domain.Order, error)
	Close() error
}

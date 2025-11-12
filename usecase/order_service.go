package usecase

import (
	"context"
	"log"

	"wb-l0-orders-service/cachemem"
	"wb-l0-orders-service/domain"
	"wb-l0-orders-service/repository"
)

type OrderService struct {
	cache cachemem.Repository
	repo  repository.OrderRepository
}

func NewOrderService(repo repository.OrderRepository, cache cachemem.Repository) *OrderService {
	s := &OrderService{
		cache: cache,
		repo:  repo,
	}
	_ = s.loadCacheFromStorage()
	return s
}

func (s *OrderService) loadCacheFromStorage() error {
	orders, err := s.repo.ListAll(context.Background())
	if err != nil {
		return err
	}
	for _, o := range orders {
		s.cache.Set(o)
	}
	return nil
}

func (s *OrderService) GetOrder(orderUID string) (*domain.Order, error) {
	if o, ok := s.cache.Get(orderUID); ok {
		return o, nil
	}
	o, err := s.repo.GetByUID(context.Background(), orderUID)
	if err != nil {
		return nil, err
	}
	s.cache.Set(o)
	return o, nil
}

func (s *OrderService) SaveOrderContext(ctx context.Context, order *domain.Order) error {
	if err := s.repo.Save(ctx, order); err != nil {
		return err
	}
	s.cache.Set(order)
	log.Printf("Order %s saved to repo and cache", order.OrderUID)
	return nil
}

func (s *OrderService) SaveOrder(order *domain.Order) error {
	return s.SaveOrderContext(context.Background(), order)
}

func (s *OrderService) GetCacheSize() int {
	return s.cache.Size()
}

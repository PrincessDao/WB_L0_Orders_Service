package tests

import (
	"log"
	cache "wb-l0-orders-service/cachemem"
	models "wb-l0-orders-service/domain"
	"wb-l0-orders-service/repository"
)

type OrderService struct {
	repo  *repository.PostgresRepository
	cache *cache.Cache
}

func NewOrderService(repo *repository.PostgresRepository) *OrderService {
	service := &OrderService{
		repo:  repo,
		cache: cache.New(),
	}

	if err := service.restoreCache(); err != nil {
		log.Printf("Warning: failed to restore cache: %v", err)
	}

	return service
}

func (s *OrderService) restoreCache() error {
	orders, err := s.repo.GetAllOrders()
	if err != nil {
		return err
	}

	for i := range orders {
		s.cache.Set(&orders[i])
	}

	log.Printf("Cache restored with %d orders", len(orders))
	return nil
}

func (s *OrderService) SaveOrder(order *models.Order) error {
	if err := s.repo.SaveOrder(order); err != nil {
		return err
	}

	s.cache.Set(order)

	log.Printf("Order %s saved to DB and cache", order.OrderUID)
	return nil
}

func (s *OrderService) GetOrder(orderUID string) (*models.Order, error) {
	if order, exists := s.cache.Get(orderUID); exists {
		log.Printf("Order %s found in cache", orderUID)
		return order, nil
	}

	order, err := s.repo.GetOrderByUID(orderUID)
	if err != nil {
		return nil, err
	}

	s.cache.Set(order)
	log.Printf("Order %s loaded from DB and cached", orderUID)

	return order, nil
}

func (s *OrderService) GetCacheSize() int {
	return s.cache.Size()
}

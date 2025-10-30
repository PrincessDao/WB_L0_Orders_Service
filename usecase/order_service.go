package usecase

import (
	"log"
	cachemem "wb-l0-orders-service/cachemem"
	domain "wb-l0-orders-service/domain"
	"wb-l0-orders-service/repository"
)

type OrderService struct {
	cache *cachemem.Cache
	repo  *repository.PostgresRepository
}

func NewOrderService(repo *repository.PostgresRepository) *OrderService {
	service := &OrderService{
		cache: cachemem.New(),
		repo:  repo,
	}

	if restoreErr := service.loadCacheFromStorage(); restoreErr != nil {
		log.Printf("Предупреждение: не удалось восстановить кэш: %v", restoreErr)
	}

	return service
}

func (s *OrderService) GetOrder(orderUID string) (*domain.Order, error) {
	if cachedOrder, found := s.cache.Get(orderUID); found {
		log.Printf("Заказ %s найден в кэше", orderUID)
		return cachedOrder, nil
	}

	orderData, err := s.repo.GetOrderByUID(orderUID)
	if err != nil {
		return nil, err
	}

	s.cache.Set(orderData)
	log.Printf("Заказ %s загружен из БД и сохранен в кэш", orderUID)

	return orderData, nil
}

func (s *OrderService) SaveOrder(order *domain.Order) error {
	if saveErr := s.repo.SaveOrder(order); saveErr != nil {
		return saveErr
	}

	s.cache.Set(order)

	log.Printf("Заказ %s сохранен в БД и кэш", order.OrderUID)
	return nil
}

func (s *OrderService) GetCacheSize() int {
	return s.cache.Size()
}

func (s *OrderService) loadCacheFromStorage() error {
	ordersList, err := s.repo.GetAllOrders()
	if err != nil {
		return err
	}

	for i := range ordersList {
		s.cache.Set(&ordersList[i])
	}

	log.Printf("Кэш восстановлен с %d заказами", len(ordersList))
	return nil
}
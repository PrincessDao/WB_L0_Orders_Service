package tests

import (
	"testing"
	"wb-l0-orders-service/cachemem"
	"wb-l0-orders-service/domain"
)

func TestCache(t *testing.T) {
	cache := cachemem.New()

	order := &domain.Order{
		OrderUID: "test-123",
		TrackNumber: "TRACK-001",
		Entry: "WBIL",
	}

	cache.Set(order)
	retrieved, exists := cache.Get("test-123")
	if !exists {
		t.Error("Заказ должен существовать в кэше")
	}
	if retrieved.OrderUID != "test-123" {
		t.Errorf("Ожидался order_uid 'test-123', получен '%s'", retrieved.OrderUID)
	}

	_, exists = cache.Get("non-existent")
	if exists {
		t.Error("Несуществующий заказ не должен находиться")
	}

	if cache.Size() != 1 {
		t.Errorf("Ожидался размер кэша 1, получен %d", cache.Size())
	}
}

func TestCacheConcurrency(t *testing.T) {
	cache := cachemem.New()

	for i := 0; i < 100; i++ {
		go cache.Set(&domain.Order{OrderUID: "concurrent-test"})
		go cache.Get("concurrent-test")
	}
}
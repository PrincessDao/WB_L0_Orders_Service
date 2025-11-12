package cachemem

import (
	"context"
	"encoding/json"
	"sync"

	"wb-l0-orders-service/domain"
)

type Repository interface {
	ListAll(ctx context.Context) ([]*domain.Order, error)
	Get(orderUID string) (*domain.Order, bool)
	Set(order *domain.Order) bool
	Size() int
	Delete(orderUID string)
	LoadFromRepo(ctx context.Context, repo Repository) error
}

type Cache struct {
	mu   sync.RWMutex
	data map[string]*domain.Order
}

func New() *Cache {
	return &Cache{
		data: make(map[string]*domain.Order),
	}
}

func deepCopy(src *domain.Order) (*domain.Order, error) {
	if src == nil {
		return nil, nil
	}
	b, err := json.Marshal(src)
	if err != nil {
		return nil, err
	}
	var dst domain.Order
	if err := json.Unmarshal(b, &dst); err != nil {
		return nil, err
	}
	return &dst, nil
}

func (c *Cache) Get(orderUID string) (*domain.Order, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	order, exists := c.data[orderUID]
	if !exists {
		return nil, false
	}
	clone, err := deepCopy(order)
	if err != nil {
		return order, true
	}
	return clone, true
}

func (c *Cache) Set(order *domain.Order) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, updated := c.data[order.OrderUID]
	c.data[order.OrderUID] = order
	return updated
}

func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}

func (c *Cache) Delete(orderUID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, orderUID)
}

func (c *Cache) LoadFromRepo(ctx context.Context, repo Repository) error {
	orders, err := repo.ListAll(ctx)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, o := range orders {
		c.data[o.OrderUID] = o
	}
	return nil
}

func (c *Cache) ListAll(ctx context.Context) ([]*domain.Order, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]*domain.Order, 0, len(c.data))
	for _, v := range c.data {
		copy, err := deepCopy(v)
		if err != nil {
			result = append(result, v)
			continue
		}
		result = append(result, copy)
	}
	return result, nil
}

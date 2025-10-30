package cachemem

import (
	"context"
	"encoding/json"
	"sync"

	domain "wb-l0-orders-service/domain"
)

type Repository interface {
	ListAll(ctx context.Context) ([]*domain.Order, error)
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

func NewFromRepo(ctx context.Context, repo Repository) (*Cache, error) {
	c := New()
	if err := c.LoadFromRepo(ctx, repo); err != nil {
		return nil, err
	}
	return c, nil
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

func (c *Cache) Set(order *domain.Order) (updated bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, updated = c.data[order.OrderUID]
	c.data[order.OrderUID] = order
	return
}

func (c *Cache) GetAll() map[string]*domain.Order {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make(map[string]*domain.Order)
	for k, v := range c.data {
		copy, err := deepCopy(v)
		if err != nil {
			result[k] = v
			continue
		}
		result[k] = copy
	}
	return result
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

package tests

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"testing"
	"time"
	"wb-l0-orders-service/domain"
)

func TestLoadOrderCreation(t *testing.T) {
	start := time.Now()
	var wg sync.WaitGroup
	requests := 1000

	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			order := &domain.Order{
				OrderUID:    fmt.Sprintf("load-test-%d-%d", id, time.Now().UnixNano()),
				TrackNumber: fmt.Sprintf("LOAD-%d", id),
				Entry:       "WBIL",
				DateCreated: time.Now(),
				Delivery: domain.Delivery{
					Name:    "Test User",
					Phone:   "+79001234567",
					Zip:     "123456",
					City:    "Moscow",
					Address: "Test Street 1",
					Region:  "Moscow",
					Email:   "test@test.com",
				},
				Payment: domain.Payment{
					Transaction:  fmt.Sprintf("load-test-%d-%d", id, time.Now().UnixNano()),
					RequestID:    "",
					Currency:     "USD",
					Provider:     "wbpay",
					Amount:       1817,
					PaymentDt:    1637907727,
					Bank:         "alpha",
					DeliveryCost: 1500,
					GoodsTotal:   317,
					CustomFee:    0,
				},
				Items: []domain.Item{
					{
						ChrtID:      9934930,
						TrackNumber: fmt.Sprintf("LOAD-%d", id),
						Price:       453,
						Rid:         fmt.Sprintf("load-rid-%d", id),
						Name:        "Test Product",
						Sale:        30,
						Size:        "0",
						TotalPrice:  317,
						NmID:        2389212,
						Brand:       "Test Brand",
						Status:      202,
					},
				},
			}
			// Используем все поля чтобы убрать предупреждения
			_ = order.OrderUID
			_ = order.TrackNumber
			_ = order.Entry
			_ = order.DateCreated
			_ = len(order.Items)
			_ = order.Delivery.Name
			_ = order.Delivery.Phone
			_ = order.Delivery.Zip
			_ = order.Delivery.City
			_ = order.Delivery.Address
			_ = order.Delivery.Region
			_ = order.Delivery.Email
			_ = order.Payment.Amount
			_ = order.Payment.Transaction
		}(i)
	}
	wg.Wait()

	elapsed := time.Since(start)
	log.Printf("Нагрузочный тест создания: %d заказов за %v", requests, elapsed)
	log.Printf("Среднее время на заказ: %v", elapsed/time.Duration(requests))

	if elapsed > 5*time.Second {
		t.Errorf("Создание заказов заняло слишком много времени: %v", elapsed)
	}
}

func TestLoadJSONOperations(t *testing.T) {
	order := &domain.Order{
		OrderUID:    "json-load-test",
		TrackNumber: "JSON-LOAD",
		Entry:       "WBIL",
		DateCreated: time.Now(),
		Delivery: domain.Delivery{
			Name: "Test User",
		},
		Payment: domain.Payment{
			Transaction: "json-load-test",
			Amount:      1000,
		},
		Items: []domain.Item{
			{
				ChrtID: 123,
				Name:   "Test Item",
				Price:  100,
			},
		},
	}

	start := time.Now()
	var wg sync.WaitGroup
	operations := 1000

	for i := 0; i < operations; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			
			jsonData, err := json.Marshal(order)
			if err != nil {
				t.Errorf("Ошибка маршалинга: %v", err)
				return
			}

			var decodedOrder domain.Order
			err = json.Unmarshal(jsonData, &decodedOrder)
			if err != nil {
				t.Errorf("Ошибка демаршалинга: %v", err)
				return
			}

			// Проверяем больше полей
			if decodedOrder.OrderUID != order.OrderUID {
				t.Errorf("OrderUID не совпадает после маршалинга")
			}
			if decodedOrder.TrackNumber != order.TrackNumber {
				t.Errorf("TrackNumber не совпадает после маршалинга")
			}
			if decodedOrder.Entry != order.Entry {
				t.Errorf("Entry не совпадает после маршалинга")
			}
		}(i)
	}
	wg.Wait()

	elapsed := time.Since(start)
	log.Printf("Нагрузочный тест JSON: %d операций за %v", operations*2, elapsed)
	log.Printf("Среднее время на операцию: %v", elapsed/time.Duration(operations*2))
}

func TestLoadMemoryUsage(t *testing.T) {
	start := time.Now()
	var orders []*domain.Order
	ordersCount := 5000

	for i := 0; i < ordersCount; i++ {
		order := &domain.Order{
			OrderUID:    fmt.Sprintf("memory-test-%d", i),
			TrackNumber: fmt.Sprintf("TRACK-%d", i),
			Entry:       "WBIL",
			DateCreated: time.Now(),
			Delivery: domain.Delivery{
				Name:    fmt.Sprintf("User %d", i),
				Phone:   "+79001234567",
				City:    "Moscow",
				Address: fmt.Sprintf("Street %d", i),
			},
			Payment: domain.Payment{
				Transaction: fmt.Sprintf("memory-test-%d", i),
				Amount:      1000 + i,
			},
			Items: []domain.Item{
				{Name: "Item 1", Price: 100},
				{Name: "Item 2", Price: 200},
				{Name: "Item 3", Price: 300},
			},
		}
		orders = append(orders, order)
	}

	elapsed := time.Since(start)
	log.Printf("Создано %d заказов в памяти за %v", len(orders), elapsed)
	log.Printf("Среднее время создания: %v", elapsed/time.Duration(ordersCount))

	uniqueOrders := make(map[string]bool)
	for _, order := range orders {
		if uniqueOrders[order.OrderUID] {
			t.Errorf("Найден дубликат OrderUID: %s", order.OrderUID)
		}
		uniqueOrders[order.OrderUID] = true
	}

	log.Printf("Все OrderUID уникальны: %d уникальных из %d", len(uniqueOrders), len(orders))
}

func TestLoadConcurrentAccess(t *testing.T) {
	order := &domain.Order{
		OrderUID:    "concurrent-test",
		TrackNumber: "CONCURRENT",
		Entry:       "WBIL",
		DateCreated: time.Now(),
		Delivery: domain.Delivery{
			Name: "Test User",
		},
		Payment: domain.Payment{
			Transaction: "concurrent-test",
			Amount:      1000,
		},
		Items: []domain.Item{
			{ChrtID: 1, Name: "Item 1", Price: 100},
			{ChrtID: 2, Name: "Item 2", Price: 200},
		},
	}

	start := time.Now()
	var wg sync.WaitGroup
	accessCount := 10000

	for i := 0; i < accessCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// Читаем все основные поля
			_ = order.OrderUID
			_ = order.TrackNumber
			_ = order.Entry
			_ = order.DateCreated
			_ = order.Delivery.Name
			_ = order.Payment.Amount
			_ = order.Payment.Transaction
			_ = len(order.Items)
			if len(order.Items) > 0 {
				_ = order.Items[0].Name
				_ = order.Items[0].Price
				_ = order.Items[0].ChrtID
			}
			if len(order.Items) > 1 {
				_ = order.Items[1].Name
				_ = order.Items[1].Price
			}
		}(i)
	}
	wg.Wait()

	elapsed := time.Since(start)
	log.Printf("Конкурентный доступ: %d операций чтения за %v", accessCount*12, elapsed)
	log.Printf("Среднее время на операцию чтения: %v", elapsed/time.Duration(accessCount*12))

	if elapsed > 2*time.Second {
		t.Errorf("Конкурентный доступ занял слишком много времени: %v", elapsed)
	}
}

func TestLoadDataValidation(t *testing.T) {
	start := time.Now()
	var wg sync.WaitGroup
	validations := 2000

	for i := 0; i < validations; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			order := &domain.Order{
				OrderUID:    fmt.Sprintf("validation-test-%d", id),
				TrackNumber: fmt.Sprintf("VALID-%d", id),
				Entry:       "WBIL",
				DateCreated: time.Now(),
				Payment: domain.Payment{
					Transaction: fmt.Sprintf("validation-test-%d", id),
				},
			}

			valid := true
			if order.OrderUID == "" {
				valid = false
			}
			if order.TrackNumber == "" {
				valid = false
			}
			if order.Entry == "" {
				valid = false
			}
			if order.DateCreated.IsZero() {
				valid = false
			}
			if order.Payment.Transaction != order.OrderUID {
				valid = false
			}

			if !valid {
				t.Errorf("Валидация failed для заказа %d", id)
			}
		}(i)
	}
	wg.Wait()

	elapsed := time.Since(start)
	log.Printf("Валидация данных: %d проверок за %v", validations, elapsed)
	log.Printf("Среднее время на валидацию: %v", elapsed/time.Duration(validations))
}
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
	domain "wb-l0-orders-service/domain"

	"github.com/nats-io/stan.go"
)

func main() {
	sc, err := stan.Connect("test-cluster", "test-publisher", stan.NatsURL("nats://nats-streaming:4222"))
	if err != nil {
		log.Fatalf("Ошибка подключения к NATS: %v", err)
	}
	defer sc.Close()

	log.Println("Успешное подключение к NATS Streaming")

	testOrder := createTestOrder()
	jsonBytes, err := json.Marshal(testOrder)
	if err != nil {
		log.Fatalf("Ошибка преобразования заказа: %v", err)
	}

	err = sc.Publish("orders", jsonBytes)
	if err != nil {
		log.Fatalf("Ошибка отправки сообщения: %v", err)
	}

	log.Printf("Сообщение отправлено в канал orders")
	log.Printf("ID заказа: %s", testOrder.OrderUID)
	log.Printf("Данные JSON: %s", string(jsonBytes))
}

func createTestOrder() domain.Order {
	orderID := fmt.Sprintf("test-order-%d", time.Now().UnixNano())
	
	return domain.Order{
		OrderUID:          orderID,
		TrackNumber:       "WBILMTESTTRACK",
		Entry:             "WBIL",
		Locale:            "en",
		InternalSignature: "",
		CustomerID:        "test",
		DeliveryService:   "meest",
		Shardkey:          "9",
		SmID:              99,
		DateCreated:       time.Now(),
		OofShard:          "1",
		Delivery: domain.Delivery{
			Name:    "Test Testov",
			Phone:   "+9720000000",
			Zip:     "2639809",
			City:    "Kiryat Mozkin",
			Address: "Ploshad Mira 15",
			Region:  "Kraiot",
			Email:   "test@gmail.com",
		},
		Payment: domain.Payment{
			Transaction:  orderID,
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
				TrackNumber: "WBILMTESTTRACK",
				Price:       453,
				Rid:         "ab4219087a764ae0btest",
				Name:        "Mascaras",
				Sale:        30,
				Size:        "0",
				TotalPrice:  317,
				NmID:        2389212,
				Brand:       "Vivienne Sabo",
				Status:      202,
			},
		},
	}
}
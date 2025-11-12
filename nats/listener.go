package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"wb-l0-orders-service/domain"
	"wb-l0-orders-service/usecase"

	"github.com/nats-io/stan.go"
)

type Subscriber struct {
	service   *usecase.OrderService
	conn      stan.Conn
	clusterID string
	clientID  string
	url       string
	subject   string
}

func NewSubscriber(clusterID, clientID, url, subject string, service *usecase.OrderService) *Subscriber {
	return &Subscriber{
		service:   service,
		clusterID: clusterID,
		clientID:  clientID,
		url:       url,
		subject:   subject,
	}
}

func (s *Subscriber) Close() {
	if s.conn != nil {
		_ = s.conn.Close()
	}
}

func (s *Subscriber) processMessage(msg *stan.Msg) error {
	log.Printf("Получено сообщение (seq=%d): %s", msg.Sequence, string(msg.Data))
	var orderData domain.Order
	if err := json.Unmarshal(msg.Data, &orderData); err != nil {
		log.Printf("Ошибка разбора сообщения: %v", err)
		if err := msg.Ack(); err != nil {
			log.Printf("Ошибка ACK при неверном JSON: %v", err)
		}
		return err
	}
	if err := s.validateOrder(&orderData); err != nil {
		log.Printf("Ошибка валидации заказа: %v", err)
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := s.service.SaveOrderContext(ctx, &orderData); err != nil {
		log.Printf("Ошибка сохранения заказа: %v", err)
		return err
	}
	if err := msg.Ack(); err != nil {
		log.Printf("Ошибка ACK: %v", err)
		return err
	}
	log.Printf("Заказ %s успешно обработан и ACK (seq=%d)", orderData.OrderUID, msg.Sequence)
	return nil
}

func (s *Subscriber) validateOrder(order *domain.Order) error {
	if order.OrderUID == "" {
		return fmt.Errorf("order_uid обязателен")
	}
	if order.TrackNumber == "" {
		return fmt.Errorf("track_number обязателен")
	}
	if order.Entry == "" {
		return fmt.Errorf("entry обязателен")
	}
	if order.Payment.Transaction == "" {
		return fmt.Errorf("payment.transaction обязателен")
	}
	if order.Payment.Transaction != order.OrderUID {
		return fmt.Errorf("payment.transaction должен совпадать с order_uid")
	}
	return nil
}

func (s *Subscriber) Connect() error {
	conn, err := stan.Connect(s.clusterID, s.clientID, stan.NatsURL(s.url))
	if err != nil {
		return err
	}
	s.conn = conn
	log.Printf("Подключено к NATS Streaming: %s", s.url)
	return nil
}

func (s *Subscriber) Subscribe() (stan.Subscription, error) {
	sub, err := s.conn.Subscribe(s.subject, func(msg *stan.Msg) {
		if err := s.processMessage(msg); err != nil {
			log.Printf("Ошибка обработки сообщения (seq=%d): %v", msg.Sequence, err)
		}
	}, stan.DurableName("orders-durable"), stan.SetManualAckMode(), stan.AckWait(60*time.Second), stan.DeliverAllAvailable())
	if err != nil {
		return nil, err
	}
	log.Printf("Подписка создана на тему: %s (durable=orders-durable, manual ack)", s.subject)
	return sub, nil
}

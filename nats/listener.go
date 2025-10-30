package nats

import (
	"encoding/json"
	"fmt"
	"log"
	domain "wb-l0-orders-service/domain"
	usecase "wb-l0-orders-service/usecase"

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
		s.conn.Close()
	}
}

func (s *Subscriber) processMessage(msg *stan.Msg) error {
	log.Printf("Получено сообщение: %s", string(msg.Data))

	var orderData domain.Order
	if err := json.Unmarshal(msg.Data, &orderData); err != nil {
		log.Printf("Ошибка разбора сообщения: %v", err)
		return err
	}

	if validationErr := s.validateOrder(&orderData); validationErr != nil {
		log.Printf("Ошибка валидации заказа: %v", validationErr)
		return validationErr
	}

	if saveErr := s.service.SaveOrder(&orderData); saveErr != nil {
		log.Printf("Ошибка сохранения заказа: %v", saveErr)
		return saveErr
	}

	log.Printf("Заказ %s успешно обработан", orderData.OrderUID)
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
		if processErr := s.processMessage(msg); processErr != nil {
			log.Printf("Ошибка обработки сообщения: %v", processErr)
		}
	}, stan.DeliverAllAvailable())

	if err != nil {
		return nil, err
	}

	log.Printf("Подписка на тему: %s", s.subject)
	return sub, nil
}
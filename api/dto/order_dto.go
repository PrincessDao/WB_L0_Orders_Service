package dto

import (
	"wb-l0-orders-service/domain"
	"time"
)

type OrderDTO struct {
	OrderUID          string      `json:"order_uid"`
	TrackNumber       string      `json:"track_number"`
	Entry             string      `json:"entry"`
	Delivery          DeliveryDTO `json:"delivery"`
	Payment           PaymentDTO  `json:"payment"`
	Items             []ItemDTO   `json:"items"`
	Locale            string      `json:"locale"`
	InternalSignature string      `json:"internal_signature"`
	CustomerID        string      `json:"customer_id"`
	DeliveryService   string      `json:"delivery_service"`
	Shardkey          string      `json:"shardkey"`
	SmID              int         `json:"sm_id"`
	DateCreated       time.Time   `json:"date_created"`
	OofShard          string      `json:"oof_shard"`
}

type DeliveryDTO struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Zip     string `json:"zip"`
	City    string `json:"city"`
	Address string `json:"address"`
	Region  string `json:"region"`
	Email   string `json:"email"`
}

type PaymentDTO struct {
	Transaction  string `json:"transaction"`
	RequestID    string `json:"request_id"`
	Currency     string `json:"currency"`
	Provider     string `json:"provider"`
	Amount       int    `json:"amount"`
	PaymentDt    int64  `json:"payment_dt"`
	Bank         string `json:"bank"`
	DeliveryCost int    `json:"delivery_cost"`
	GoodsTotal   int    `json:"goods_total"`
	CustomFee    int    `json:"custom_fee"`
}

type ItemDTO struct {
	ChrtID      int64  `json:"chrt_id"`
	TrackNumber string `json:"track_number"`
	Price       int    `json:"price"`
	Rid         string `json:"rid"`
	Name        string `json:"name"`
	Sale        int    `json:"sale"`
	Size        string `json:"size"`
	TotalPrice  int    `json:"total_price"`
	NmID        int64  `json:"nm_id"`
	Brand       string `json:"brand"`
	Status      int    `json:"status"`
}

func (d *OrderDTO) ToDomain() *domain.Order {
	items := make([]domain.Item, 0, len(d.Items))
	for _, it := range d.Items {
		items = append(items, domain.Item{
			ChrtID:      it.ChrtID,
			TrackNumber: it.TrackNumber,
			Price:       it.Price,
			Rid:         it.Rid,
			Name:        it.Name,
			Sale:        it.Sale,
			Size:        it.Size,
			TotalPrice:  it.TotalPrice,
			NmID:        it.NmID,
			Brand:       it.Brand,
			Status:      it.Status,
		})
	}
	return &domain.Order{
		OrderUID:          d.OrderUID,
		TrackNumber:       d.TrackNumber,
		Entry:             d.Entry,
		Delivery: domain.Delivery{
			Name:    d.Delivery.Name,
			Phone:   d.Delivery.Phone,
			Zip:     d.Delivery.Zip,
			City:    d.Delivery.City,
			Address: d.Delivery.Address,
			Region:  d.Delivery.Region,
			Email:   d.Delivery.Email,
		},
		Payment: domain.Payment{
			Transaction:  d.Payment.Transaction,
			RequestID:    d.Payment.RequestID,
			Currency:     d.Payment.Currency,
			Provider:     d.Payment.Provider,
			Amount:       d.Payment.Amount,
			PaymentDt:    d.Payment.PaymentDt,
			Bank:         d.Payment.Bank,
			DeliveryCost: d.Payment.DeliveryCost,
			GoodsTotal:   d.Payment.GoodsTotal,
			CustomFee:    d.Payment.CustomFee,
		},
		Items:             items,
		Locale:            d.Locale,
		InternalSignature: d.InternalSignature,
		CustomerID:        d.CustomerID,
		DeliveryService:   d.DeliveryService,
		Shardkey:          d.Shardkey,
		SmID:              d.SmID,
		DateCreated:       d.DateCreated,
		OofShard:          d.OofShard,
	}
}

func FromDomain(o *domain.Order) *OrderDTO {
	items := make([]ItemDTO, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, ItemDTO{
			ChrtID:      it.ChrtID,
			TrackNumber: it.TrackNumber,
			Price:       it.Price,
			Rid:         it.Rid,
			Name:        it.Name,
			Sale:        it.Sale,
			Size:        it.Size,
			TotalPrice:  it.TotalPrice,
			NmID:        it.NmID,
			Brand:       it.Brand,
			Status:      it.Status,
		})
	}
	return &OrderDTO{
		OrderUID:          o.OrderUID,
		TrackNumber:       o.TrackNumber,
		Entry:             o.Entry,
		Delivery: DeliveryDTO{
			Name:    o.Delivery.Name,
			Phone:   o.Delivery.Phone,
			Zip:     o.Delivery.Zip,
			City:    o.Delivery.City,
			Address: o.Delivery.Address,
			Region:  o.Delivery.Region,
			Email:   o.Delivery.Email,
		},
		Payment: PaymentDTO{
			Transaction:  o.Payment.Transaction,
			RequestID:    o.Payment.RequestID,
			Currency:     o.Payment.Currency,
			Provider:     o.Payment.Provider,
			Amount:       o.Payment.Amount,
			PaymentDt:    o.Payment.PaymentDt,
			Bank:         o.Payment.Bank,
			DeliveryCost: o.Payment.DeliveryCost,
			GoodsTotal:   o.Payment.GoodsTotal,
			CustomFee:    o.Payment.CustomFee,
		},
		Items:             items,
		Locale:            o.Locale,
		InternalSignature: o.InternalSignature,
		CustomerID:        o.CustomerID,
		DeliveryService:   o.DeliveryService,
		Shardkey:          o.Shardkey,
		SmID:              o.SmID,
		DateCreated:       o.DateCreated,
		OofShard:          o.OofShard,
	}
}

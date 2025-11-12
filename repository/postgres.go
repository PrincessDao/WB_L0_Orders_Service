package repository

import (
	"context"
	"database/sql"
	"encoding/json"

	"wb-l0-orders-service/api/dto"
	"wb-l0-orders-service/domain"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Save(ctx context.Context, order *domain.Order) error {
	dtoOrder := dto.FromDomain(order)
	deliveryJSON, _ := json.Marshal(dtoOrder.Delivery)
	paymentJSON, _ := json.Marshal(dtoOrder.Payment)

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO orders(
			order_uid, track_number, entry, customer_id, delivery_service,
			shardkey, sm_id, locale, internal_signature, date_created,
			oof_shard, delivery, payment
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT (order_uid) DO UPDATE
		SET track_number = EXCLUDED.track_number,
		    entry = EXCLUDED.entry,
		    customer_id = EXCLUDED.customer_id,
		    delivery_service = EXCLUDED.delivery_service,
		    shardkey = EXCLUDED.shardkey,
		    sm_id = EXCLUDED.sm_id,
		    locale = EXCLUDED.locale,
		    internal_signature = EXCLUDED.internal_signature,
		    date_created = EXCLUDED.date_created,
		    oof_shard = EXCLUDED.oof_shard,
		    delivery = EXCLUDED.delivery,
		    payment = EXCLUDED.payment
	`, dtoOrder.OrderUID, dtoOrder.TrackNumber, dtoOrder.Entry, dtoOrder.CustomerID, dtoOrder.DeliveryService,
		dtoOrder.Shardkey, dtoOrder.SmID, dtoOrder.Locale, dtoOrder.InternalSignature, dtoOrder.DateCreated,
		dtoOrder.OofShard, deliveryJSON, paymentJSON)
	if err != nil {
		return err
	}

	for _, item := range dtoOrder.Items {
		_, err := r.db.ExecContext(ctx, `
			INSERT INTO items(
				chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status, order_uid
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		`, item.ChrtID, item.TrackNumber, item.Price, item.Rid, item.Name, item.Sale,
			item.Size, item.TotalPrice, item.NmID, item.Brand, item.Status, dtoOrder.OrderUID)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *PostgresRepository) GetByUID(ctx context.Context, uid string) (*domain.Order, error) {
	orderDTO := &dto.OrderDTO{}
	var deliveryJSON, paymentJSON []byte

	row := r.db.QueryRowContext(ctx, `
		SELECT order_uid, track_number, entry, customer_id, delivery_service,
		       shardkey, sm_id, locale, internal_signature, date_created,
		       oof_shard, delivery, payment
		FROM orders WHERE order_uid=$1
	`, uid)

	err := row.Scan(&orderDTO.OrderUID, &orderDTO.TrackNumber, &orderDTO.Entry, &orderDTO.CustomerID,
		&orderDTO.DeliveryService, &orderDTO.Shardkey, &orderDTO.SmID, &orderDTO.Locale,
		&orderDTO.InternalSignature, &orderDTO.DateCreated, &orderDTO.OofShard,
		&deliveryJSON, &paymentJSON)
	if err != nil {
		return nil, err
	}

	json.Unmarshal(deliveryJSON, &orderDTO.Delivery)
	json.Unmarshal(paymentJSON, &orderDTO.Payment)

	rows, err := r.db.QueryContext(ctx, `
		SELECT chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status
		FROM items WHERE order_uid=$1
	`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]dto.ItemDTO, 0)
	for rows.Next() {
		var item dto.ItemDTO
		if err := rows.Scan(&item.ChrtID, &item.TrackNumber, &item.Price, &item.Rid,
			&item.Name, &item.Sale, &item.Size, &item.TotalPrice, &item.NmID, &item.Brand, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	orderDTO.Items = items

	return orderDTO.ToDomain(), nil
}

func (r *PostgresRepository) ListAll(ctx context.Context) ([]*domain.Order, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT order_uid FROM orders`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]*domain.Order, 0)
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, err
		}
		order, err := r.GetByUID(ctx, uid)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *PostgresRepository) Close() error {
	if r.db != nil {
		return r.db.Close()
	}
	return nil
}

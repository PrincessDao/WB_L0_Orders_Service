package repository

import (
	"database/sql"
	"fmt"
	"log"
	domain "wb-l0-orders-service/domain"

	_ "github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(connStr string) (*PostgresRepository, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Close() {
	r.db.Close()
}

func (r *PostgresRepository) SaveOrder(order *domain.Order) error {
	exists, err := r.orderExists(order.OrderUID)
	if err != nil {
		return fmt.Errorf("failed to check order existence: %v", err)
	}
	if exists {
		return fmt.Errorf("order with UID %s already exists", order.OrderUID)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	orderQuery := `INSERT INTO orders (
		order_uid, track_number, entry, locale, internal_signature, 
		customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	_, err = tx.Exec(orderQuery,
		order.OrderUID,
		order.TrackNumber,
		order.Entry,
		order.Locale,
		order.InternalSignature,
		order.CustomerID,
		order.DeliveryService,
		order.Shardkey,
		order.SmID,
		order.DateCreated,
		order.OofShard,
	)
	if err != nil {
		return fmt.Errorf("failed to insert order: %v", err)
	}

	deliveryQuery := `INSERT INTO deliveries (
		order_uid, name, phone, zip, city, address, region, email
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err = tx.Exec(deliveryQuery,
		order.OrderUID,
		order.Delivery.Name,
		order.Delivery.Phone,
		order.Delivery.Zip,
		order.Delivery.City,
		order.Delivery.Address,
		order.Delivery.Region,
		order.Delivery.Email,
	)
	if err != nil {
		return fmt.Errorf("failed to insert delivery: %v", err)
	}

	paymentQuery := `INSERT INTO payments (
		transaction, request_id, currency, provider, amount, 
		payment_dt, bank, delivery_cost, goods_total, custom_fee
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err = tx.Exec(paymentQuery,
		order.Payment.Transaction,
		order.Payment.RequestID,
		order.Payment.Currency,
		order.Payment.Provider,
		order.Payment.Amount,
		order.Payment.PaymentDt,
		order.Payment.Bank,
		order.Payment.DeliveryCost,
		order.Payment.GoodsTotal,
		order.Payment.CustomFee,
	)
	if err != nil {
		return fmt.Errorf("failed to insert payment: %v", err)
	}

	itemQuery := `INSERT INTO items (
		order_uid, chrt_id, track_number, price, rid, name, 
		sale, size, total_price, nm_id, brand, status
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	for _, item := range order.Items {
		_, err = tx.Exec(itemQuery,
			order.OrderUID,
			item.ChrtID,
			item.TrackNumber,
			item.Price,
			item.Rid,
			item.Name,
			item.Sale,
			item.Size,
			item.TotalPrice,
			item.NmID,
			item.Brand,
			item.Status,
		)
		if err != nil {
			return fmt.Errorf("failed to insert item: %v", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	log.Printf("Order %s saved successfully", order.OrderUID)
	return nil
}

func (r *PostgresRepository) orderExists(orderUID string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM orders WHERE order_uid = $1)"
	err := r.db.QueryRow(query, orderUID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *PostgresRepository) GetOrderByUID(orderUID string) (*domain.Order, error) {
	orderQuery := `SELECT
		order_uid, track_number, entry, locale, internal_signature,
		customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard
	FROM orders WHERE order_uid = $1`

	order := &domain.Order{}
	err := r.db.QueryRow(orderQuery, orderUID).Scan(
		&order.OrderUID,
		&order.TrackNumber,
		&order.Entry,
		&order.Locale,
		&order.InternalSignature,
		&order.CustomerID,
		&order.DeliveryService,
		&order.Shardkey,
		&order.SmID,
		&order.DateCreated,
		&order.OofShard,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order not found: %s", orderUID)
		}
		return nil, fmt.Errorf("failed to get order: %v", err)
	}

	deliveryQuery := `SELECT
		name, phone, zip, city, address, region, email
	FROM deliveries WHERE order_uid = $1`

	delivery := &domain.Delivery{}
	err = r.db.QueryRow(deliveryQuery, orderUID).Scan(
		&delivery.Name,
		&delivery.Phone,
		&delivery.Zip,
		&delivery.City,
		&delivery.Address,
		&delivery.Region,
		&delivery.Email,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get delivery: %v", err)
	}
	order.Delivery = *delivery

	paymentQuery := `SELECT
		transaction, request_id, currency, provider, amount,
		payment_dt, bank, delivery_cost, goods_total, custom_fee
	FROM payments WHERE transaction = $1`

	payment := &domain.Payment{}
	err = r.db.QueryRow(paymentQuery, orderUID).Scan(
		&payment.Transaction,
		&payment.RequestID,
		&payment.Currency,
		&payment.Provider,
		&payment.Amount,
		&payment.PaymentDt,
		&payment.Bank,
		&payment.DeliveryCost,
		&payment.GoodsTotal,
		&payment.CustomFee,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment: %v", err)
	}
	order.Payment = *payment

	itemsQuery := `SELECT
		chrt_id, track_number, price, rid, name, sale, size,
		total_price, nm_id, brand, status
	FROM items WHERE order_uid = $1`

	rows, err := r.db.Query(itemsQuery, orderUID)
	if err != nil {
		return nil, fmt.Errorf("failed to get items: %v", err)
	}
	defer rows.Close()

	var items []domain.Item
	for rows.Next() {
		item := domain.Item{}
		err := rows.Scan(
			&item.ChrtID,
			&item.TrackNumber,
			&item.Price,
			&item.Rid,
			&item.Name,
			&item.Sale,
			&item.Size,
			&item.TotalPrice,
			&item.NmID,
			&item.Brand,
			&item.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan item: %v", err)
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating items: %v", err)
	}

	order.Items = items
	return order, nil
}

func (r *PostgresRepository) GetAllOrders() ([]domain.Order, error) {
	orderUIDsQuery := `SELECT order_uid FROM orders`
	rows, err := r.db.Query(orderUIDsQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get order UIDs: %v", err)
	}
	defer rows.Close()

	var orders []domain.Order
	var orderUIDs []string

	for rows.Next() {
		var orderUID string
		if err := rows.Scan(&orderUID); err != nil {
			return nil, fmt.Errorf("failed to scan order UID: %v", err)
		}
		orderUIDs = append(orderUIDs, orderUID)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating order UIDs: %v", err)
	}

	for _, orderUID := range orderUIDs {
		order, err := r.GetOrderByUID(orderUID)
		if err != nil {
			log.Printf("Warning: failed to get order %s: %v", orderUID, err)
			continue
		}
		orders = append(orders, *order)
	}

	log.Printf("Loaded %d orders from database", len(orders))
	return orders, nil
}

func (r *PostgresRepository) InitDB() error {
	createTablesSQL := `
    CREATE TABLE IF NOT EXISTS orders (
        order_uid VARCHAR(255) PRIMARY KEY,
        track_number VARCHAR(255),
        entry VARCHAR(50),
        locale VARCHAR(10),
        internal_signature VARCHAR(255),
        customer_id VARCHAR(255),
        delivery_service VARCHAR(100),
        shardkey VARCHAR(50),
        sm_id INTEGER,
        date_created TIMESTAMP WITH TIME ZONE,
        oof_shard VARCHAR(50)
    );

    CREATE TABLE IF NOT EXISTS deliveries (
        id SERIAL PRIMARY KEY,
        order_uid VARCHAR(255) REFERENCES orders(order_uid) ON DELETE CASCADE,
        name VARCHAR(255) NOT NULL,
        phone VARCHAR(50),
        zip VARCHAR(50),
        city VARCHAR(100),
        address TEXT,
        region VARCHAR(100),
        email VARCHAR(255)
    );

    CREATE TABLE IF NOT EXISTS payments (
        transaction VARCHAR(255) PRIMARY KEY REFERENCES orders(order_uid) ON DELETE CASCADE,
        request_id VARCHAR(255),
        currency VARCHAR(10),
        provider VARCHAR(100),
        amount INTEGER,
        payment_dt BIGINT,
        bank VARCHAR(100),
        delivery_cost INTEGER,
        goods_total INTEGER,
        custom_fee INTEGER
    );

    CREATE TABLE IF NOT EXISTS items (
        id SERIAL PRIMARY KEY,
        order_uid VARCHAR(255) REFERENCES orders(order_uid) ON DELETE CASCADE,
        chrt_id BIGINT,
        track_number VARCHAR(255),
        price INTEGER,
        rid VARCHAR(255),
        name VARCHAR(255),
        sale INTEGER,
        size VARCHAR(50),
        total_price INTEGER,
        nm_id BIGINT,
        brand VARCHAR(255),
        status INTEGER
    );
    `

	_, err := r.db.Exec(createTablesSQL)
	if err != nil {
		return fmt.Errorf("failed to create tables: %v", err)
	}

	log.Println("Database tables initialized successfully")
	return nil
}

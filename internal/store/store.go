package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kori/flash-sale/internal/events"
	"github.com/kori/flash-sale/internal/model"
)

var ErrNotFound = errors.New("not found")

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) EnsureUserByPhone(ctx context.Context, phone string) (model.User, error) {
	var user model.User
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (id, phone)
		VALUES ($1, $2)
		ON CONFLICT (phone) DO UPDATE SET phone = EXCLUDED.phone
		RETURNING id, phone, created_at
	`, uuid.NewString(), phone).Scan(&user.ID, &user.Phone, &user.CreatedAt)
	return user, err
}

func (r *Repository) GetProducts(ctx context.Context) ([]model.Product, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.name, p.description, p.image_url, p.original_price_cents,
		       COALESCE(si.id::text, ''), COALESCE(si.price_cents, 0), COALESCE(si.stock_total, 0),
		       ss.starts_at, ss.ends_at
		FROM products p
		LEFT JOIN LATERAL (
			SELECT si.id, si.price_cents, si.stock_total, si.session_id
			FROM seckill_items si
			JOIN seckill_sessions ss ON ss.id = si.session_id
			WHERE si.product_id = p.id AND ss.ends_at > NOW()
			ORDER BY ss.starts_at ASC
			LIMIT 1
		) si ON true
		LEFT JOIN seckill_sessions ss ON ss.id = si.session_id
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := make([]model.Product, 0)
	for rows.Next() {
		var product model.Product
		var startsAt, endsAt *time.Time
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.ImageURL,
			&product.OriginalPriceCents,
			&product.SeckillItemID,
			&product.SeckillPriceCents,
			&product.StockTotal,
			&startsAt,
			&endsAt,
		); err != nil {
			return nil, err
		}
		product.SessionStartsAt = startsAt
		product.SessionEndsAt = endsAt
		products = append(products, product)
	}
	return products, rows.Err()
}

func (r *Repository) GetProduct(ctx context.Context, productID string) (model.Product, error) {
	var product model.Product
	var startsAt, endsAt *time.Time
	err := r.db.QueryRow(ctx, `
		SELECT p.id, p.name, p.description, p.image_url, p.original_price_cents,
		       COALESCE(si.id::text, ''), COALESCE(si.price_cents, 0), COALESCE(si.stock_total, 0),
		       ss.starts_at, ss.ends_at
		FROM products p
		LEFT JOIN LATERAL (
			SELECT si.id, si.price_cents, si.stock_total, si.session_id
			FROM seckill_items si
			JOIN seckill_sessions ss ON ss.id = si.session_id
			WHERE si.product_id = p.id AND ss.ends_at > NOW()
			ORDER BY ss.starts_at ASC
			LIMIT 1
		) si ON true
		LEFT JOIN seckill_sessions ss ON ss.id = si.session_id
		WHERE p.id = $1
	`, productID).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.ImageURL,
		&product.OriginalPriceCents,
		&product.SeckillItemID,
		&product.SeckillPriceCents,
		&product.StockTotal,
		&startsAt,
		&endsAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Product{}, ErrNotFound
	}
	product.SessionStartsAt = startsAt
	product.SessionEndsAt = endsAt
	return product, err
}

func (r *Repository) GetSeckillItem(ctx context.Context, itemID string) (model.SeckillItem, error) {
	var item model.SeckillItem
	err := r.db.QueryRow(ctx, `
		SELECT si.id, si.session_id, si.product_id, si.price_cents, si.stock_total, si.limit_per_user,
		       ss.starts_at, ss.ends_at
		FROM seckill_items si
		JOIN seckill_sessions ss ON ss.id = si.session_id
		WHERE si.id = $1
	`, itemID).Scan(
		&item.ID,
		&item.SessionID,
		&item.ProductID,
		&item.PriceCents,
		&item.StockTotal,
		&item.LimitPerUser,
		&item.SessionStartsAt,
		&item.SessionEndsAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.SeckillItem{}, ErrNotFound
	}
	return item, err
}

func (r *Repository) ListOrdersByUser(ctx context.Context, userID string) ([]model.Order, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, attempt_id, user_id, product_id, seckill_item_id, quantity, amount_cents, status, payment_deadline, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	orders := make([]model.Order, 0)
	for rows.Next() {
		var order model.Order
		if err := rows.Scan(&order.ID, &order.AttemptID, &order.UserID, &order.ProductID, &order.SeckillItemID, &order.Quantity, &order.AmountCents, &order.Status, &order.PaymentDeadline, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

func (r *Repository) GetOrderByUser(ctx context.Context, userID, orderID string) (model.Order, error) {
	var order model.Order
	err := r.db.QueryRow(ctx, `
		SELECT id, attempt_id, user_id, product_id, seckill_item_id, quantity, amount_cents, status, payment_deadline, created_at, updated_at
		FROM orders WHERE id = $1 AND user_id = $2
	`, orderID, userID).Scan(&order.ID, &order.AttemptID, &order.UserID, &order.ProductID, &order.SeckillItemID, &order.Quantity, &order.AmountCents, &order.Status, &order.PaymentDeadline, &order.CreatedAt, &order.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrNotFound
	}
	return order, err
}

func (r *Repository) GetOrder(ctx context.Context, orderID string) (model.Order, error) {
	var order model.Order
	err := r.db.QueryRow(ctx, `
		SELECT id, attempt_id, user_id, product_id, seckill_item_id, quantity, amount_cents, status, payment_deadline, created_at, updated_at
		FROM orders WHERE id = $1
	`, orderID).Scan(&order.ID, &order.AttemptID, &order.UserID, &order.ProductID, &order.SeckillItemID, &order.Quantity, &order.AmountCents, &order.Status, &order.PaymentDeadline, &order.CreatedAt, &order.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrNotFound
	}
	return order, err
}

func (r *Repository) CreateOrderFromAttempt(ctx context.Context, payload events.SeckillOrderRequested, paymentTTL time.Duration) (model.Order, bool, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return model.Order{}, false, err
	}
	defer tx.Rollback(ctx)

	var existing model.Order
	err = tx.QueryRow(ctx, `
		SELECT id, attempt_id, user_id, product_id, seckill_item_id, quantity, amount_cents, status, payment_deadline, created_at, updated_at
		FROM orders WHERE attempt_id = $1
	`, payload.AttemptID).Scan(&existing.ID, &existing.AttemptID, &existing.UserID, &existing.ProductID, &existing.SeckillItemID, &existing.Quantity, &existing.AmountCents, &existing.Status, &existing.PaymentDeadline, &existing.CreatedAt, &existing.UpdatedAt)
	if err == nil {
		return existing, false, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, false, err
	}

	now := time.Now().UTC()
	order := model.Order{
		ID:              uuid.NewString(),
		AttemptID:       payload.AttemptID,
		UserID:          payload.UserID,
		ProductID:       payload.ProductID,
		SeckillItemID:   payload.SeckillItemID,
		Quantity:        1,
		AmountCents:     payload.AmountCents,
		Status:          model.OrderStatusPendingPayment,
		PaymentDeadline: now.Add(paymentTTL),
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO orders (id, attempt_id, user_id, product_id, seckill_item_id, quantity, amount_cents, status, payment_deadline)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, order.ID, order.AttemptID, order.UserID, order.ProductID, order.SeckillItemID, order.Quantity, order.AmountCents, order.Status, order.PaymentDeadline); err != nil {
		return model.Order{}, false, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO order_events (order_id, event_type, payload)
		VALUES ($1, $2, jsonb_build_object('attempt_id', $3))
	`, order.ID, "ORDER_CREATED", order.AttemptID); err != nil {
		return model.Order{}, false, err
	}
	if err := tx.QueryRow(ctx, `
		SELECT created_at, updated_at FROM orders WHERE id = $1
	`, order.ID).Scan(&order.CreatedAt, &order.UpdatedAt); err != nil {
		return model.Order{}, false, err
	}
	return order, true, tx.Commit(ctx)
}

func (r *Repository) CreateOrGetPayment(ctx context.Context, userID, orderID string, paymentTTL time.Duration) (model.Payment, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return model.Payment{}, err
	}
	defer tx.Rollback(ctx)

	order, err := r.GetOrder(ctx, orderID)
	if err != nil {
		return model.Payment{}, err
	}
	if order.UserID != userID {
		return model.Payment{}, ErrNotFound
	}

	var existing model.Payment
	err = tx.QueryRow(ctx, `
		SELECT id, order_id, user_id, amount_cents, status, expires_at, created_at, updated_at
		FROM payments WHERE order_id = $1
	`, orderID).Scan(&existing.ID, &existing.OrderID, &existing.UserID, &existing.AmountCents, &existing.Status, &existing.ExpiresAt, &existing.CreatedAt, &existing.UpdatedAt)
	if err == nil {
		return existing, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, err
	}

	payment := model.Payment{
		ID:          uuid.NewString(),
		OrderID:     order.ID,
		UserID:      userID,
		AmountCents: order.AmountCents,
		Status:      model.PaymentStatusInit,
		ExpiresAt:   time.Now().UTC().Add(paymentTTL),
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO payments (id, order_id, user_id, amount_cents, status, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, payment.ID, payment.OrderID, payment.UserID, payment.AmountCents, payment.Status, payment.ExpiresAt); err != nil {
		return model.Payment{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO payment_events (payment_id, event_type, payload)
		VALUES ($1, $2, jsonb_build_object('order_id', $3))
	`, payment.ID, "PAYMENT_INIT", payment.OrderID); err != nil {
		return model.Payment{}, err
	}
	if err := tx.QueryRow(ctx, `
		SELECT created_at, updated_at FROM payments WHERE id = $1
	`, payment.ID).Scan(&payment.CreatedAt, &payment.UpdatedAt); err != nil {
		return model.Payment{}, err
	}
	return payment, tx.Commit(ctx)
}

func (r *Repository) GetPayment(ctx context.Context, paymentID string) (model.Payment, error) {
	var payment model.Payment
	err := r.db.QueryRow(ctx, `
		SELECT id, order_id, user_id, amount_cents, status, expires_at, created_at, updated_at
		FROM payments WHERE id = $1
	`, paymentID).Scan(&payment.ID, &payment.OrderID, &payment.UserID, &payment.AmountCents, &payment.Status, &payment.ExpiresAt, &payment.CreatedAt, &payment.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, ErrNotFound
	}
	return payment, err
}

func (r *Repository) TransitionPayment(ctx context.Context, paymentID, nextStatus string) (model.Payment, model.Order, bool, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return model.Payment{}, model.Order{}, false, err
	}
	defer tx.Rollback(ctx)

	var payment model.Payment
	err = tx.QueryRow(ctx, `
		SELECT id, order_id, user_id, amount_cents, status, expires_at, created_at, updated_at
		FROM payments WHERE id = $1 FOR UPDATE
	`, paymentID).Scan(&payment.ID, &payment.OrderID, &payment.UserID, &payment.AmountCents, &payment.Status, &payment.ExpiresAt, &payment.CreatedAt, &payment.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Payment{}, model.Order{}, false, ErrNotFound
		}
		return model.Payment{}, model.Order{}, false, err
	}
	if payment.Status != model.PaymentStatusInit {
		var order model.Order
		if err := tx.QueryRow(ctx, `
			SELECT id, attempt_id, user_id, product_id, seckill_item_id, quantity, amount_cents, status, payment_deadline, created_at, updated_at
			FROM orders WHERE id = $1
		`, payment.OrderID).Scan(&order.ID, &order.AttemptID, &order.UserID, &order.ProductID, &order.SeckillItemID, &order.Quantity, &order.AmountCents, &order.Status, &order.PaymentDeadline, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return model.Payment{}, model.Order{}, false, err
		}
		return payment, order, false, tx.Commit(ctx)
	}
	if !model.CanTransitionPayment(payment.Status, nextStatus) {
		return payment, model.Order{}, false, tx.Commit(ctx)
	}

	if _, err := tx.Exec(ctx, `UPDATE payments SET status = $1, updated_at = NOW() WHERE id = $2`, nextStatus, paymentID); err != nil {
		return model.Payment{}, model.Order{}, false, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO payment_events (payment_id, event_type, payload)
		VALUES ($1, $2, '{}'::jsonb)
	`, payment.ID, nextStatus); err != nil {
		return model.Payment{}, model.Order{}, false, err
	}
	payment.Status = nextStatus
	payment.UpdatedAt = time.Now().UTC()

	var order model.Order
	err = tx.QueryRow(ctx, `
		SELECT id, attempt_id, user_id, product_id, seckill_item_id, quantity, amount_cents, status, payment_deadline, created_at, updated_at
		FROM orders WHERE id = $1 FOR UPDATE
	`, payment.OrderID).Scan(&order.ID, &order.AttemptID, &order.UserID, &order.ProductID, &order.SeckillItemID, &order.Quantity, &order.AmountCents, &order.Status, &order.PaymentDeadline, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return model.Payment{}, model.Order{}, false, err
	}
	return payment, order, true, tx.Commit(ctx)
}

func (r *Repository) MarkOrderPaid(ctx context.Context, orderID string) (model.Order, bool, error) {
	return r.updateOrderStatus(ctx, orderID, model.OrderStatusPendingPayment, model.OrderStatusPaid, "ORDER_PAID")
}

func (r *Repository) MarkOrderCancelled(ctx context.Context, orderID string) (model.Order, bool, error) {
	return r.updateOrderStatus(ctx, orderID, model.OrderStatusPendingPayment, model.OrderStatusCancelled, "ORDER_CANCELLED")
}

func (r *Repository) updateOrderStatus(ctx context.Context, orderID, from, to, eventType string) (model.Order, bool, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return model.Order{}, false, err
	}
	defer tx.Rollback(ctx)

	var order model.Order
	err = tx.QueryRow(ctx, `
		SELECT id, attempt_id, user_id, product_id, seckill_item_id, quantity, amount_cents, status, payment_deadline, created_at, updated_at
		FROM orders WHERE id = $1 FOR UPDATE
	`, orderID).Scan(&order.ID, &order.AttemptID, &order.UserID, &order.ProductID, &order.SeckillItemID, &order.Quantity, &order.AmountCents, &order.Status, &order.PaymentDeadline, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Order{}, false, ErrNotFound
		}
		return model.Order{}, false, err
	}
	if order.Status != from {
		return order, false, tx.Commit(ctx)
	}
	if !model.CanTransitionOrder(from, to) {
		return order, false, tx.Commit(ctx)
	}
	if _, err := tx.Exec(ctx, `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`, to, orderID); err != nil {
		return model.Order{}, false, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO order_events (order_id, event_type, payload)
		VALUES ($1, $2, '{}'::jsonb)
	`, order.ID, eventType); err != nil {
		return model.Order{}, false, err
	}
	order.Status = to
	order.UpdatedAt = time.Now().UTC()
	return order, true, tx.Commit(ctx)
}

func (r *Repository) ListExpiredPayments(ctx context.Context, before time.Time, limit int) ([]model.Payment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, order_id, user_id, amount_cents, status, expires_at, created_at, updated_at
		FROM payments
		WHERE status = $1 AND expires_at < $2
		ORDER BY expires_at ASC
		LIMIT $3
	`, model.PaymentStatusInit, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	payments := make([]model.Payment, 0)
	for rows.Next() {
		var payment model.Payment
		if err := rows.Scan(&payment.ID, &payment.OrderID, &payment.UserID, &payment.AmountCents, &payment.Status, &payment.ExpiresAt, &payment.CreatedAt, &payment.UpdatedAt); err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}
	return payments, rows.Err()
}

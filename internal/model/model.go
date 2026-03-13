package model

import "time"

const (
	OrderStatusPendingPayment = "PENDING_PAYMENT"
	OrderStatusPaid           = "PAID"
	OrderStatusCancelled      = "CANCELLED"

	PaymentStatusInit    = "INIT"
	PaymentStatusSuccess = "SUCCESS"
	PaymentStatusFailed  = "FAILED"
	PaymentStatusExpired = "EXPIRED"

	AttemptStatusQueued       = "QUEUED"
	AttemptStatusRejected     = "REJECTED"
	AttemptStatusOrderCreated = "ORDER_CREATED"
	AttemptStatusPaid         = "PAID"
	AttemptStatusCancelled    = "CANCELLED"
)

type User struct {
	ID        string    `json:"id"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
}

type Product struct {
	ID                 string     `json:"id"`
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	ImageURL           string     `json:"image_url"`
	OriginalPriceCents int64      `json:"original_price_cents"`
	SeckillItemID      string     `json:"seckill_item_id,omitempty"`
	SeckillPriceCents  int64      `json:"seckill_price_cents,omitempty"`
	StockTotal         int        `json:"stock_total,omitempty"`
	SessionStartsAt    *time.Time `json:"session_starts_at,omitempty"`
	SessionEndsAt      *time.Time `json:"session_ends_at,omitempty"`
}

type SeckillItem struct {
	ID              string    `json:"id"`
	SessionID       string    `json:"session_id"`
	ProductID       string    `json:"product_id"`
	PriceCents      int64     `json:"price_cents"`
	StockTotal      int       `json:"stock_total"`
	LimitPerUser    int       `json:"limit_per_user"`
	SessionStartsAt time.Time `json:"session_starts_at"`
	SessionEndsAt   time.Time `json:"session_ends_at"`
}

type Order struct {
	ID              string    `json:"id"`
	AttemptID       string    `json:"attempt_id"`
	UserID          string    `json:"user_id"`
	ProductID       string    `json:"product_id"`
	SeckillItemID   string    `json:"seckill_item_id"`
	Quantity        int       `json:"quantity"`
	AmountCents     int64     `json:"amount_cents"`
	Status          string    `json:"status"`
	PaymentDeadline time.Time `json:"payment_deadline"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Payment struct {
	ID          string    `json:"id"`
	OrderID     string    `json:"order_id"`
	UserID      string    `json:"user_id"`
	AmountCents int64     `json:"amount_cents"`
	Status      string    `json:"status"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Attempt struct {
	AttemptID     string `json:"attempt_id"`
	Status        string `json:"status"`
	Reason        string `json:"reason,omitempty"`
	UserID        string `json:"user_id,omitempty"`
	ProductID     string `json:"product_id,omitempty"`
	SeckillItemID string `json:"seckill_item_id,omitempty"`
	OrderID       string `json:"order_id,omitempty"`
	AmountCents   int64  `json:"amount_cents,omitempty"`
	UpdatedAt     string `json:"updated_at,omitempty"`
}

type SMSRequest struct {
	Phone string `json:"phone"`
}

type SMSResponse struct {
	Phone     string `json:"phone"`
	Code      string `json:"code"`
	ExpiresIn int64  `json:"expires_in_seconds"`
}

type LoginRequest struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreateAttemptRequest struct {
	SeckillItemID string `json:"seckill_item_id"`
}

type CreateAttemptResponse struct {
	AttemptID string `json:"attempt_id"`
	Status    string `json:"status"`
	Reason    string `json:"reason,omitempty"`
}

type CreatePaymentRequest struct {
	OrderID string `json:"order_id"`
}

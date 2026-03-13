# Architecture

## Request Flow

1. `gateway` verifies JWT and forwards user identity headers to downstream services.
2. `catalog-service` serves product and active seckill item information from PostgreSQL.
3. `seckill-service` loads the seckill item from PostgreSQL, warms Redis stock, runs a Lua script for stock deduction and duplicate-user blocking, then publishes `seckill.order.requested`.
4. `order-service` consumes the request event, creates an order in PostgreSQL, updates Redis attempt state, and waits for payment result events.
5. `payment-service` creates mock payments, emits success/failure/expired Kafka events, and `order-service` completes or cancels the order.
6. `seckill-service` consumes `stock.released` and returns Redis stock when payment fails or expires.

## State Models

- Attempt: `QUEUED -> ORDER_CREATED -> PAID | CANCELLED`, or direct `REJECTED`
- Order: `PENDING_PAYMENT -> PAID | CANCELLED`
- Payment: `INIT -> SUCCESS | FAILED | EXPIRED`

## Tradeoffs

- PostgreSQL is the final source of truth; Redis is only the hot-path coordination layer.
- Kafka is used for async order creation and compensation instead of distributed transactions.
- The current implementation shares one PostgreSQL schema across services for faster demo delivery.


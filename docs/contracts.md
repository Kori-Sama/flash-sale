# Contracts

## Public REST

- `POST /api/v1/auth/sms/send`
- `POST /api/v1/auth/login`
- `GET /api/v1/products`
- `GET /api/v1/products/:productId`
- `POST /api/v1/seckill/attempts`
- `GET /api/v1/seckill/attempts/:attemptId`
- `GET /api/v1/orders`
- `GET /api/v1/orders/:orderId`
- `POST /api/v1/payments`
- `POST /api/v1/payments/:paymentId/mock-success`
- `POST /api/v1/payments/:paymentId/mock-fail`

## Kafka Topics

- `seckill.order.requested`: emitted by `seckill-service`, consumed by `order-service`
- `order.created`: emitted by `order-service`
- `payment.succeeded`: emitted by `payment-service`, consumed by `order-service`
- `payment.failed`: emitted by `payment-service`, consumed by `order-service`
- `payment.expired`: emitted by `payment-service`, consumed by `order-service`
- `stock.released`: emitted by `order-service`, consumed by `seckill-service`

## Redis Keys

- `sms:{phone}`: mock SMS code
- `stock:item:{itemID}`: remaining seckill stock
- `stock:user:{itemID}:{userID}`: duplicate purchase lock
- `attempt:{attemptID}`: attempt state for polling


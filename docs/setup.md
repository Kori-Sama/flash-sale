# Setup

For the primary local Kubernetes workflow, use [`docs/minikube.md`](/Users/kori/Code/flash-sale/docs/minikube.md). This page documents the non-Kubernetes process for running services directly on your machine.

## Shared Environment Variables

- `POSTGRES_DSN`: PostgreSQL DSN, for example `postgres://flash:flash@localhost:5432/flashsale?sslmode=disable`
- `REDIS_ADDR`: Redis host:port
- `REDIS_PASSWORD`: Redis password, optional
- `KAFKA_BROKERS`: comma-separated brokers, for example `localhost:9092`
- `JWT_SECRET`: shared JWT signing secret
- `OTEL_EXPORTER_OTLP_ENDPOINT`: optional OTLP endpoint
- `HTTP_ADDR`: listen address, defaults vary per service

## Per-Service Upstreams

Gateway uses the following upstreams:

- `AUTH_SERVICE_URL`
- `CATALOG_SERVICE_URL`
- `SECKILL_SERVICE_URL`
- `ORDER_SERVICE_URL`
- `PAYMENT_SERVICE_URL`

## Boot Order

1. Apply [`001_init.sql`](/Users/kori/Code/flash-sale/deploy/migrations/001_init.sql)
2. Apply [`002_seed.sql`](/Users/kori/Code/flash-sale/deploy/migrations/002_seed.sql)
3. Start `auth-service`, `catalog-service`, `seckill-service`, `order-service`, `payment-service`, then `gateway`
4. Start the frontend with `cd web && npm run dev`

## Frontend API Routing

- Vite development mode proxies `/api` to `http://localhost:8080`
- Kubernetes mode serves the frontend from Nginx and proxies `/api` to the in-cluster `gateway` service


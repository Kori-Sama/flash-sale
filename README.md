# Flash Sale

Distributed flash sale demo system with a React + TypeScript frontend and Go microservices backed by PostgreSQL, Redis, Kafka, and Kubernetes.

The primary local deployment target is Minikube.

## Services

- `gateway`: public REST API, JWT auth, request forwarding, rate limiting.
- `auth-service`: SMS code simulation and JWT login.
- `catalog-service`: products and active seckill item lookup.
- `seckill-service`: Redis-backed inventory pre-deduction and Kafka attempt publishing.
- `order-service`: asynchronous order creation, state transitions, and compensation.
- `payment-service`: mock payment creation, manual success/failure triggers, expiry scanner.
- `web`: static frontend served by Nginx, proxying `/api` to `gateway` inside Kubernetes.

## Stack

- Frontend: Vite, React, TypeScript, React Router, TanStack Query, Zustand
- Backend: Go, Chi, pgx, redis, kafka-go, slog, OpenTelemetry, Prometheus
- Infra: PostgreSQL, Redis, Kafka, Kubernetes, Minikube, Docker

## Quick Start

1. Follow the Minikube workflow in [`docs/minikube.md`](/Users/kori/Code/flash-sale/docs/minikube.md).
2. For non-Kubernetes local development, see [`docs/setup.md`](/Users/kori/Code/flash-sale/docs/setup.md).

## Repository Layout

- [`services`](/Users/kori/Code/flash-sale/services): service binaries
- [`internal`](/Users/kori/Code/flash-sale/internal): shared Go libraries and data access
- [`web`](/Users/kori/Code/flash-sale/web): frontend app
- [`deploy`](/Users/kori/Code/flash-sale/deploy): Minikube manifests, Helm chart, Docker assets, SQL migrations
- [`docs`](/Users/kori/Code/flash-sale/docs): architecture, setup, contracts, testing notes

## Local Commands

- `make minikube-build`: build all backend and frontend images into the active Minikube Docker daemon
- `make minikube-deploy`: start Minikube if needed, build images, apply manifests, wait for readiness, and print the web URL
- `make go-test`: run backend tests
- `make web-build`: build the React app

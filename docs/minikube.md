# Minikube Deployment

## Prerequisites

- `minikube`
- `kubectl`
- `docker`

This repository does not require Helm for local Minikube deployment.

## One-Command Flow

Run from the repository root:

```bash
make minikube-deploy
```

What it does:

1. Starts Minikube with the Docker driver if it is not already running.
2. Builds all Go services and the frontend image directly into Minikube's Docker daemon.
3. Applies the manifests in [`deploy/minikube`](/Users/kori/Code/flash-sale/deploy/minikube).
4. Waits for PostgreSQL, Redis, Kafka, the SQL init job, and all app deployments.
5. Prints the URL for the `web` NodePort service.

## Manual Flow

```bash
minikube start --driver=docker --cpus=6 --memory=8192
./scripts/minikube-build.sh
kubectl apply -k deploy/minikube
minikube service web -n flash-sale --url
```

## Deployed Components

- Infra: single-node PostgreSQL, Redis, Kafka (KRaft)
- Data init: `flash-sale-db-init` job applies [`001_init.sql`](/Users/kori/Code/flash-sale/deploy/migrations/001_init.sql) and [`002_seed.sql`](/Users/kori/Code/flash-sale/deploy/migrations/002_seed.sql)
- Apps: `auth-service`, `catalog-service`, `seckill-service`, `order-service`, `payment-service`, `gateway`, `web`

## Useful Commands

```bash
kubectl get pods -n flash-sale
kubectl logs deployment/gateway -n flash-sale
kubectl logs job/flash-sale-db-init -n flash-sale
kubectl get svc -n flash-sale
```

If you change the SQL job spec and need to rerun it, delete the job first:

```bash
kubectl delete job flash-sale-db-init -n flash-sale
kubectl apply -k deploy/minikube
```


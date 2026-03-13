#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROFILE="${MINIKUBE_PROFILE:-minikube}"

if ! command -v minikube >/dev/null 2>&1; then
  echo "minikube is required for local image builds" >&2
  exit 1
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "docker is required for local image builds" >&2
  exit 1
fi

eval "$(minikube -p "${PROFILE}" docker-env)"

declare -A SERVICES=(
  [gateway]="services/gateway/cmd"
  [auth-service]="services/auth-service/cmd"
  [catalog-service]="services/catalog-service/cmd"
  [seckill-service]="services/seckill-service/cmd"
  [order-service]="services/order-service/cmd"
  [payment-service]="services/payment-service/cmd"
)

for NAME in "${!SERVICES[@]}"; do
  echo "building ${NAME} image"
  docker build \
    -f "${ROOT_DIR}/deploy/docker/go-service.Dockerfile" \
    --build-arg "SERVICE_PATH=${SERVICES[$NAME]}" \
    -t "flash-sale/${NAME}:minikube" \
    "${ROOT_DIR}"
done

echo "building web image"
docker build \
  -f "${ROOT_DIR}/deploy/docker/web.Dockerfile" \
  -t "flash-sale/web:minikube" \
  "${ROOT_DIR}"

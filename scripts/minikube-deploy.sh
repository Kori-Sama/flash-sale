#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROFILE="${MINIKUBE_PROFILE:-minikube}"
NAMESPACE="${NAMESPACE:-flash-sale}"
CPUS="${MINIKUBE_CPUS:-6}"
MEMORY="${MINIKUBE_MEMORY:-8192}"
DRIVER="${MINIKUBE_DRIVER:-docker}"

if ! command -v minikube >/dev/null 2>&1; then
  echo "minikube is required" >&2
  exit 1
fi

if ! command -v kubectl >/dev/null 2>&1; then
  echo "kubectl is required" >&2
  exit 1
fi

if [[ "${SKIP_START:-0}" != "1" ]]; then
  minikube -p "${PROFILE}" start --driver="${DRIVER}" --cpus="${CPUS}" --memory="${MEMORY}"
  minikube -p "${PROFILE}" addons enable metrics-server
fi

if [[ "${SKIP_BUILD:-0}" != "1" ]]; then
  "${ROOT_DIR}/scripts/minikube-build.sh"
fi

kubectl apply -f "${ROOT_DIR}/deploy/minikube/namespace.yaml"
kubectl delete job flash-sale-db-init -n "${NAMESPACE}" --ignore-not-found >/dev/null 2>&1 || true
kubectl apply -k "${ROOT_DIR}/deploy/minikube"

kubectl rollout status deployment/postgres -n "${NAMESPACE}" --timeout=180s
kubectl rollout status deployment/redis -n "${NAMESPACE}" --timeout=180s
kubectl rollout status deployment/kafka -n "${NAMESPACE}" --timeout=240s
kubectl wait --for=condition=complete job/flash-sale-db-init -n "${NAMESPACE}" --timeout=180s

for DEPLOYMENT in auth-service catalog-service seckill-service order-service payment-service gateway web; do
  kubectl rollout status deployment/${DEPLOYMENT} -n "${NAMESPACE}" --timeout=180s
done

echo
echo "Application URL:"
minikube -p "${PROFILE}" service web -n "${NAMESPACE}" --url


#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROFILE="${MINIKUBE_PROFILE:-minikube}"
NAMESPACE="${NAMESPACE:-flash-sale}"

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


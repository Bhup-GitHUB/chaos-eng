#!/usr/bin/env bash
set -euo pipefail

CLUSTER=chaos-eng
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

if ! kind get clusters | grep -q "^${CLUSTER}$"; then
  kind create cluster --name "$CLUSTER"
fi

docker build -t chaos-eng/webapp:latest -f "$ROOT/Dockerfile.webapp" "$ROOT"
docker build -t chaos-eng/chaosmonkey:latest -f "$ROOT/Dockerfile.chaosmonkey" "$ROOT"

kind load docker-image chaos-eng/webapp:latest --name "$CLUSTER"
kind load docker-image chaos-eng/chaosmonkey:latest --name "$CLUSTER"

kubectl apply -f "$ROOT/infra/"

kubectl rollout status deploy/webapp -n chaos-demo
kubectl rollout status deploy/chaosmonkey -n chaos-demo

echo
echo "ready. watch it heal:  bash scripts/watch.sh"
echo "watch the monkey:      kubectl logs -n chaos-demo deploy/chaosmonkey -f"

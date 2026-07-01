#!/usr/bin/env bash
set -euo pipefail

kubectl port-forward -n chaos-demo svc/webapp 8080:80 >/dev/null 2>&1 &
PF_PID=$!
trap 'kill $PF_PID 2>/dev/null || true' EXIT

sleep 2

total=0
ok=0
while true; do
  total=$((total + 1))
  if curl -fs --max-time 1 http://localhost:8080/ >/dev/null 2>&1; then
    ok=$((ok + 1))
  fi

  rate=$(awk "BEGIN { printf \"%.1f\", ($ok / $total) * 100 }")
  pods=$(kubectl get pods -n chaos-demo -l app=webapp --field-selector=status.phase=Running --no-headers 2>/dev/null | wc -l | tr -d ' ')

  printf "\rsuccess: %s%%  (%s/%s)   running pods: %s   " "$rate" "$ok" "$total" "$pods"
  sleep 0.5
done

#!/usr/bin/env bash
set -euo pipefail

workdir=$(mktemp -d)
cleanup() {
    for pid in ${order_pid:-} ${inventory_pid:-}; do
        kill -TERM "$pid" 2>/dev/null || true
        wait "$pid" || true
    done
    rm -rf "$workdir"
}
trap cleanup EXIT

mkdir "$workdir/coverage"
packages=$(go list ./order-service/... ./inventory-service/... | paste -sd, -)
docker compose up -d --wait postgres kafka
export TEST_INVENTORY_DSN='postgres://app:app@localhost:5432/inventory?sslmode=disable'
go test -race -count=1 -covermode=atomic -coverpkg="$packages" ./... -args -test.gocoverdir="$workdir/coverage"
go build -race -cover -covermode=atomic -o "$workdir/orders" ./order-service/cmd
go build -race -cover -covermode=atomic -o "$workdir/inventory" ./inventory-service/cmd
export KAFKA_BROKER=localhost:9092 INVENTORY_GRPC=localhost:50051
export GOCOVERDIR="$workdir/coverage"
export GORACE="halt_on_error=1"
POSTGRES_DSN="$TEST_INVENTORY_DSN" "$workdir/inventory" &
inventory_pid=$!
POSTGRES_DSN='postgres://app:app@localhost:5432/orders?sslmode=disable' "$workdir/orders" &
order_pid=$!
python3 scripts/smoke.py

kill -TERM "$order_pid" "$inventory_pid"
wait "$order_pid"
wait "$inventory_pid"
unset order_pid inventory_pid
go tool covdata textfmt -i="$workdir/coverage" -o=cover.out
go tool cover -func=cover.out | awk '/^total:/ {print; found=1; if ($NF+0 < 50) exit 1} END {if (!found) exit 1}'

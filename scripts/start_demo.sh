#!/bin/bash
set -e

echo "Starting VPN Coordinator..."
go run cmd/vpn-coordinator/main.go &

echo "Starting VPN Node..."
go run cmd/vpn-node/main.go &

wait

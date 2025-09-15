.PHONY: gen build run

gen:
	bash scripts/generate_wrappers.sh

build:
	go build ./cmd/vpn-coordinator
	go build ./cmd/vpn-node

run:
	go run ./cmd/vpn-coordinator

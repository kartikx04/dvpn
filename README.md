# Decentralized VPN (dVPN) – Go + Web3

A decentralized VPN built in Go for hackathon demo.  
Users provide bandwidth, earn tokens. Consumers pay with tokens to use VPN.

---

## 🚀 Features
- Decentralized node discovery (libp2p).
- Encrypted VPN tunnels (wireguard-go).
- Tokenized incentive system (Polygon testnet or Ganache).
- REST API for coordination.
- Smart contract for bandwidth payments.

---

## 🛠 Setup

### Requirements
- Go 1.20+
- Node.js + npm (for Solidity dev tools)
- Ganache / Polygon Mumbai RPC
- golangci-lint

### Install
```bash
git clone https://github.com/yourteam/dvpn-go.git
cd dvpn-go
go mod tidy
make build

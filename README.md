# Blockchain in Go

This project is a blockchain implementation written in Go, based on the tutorial:
https://jeiwan.net/posts/building-blockchain-in-go-part-1/

## Features
- Blocks with SHA-256 hashing, linked into a chain from a genesis block
- Proof-of-Work mining
- Chain validation that detects tampered blocks
- Wallets (ECDSA keys) and signed transactions
- P2P node that broadcasts transactions over TCP

## Run
Requires Go 1.26+.

| Command | What it does |
|---|---|
| `go run ./cmd` | Builds a chain, tampers with a block, and shows validation catching it |
| `go run ./cmd/chain` | Builds a chain and prints it |
| `go run ./cmd/wallet` | Creates a wallet and prints its address |
| `go run ./cmd/node` | Starts a P2P node on `localhost:3001` |
| `go run ./cmd/system` | Starts a node, signs and broadcasts a transaction, and mines blocks from the mempool every 10 seconds |

## Test
```
go test ./...
```

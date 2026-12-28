# hft-engine

A low-latency, paper-first crypto HFT engine written in Go.

This repository currently provides the base architecture for:

- Binance spot book-ticker market data
- Typed strategy and exchange interfaces
- Position, notional, and order-rate risk controls
- A deterministic paper execution engine
- Safe-by-default local execution

Live trading is intentionally not enabled. Start with paper mode and add exchange credentials only after the risk and execution paths are fully tested.

## Quick start

```bash
go mod download
go run ./cmd/hft-engine
```

The default settings subscribe to `BTCUSDT` via Binance public WebSocket data and process synthetic paper fills. No API key or secret is required.

## Test

```bash
go test ./...
```
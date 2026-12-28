.PHONY: run test fmt

run:
	go run ./cmd/hft-engine

test:
	go test ./...

fmt:
	gofmt -w .

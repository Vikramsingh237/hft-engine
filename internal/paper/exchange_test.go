package paper

import (
	"testing"
	"time"

	"github.com/Vikramsingh237/hft-engine/internal/types"
)

func TestBuyAndSell(t *testing.T) {
	exchange := New(1_000)
	buy := types.Order{
		Symbol: "BTCUSDT", Side: types.Buy, Price: 100, Qty: 1,
		CreatedAt: time.Now(),
	}

	fill, err := exchange.Execute(buy, time.Now())
	if err != nil {
		t.Fatalf("buy failed: %v", err)
	}
	if fill.Qty != 1 {
		t.Fatalf("buy fill qty = %f, want 1", fill.Qty)
	}

	cash, positions := exchange.Snapshot()
	if cash != 900 {
		t.Fatalf("cash = %f, want 900", cash)
	}
	if positions["BTCUSDT"] != 1 {
		t.Fatalf("position = %f, want 1", positions["BTCUSDT"])
	}
}

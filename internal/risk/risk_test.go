package risk

import (
	"testing"
	"time"

	"github.com/Vikramsingh237/hft-engine/internal/types"
)

func TestPositionLimit(t *testing.T) {
	manager := New(Limits{
		MaxPositionQty:  1,
		MaxOrderQty:     1,
		MaxNotional:     100,
		MaxOrdersPerSec: 10,
	})

	order := types.Order{
		Symbol: "BTCUSDT", Side: types.Buy, Price: 50, Qty: 1,
		CreatedAt: time.Now(),
	}
	if err := manager.Check(order); err != nil {
		t.Fatalf("first order rejected: %v", err)
	}
	manager.RecordFill(types.Fill{Order: order, FilledAt: time.Now()})

	if err := manager.Check(order); err == nil {
		t.Fatal("position limit did not reject the second buy")
	}
}

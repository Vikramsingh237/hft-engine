package paper

import (
	"fmt"
	"sync"
	"time"

	"github.com/Vikramsingh237/hft-engine/internal/types"
)

type Exchange struct {
	mu       sync.Mutex
	balance  float64
	position map[string]float64
}

func New(initialCash float64) *Exchange {
	return &Exchange{balance: initialCash, position: make(map[string]float64)}
}

func (e *Exchange) Execute(order types.Order, now time.Time) (types.Fill, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if order.Price <= 0 || order.Qty <= 0 {
		return types.Fill{}, fmt.Errorf("invalid paper order")
	}

	notional := order.Price * order.Qty
	if order.Side == types.Buy {
		if e.balance < notional {
			return types.Fill{}, fmt.Errorf("insufficient paper cash")
		}
		e.balance -= notional
		e.position[order.Symbol] += order.Qty
	} else {
		e.position[order.Symbol] -= order.Qty
		e.balance += notional
	}

	return types.Fill{Order: order, FilledAt: now}, nil
}

func (e *Exchange) Snapshot() (float64, map[string]float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	positions := make(map[string]float64, len(e.position))
	for symbol, qty := range e.position {
		positions[symbol] = qty
	}
	return e.balance, positions
}

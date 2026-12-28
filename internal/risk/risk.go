package risk

import (
	"fmt"
	"sync"
	"time"

	"github.com/Vikramsingh237/hft-engine/internal/types"
)

type Limits struct {
	MaxPositionQty  float64
	MaxOrderQty     float64
	MaxNotional     float64
	MaxOrdersPerSec int
}

type Manager struct {
	mu       sync.Mutex
	limits   Limits
	position float64
	times    []time.Time
}

func New(limits Limits) *Manager {
	return &Manager{limits: limits}
}

func (m *Manager) Position() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.position
}

func (m *Manager) RecordFill(fill types.Fill) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if fill.Side == types.Buy {
		m.position += fill.Qty
	} else {
		m.position -= fill.Qty
	}
}

func (m *Manager) Check(order types.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if order.Qty <= 0 {
		return fmt.Errorf("quantity must be positive")
	}
	if order.Qty > m.limits.MaxOrderQty {
		return fmt.Errorf("quantity exceeds limit")
	}
	if order.Price*order.Qty > m.limits.MaxNotional {
		return fmt.Errorf("notional exceeds limit")
	}

	nextPosition := m.position
	if order.Side == types.Buy {
		nextPosition += order.Qty
	} else {
		nextPosition -= order.Qty
	}
	if nextPosition < -m.limits.MaxPositionQty || nextPosition > m.limits.MaxPositionQty {
		return fmt.Errorf("position exceeds limit")
	}

	now := time.Now()
	cutoff := now.Add(-time.Second)
	first := 0
	for first < len(m.times) && m.times[first].Before(cutoff) {
		first++
	}
	m.times = m.times[first:]
	if len(m.times) >= m.limits.MaxOrdersPerSec {
		return fmt.Errorf("order-rate limit exceeded")
	}
	m.times = append(m.times, now)
	return nil
}

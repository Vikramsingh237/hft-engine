package strategy

import (
	"time"

	"github.com/Vikramsingh237/hft-engine/internal/types"
)

type MarketMaking struct {
	MinSpreadBPS float64
	QuoteBPS     float64
	Qty          float64
	Position     func() float64
	MaxPosition  float64
}

func (m *MarketMaking) OnTick(tick types.Tick) []types.Order {
	if tick.SpreadBPS() < m.MinSpreadBPS {
		return nil
	}

	mid := tick.Mid()
	edge := mid * m.QuoteBPS / 10_000
	position := m.Position()
	orders := make([]types.Order, 0, 2)

	if position < m.MaxPosition {
		orders = append(orders, types.Order{
			Symbol: tick.Symbol, Side: types.Buy, Price: mid - edge,
			Qty: m.Qty, CreatedAt: time.Now().UTC(),
		})
	}
	if position > -m.MaxPosition {
		orders = append(orders, types.Order{
			Symbol: tick.Symbol, Side: types.Sell, Price: mid + edge,
			Qty: m.Qty, CreatedAt: time.Now().UTC(),
		})
	}
	return orders
}

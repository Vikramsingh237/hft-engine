package types

import "time"

type Side uint8

const (
	Buy Side = iota
	Sell
)

type Tick struct {
	Symbol    string
	Bid       float64
	BidQty    float64
	Ask       float64
	AskQty    float64
	Timestamp time.Time
}

func (t Tick) Mid() float64 {
	return (t.Bid + t.Ask) / 2
}

func (t Tick) SpreadBPS() float64 {
	mid := t.Mid()
	if mid == 0 {
		return 0
	}
	return (t.Ask - t.Bid) / mid * 10_000
}

type Quote struct {
	Symbol string
	Bid    float64
	Ask    float64
	Qty    float64
}

type Order struct {
	Symbol    string
	Side      Side
	Price     float64
	Qty       float64
	CreatedAt time.Time
}

type Fill struct {
	Order
	FilledAt time.Time
}

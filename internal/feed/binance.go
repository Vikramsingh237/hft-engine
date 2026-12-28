package feed

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Vikramsingh237/hft-engine/internal/types"
	"github.com/gorilla/websocket"
)

type Binance struct {
	symbol string
}

type binanceBookTicker struct {
	Symbol string `json:"s"`
	Bid    string `json:"b"`
	BidQty string `json:"B"`
	Ask    string `json:"a"`
	AskQty string `json:"A"`
}

func NewBinance(symbol string) *Binance {
	return &Binance{symbol: strings.ToLower(symbol)}
}

func (b *Binance) Run(onTick func(types.Tick)) error {
	ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
	defer cancel()

	streamURL := url.URL{
		Scheme: "wss",
		Host:   "stream.binance.com",
		Path:   "/ws/" + b.symbol + "@bookTicker",
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := b.consume(streamURL.String(), onTick); err != nil {
			fmt.Printf("market data disconnected: %v; reconnecting\n", err)
			time.Sleep(time.Second)
		}
	}
}

func (b *Binance) consume(streamURL string, onTick func(types.Tick)) error {
	conn, _, err := websocket.DefaultDialer.Dial(streamURL, nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	conn.SetPongHandler(func(string) error {
		_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		return nil
	})

	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			_ = conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second))
		}
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return err
		}

		var payload binanceBookTicker
		if err := json.Unmarshal(message, &payload); err != nil {
			continue
		}

		tick := types.Tick{}
		_, err = fmt.Sscanf(payload.Bid+" "+payload.BidQty+" "+payload.Ask+" "+payload.AskQty,
			"%f %f %f %f", &tick.Bid, &tick.BidQty, &tick.Ask, &tick.AskQty)
		if err != nil {
			continue
		}
		tick.Symbol = payload.Symbol
		tick.Timestamp = time.Now().UTC()
		onTick(tick)
	}
}

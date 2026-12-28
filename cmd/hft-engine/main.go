package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Vikramsingh237/hft-engine/internal/feed"
	"github.com/Vikramsingh237/hft-engine/internal/paper"
	"github.com/Vikramsingh237/hft-engine/internal/risk"
	"github.com/Vikramsingh237/hft-engine/internal/strategy"
	"github.com/Vikramsingh237/hft-engine/internal/types"
)

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	symbol := strings.ToUpper(envOr("SYMBOL", "BTCUSDT"))

	limits := risk.Limits{
		MaxPositionQty:  0.010,
		MaxOrderQty:     0.001,
		MaxNotional:     100,
		MaxOrdersPerSec: 2,
	}
	riskManager := risk.New(limits)
	paperExchange := paper.New(10_000)

	strategy := &strategy.MarketMaking{
		MinSpreadBPS: 1,
		QuoteBPS:     2,
		Qty:          0.001,
		Position:     riskManager.Position,
		MaxPosition:  limits.MaxPositionQty,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	tickerFeed := feed.NewBinance(symbol)
	go func() {
		log.Printf("paper mode started: symbol=%s", symbol)
		if err := tickerFeed.Run(func(tick types.Tick) {
			for _, order := range strategy.OnTick(tick) {
				if err := riskManager.Check(order); err != nil {
					log.Printf("risk rejected order: %v", err)
					continue
				}
				fill, err := paperExchange.Execute(order, time.Now().UTC())
				if err != nil {
					log.Printf("paper fill rejected: %v", err)
					continue
				}
				riskManager.RecordFill(fill)
				cash, positions := paperExchange.Snapshot()
				log.Printf("filled %s %s %.6f @ %.2f | cash=%.2f position=%s",
					fill.Symbol, fillSide(fill.Side), fill.Qty, fill.Price, cash, symbolPositions(positions, symbol))
			}
		}); err != nil {
			log.Printf("feed stopped: %v", err)
		}
	}()

	<-stop
	cash, positions := paperExchange.Snapshot()
	log.Printf("shutdown: cash=%.2f positions=%v", cash, positions)
}

func fillSide(side types.Side) string {
	if side == types.Buy {
		return "BUY"
	}
	return "SELL"
}

func symbolPositions(positions map[string]float64, symbol string) string {
	return fmt.Sprintf("%.6f", positions[symbol])
}

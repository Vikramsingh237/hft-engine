package types

import "testing"

func TestTickMidAndSpread(t *testing.T) {
	tick := Tick{Bid: 99, Ask: 101}
	if got := tick.Mid(); got != 100 {
		t.Fatalf("mid = %f, want 100", got)
	}
	if got := tick.SpreadBPS(); got != 200 {
		t.Fatalf("spread = %f, want 200", got)
	}
}

package orderbook

import (
	"fmt"
)

type Price uint64
type OrderId uint64
type Size uint32
type Side int

type Order struct {
	Symbol string
	Trader string
	Side   Side
	Price  Price
	Size   Size
}

// Execution Report (send one per opposite-sided order completely filled).
type Execution Order

const (
	Bid Side = iota
	Ask
)

func (o *Execution) String() string {
	return fmt.Sprintf("{Symbol: %v, Trader: %v, Side: %v, Price: %v, Size: %v}", o.Symbol, o.Trader, o.Side, o.Price, o.Size)
}

func (o *Order) String() string {
	return fmt.Sprintf("{Symbol: %v, Trader: %v, Side: %v, Price: %v, Size: %v}", o.Symbol, o.Trader, o.Side, o.Price, o.Size)
}

func (s Side) String() string {
	switch s {
	case Bid:
		return "Bid"
	default:
		return "Ask"
	}
}

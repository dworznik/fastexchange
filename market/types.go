package market

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/dworznik/fastexchange/fixed"
	"github.com/dworznik/fastexchange/orderbook"
	"time"
)

type OrderStatus int
type OrderId uint64
type OrderSymbol string

const (
	Open OrderStatus = iota
	PartiallyFulfilled
	Fulfilled
	Canceled
)

var statusToString = [...]string{"open", "partially_fulfilled", "fulfilled", "canceled"}

var statusToEnum = map[string]OrderStatus{
	"open":                Open,
	"partially_fulfilled": PartiallyFulfilled,
	"fulfilled":           Fulfilled,
	"canceled":            Canceled,
}

func (s OrderStatus) String() string {
	return statusToString[s]
}

func (s OrderStatus) MarshalJSON() ([]byte, error) {
	buffer := bytes.NewBufferString(`"`)
	buffer.WriteString(statusToString[s])
	buffer.WriteString(`"`)
	return buffer.Bytes(), nil
}

func (s *OrderStatus) UnmarshalJSON(b []byte) error {
	var j string
	err := json.Unmarshal(b, &j)
	if err != nil {
		return err
	}
	// Note that if the string cannot be found then it will be set to the zero value, 'Created' in this case.
	*s = statusToEnum[j]
	return nil
}

func (s *OrderStatus) UnmarshalParam(src string) error {
	*s = statusToEnum[src]
	return nil
}

type OrderSide int

var sideToString = [...]string{"bid", "ask"}

var sideToEnum = map[string]OrderSide{
	"bid": Bid,
	"ask": Ask,
}

func (s OrderSide) String() string {
	return sideToString[s]
}

func (s OrderSide) MarshalJSON() ([]byte, error) {
	buffer := bytes.NewBufferString(`"`)
	buffer.WriteString(sideToString[s])
	buffer.WriteString(`"`)
	return buffer.Bytes(), nil
}

func (s *OrderSide) UnmarshalJSON(b []byte) error {
	var j string
	err := json.Unmarshal(b, &j)
	if err != nil {
		return err
	}
	// Note that if the string cannot be found then it will be set to the zero value, 'Created' in this case.
	*s = sideToEnum[j]
	return nil
}

func (s *OrderSide) UnmarshalParam(src string) error {
	val, ok := sideToEnum[src]
	if !ok {
		return fmt.Errorf("invalid value: " + src)
	}
	*s = val
	return nil
}

const (
	Bid OrderSide = iota
	Ask
)

type NewOrder struct {
	Symbol OrderSymbol `form:"symbol"`
	Amount fixed.Fixed `form:"amount"`
	Price  fixed.Fixed `form:"price"`
	Side   OrderSide   `form:"side"`
	User   string
}

type NewOrderResponse struct {
	Time     time.Time   `json:"time"`
	Id       OrderId     `json:"id"`
	Status   OrderStatus `json:"status"`
	Symbol   OrderSymbol `json:"symbol"`
	Amount   fixed.Fixed `json:"amount"`
	Filled   fixed.Fixed `json:"filled"`
	AvgPrice fixed.Fixed `json:"avgPrice"`
	Side     OrderSide   `json:"side"`
}

type Market struct {
	Base          string `json:"baseAsset"`
	Quote         string `json:"quoteAsset"`
	BaseDecimals  int32  `json:"baseAssetDecimals"`
	QuoteDecimals int32  `json:"quoteAssetDecimals"`
}

type OrderBook struct {
	Market Market
	Engine orderbook.Engine
}

func (m *Market) MarshalJSON() ([]byte, error) {
	type M Market
	return json.Marshal(&struct {
		Symbol OrderSymbol `json:"symbol"`
		*M
	}{
		Symbol: m.Symbol(),
		M:      (*M)(m),
	})
}

func (m Market) Symbol() OrderSymbol {
	return OrderSymbol(m.Base + m.Quote)
}

func NewMarket(base string, quote string) Market {
	return Market{Base: base, Quote: quote, BaseDecimals: 7, QuoteDecimals: 7} // scale set in the fixed number implementation
}

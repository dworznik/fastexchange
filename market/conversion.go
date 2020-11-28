package market

import (
	"fmt"
	"github.com/shopspring/decimal"
	"math"
)

var multiplier = decimal.NewFromInt(100000)

var maxVal = decimal.NewFromInt(2).Pow(decimal.NewFromInt(64)).Sub(decimal.NewFromInt(1))

func toUint(val decimal.Decimal, decimals int32, multiplier decimal.Decimal) (uint64, error) {
	d := val.Round(decimals).Mul(multiplier)
	if d.GreaterThan(maxVal) {
		return math.MaxUint64, fmt.Errorf("val overflows uint64")
	}
	return uint64(d.IntPart()), nil
}

func toDecimal(val int64, decimals int32, multiplier decimal.Decimal) decimal.Decimal {
	ret, _ := decimal.NewFromInt(val).QuoRem(multiplier, decimals)
	return ret
}

func toString(val int64) string {
	return decimal.NewFromInt(val).Div(multiplier).String()
}

func (m *Market) PriceIn(val decimal.Decimal) (uint64, error) {
	return toUint(val, m.QuoteDecimals, decimal.New(1, m.QuoteDecimals))
}

func (m *Market) AmountIn(val decimal.Decimal) (uint64, error) {
	return toUint(val, m.BaseDecimals, decimal.New(1, m.BaseDecimals))
}

func (m *Market) PriceOut(val uint64) decimal.Decimal {
	return toDecimal(int64(val), m.QuoteDecimals, decimal.New(1, m.QuoteDecimals)) //TODO int overflow?
}

func (m *Market) AmountOut(val uint64) decimal.Decimal {
	return toDecimal(int64(val), m.BaseDecimals, decimal.New(1, m.BaseDecimals))
}

//func (m *Market) OrderIn(order NewOrder) (orderbook.Order, error) {
//amount, err := m.AmountIn(order.Amount)
//if err != nil {
//	return orderbook.Order{}, err
//}
//price, err := m.PriceIn(order.Price)
//if err != nil {
//	return orderbook.Order{}, err
//}
//return orderbook.Order{
//		Symbol: string(m.Symbol()),
//		Size:   orderbook.Size(amount),
//		Price:  orderbook.Price(price),
//		Trader: order.User},
//	nil
//}

package handlers

import (
	"github.com/dworznik/fastexchange/fixed"
	. "github.com/dworznik/fastexchange/market"
	"github.com/dworznik/fastexchange/middleware"
	"github.com/dworznik/fastexchange/orderbook"
	"github.com/labstack/echo/v4"
	"net/http"
	"strconv"
	"time"
)

const (
	FormAmount = "amount"
	FormPrice  = "price"
	FormSide   = "side"
	FormSymbol = "symbol"
)

func (h *Handler) NewOrderHandler(book OrderBook) echo.HandlerFunc {
	market := book.Market
	engine := book.Engine
	return func(c echo.Context) error {
		cc := c.(*middleware.LoggerContext)
		cc.L.Debug("NewOrderHandler called")

		order := new(NewOrder)
		var err error
		if order.Amount, err = fixed.NewSErr(c.FormValue(FormAmount)); err != nil {
			return err
		}
		if order.Price, err = fixed.NewSErr(c.FormValue(FormPrice)); err != nil {
			return err
		}
		if err = order.Side.UnmarshalParam(c.FormValue(FormSide)); err != nil {
			return err
		}
		order.Symbol = OrderSymbol(c.FormValue(FormSymbol))
		order.User = middleware.User(c)

		if order.Symbol != market.Symbol() {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid market")
		}

		engine.Limit(orderbook.Order{
			Symbol: string(order.Symbol),
			Trader: string(order.User),
			Side:   orderbook.Side(order.Side),
			Price:  orderbook.Price(order.Price.Value()),
			Size:   orderbook.Size(order.Amount.Value()),
		})

		o := &NewOrderResponse{
			Time:     time.Time{},
			Id:       0,
			Status:   Fulfilled,
			Symbol:   order.Symbol,
			Amount:   order.Amount,
			Filled:   order.Amount,
			AvgPrice: order.Price,
			Side:     order.Side,
		}
		return c.JSON(http.StatusOK, o)
	}
}

func (h *Handler) OrderStatusHandler(book OrderBook) echo.HandlerFunc {
	market := book.Market
	//engine := book.Engine
	return func(c echo.Context) error {
		cc := c.(*middleware.LoggerContext)
		cc.L.Debug("OrderStatusHandler called")

		params := c.ParamValues()
		if len(params) == 0 {
			return c.String(http.StatusForbidden, "")
		}

		orderId, err := strconv.ParseUint(params[0], 10, 64)
		if err != nil {
			return c.String(http.StatusBadRequest, "")
		}

		o := &NewOrderResponse{
			Time:     time.Time{},
			Id:       OrderId(orderId),
			Status:   Fulfilled,
			Symbol:   market.Symbol(),
			Amount:   fixed.NewI(10, 0),
			Filled:   fixed.NewI(10, 0),
			AvgPrice: fixed.NewI(1, 0),
			Side:     Bid,
		}
		return c.JSON(http.StatusOK, o)
	}
}

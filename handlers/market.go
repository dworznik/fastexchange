package handlers

import (
	. "github.com/dworznik/fastexchange/market"
	"github.com/dworznik/fastexchange/middleware"
	"github.com/labstack/echo/v4"
	"net/http"
)

func MarketHandler(market *Market) echo.HandlerFunc {
	return func(c echo.Context) error {
		cc := c.(*middleware.LoggerContext)
		cc.L.Debug("MarketHandler called")

		return c.JSON(http.StatusOK, []*Market{market})
	}
}

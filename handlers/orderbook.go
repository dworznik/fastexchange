package handlers

import (
	"fmt"
	"github.com/dworznik/fastexchange/middleware"
	"github.com/labstack/echo/v4"
	"net/http"
)

func (h *Handler) OrderBookHandler() echo.HandlerFunc {
	return func(c echo.Context) error {
		cc := c.(*middleware.LoggerContext)
		cc.L.Debug("OrderBookHandler called")
		return c.String(http.StatusOK, fmt.Sprintf("%s", c.Get("nonce")))
	}
}

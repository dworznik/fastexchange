package handlers

import (
	"fmt"
	"github.com/dworznik/fastexchange/middleware"
	"github.com/labstack/echo/v4"
	"net/http"
)

func (h *Handler) NonceHandler() echo.HandlerFunc {
	return func(c echo.Context) error {
		cc := c.(*middleware.LoggerContext)
		cc.L.Debug("NonceHandler called")
		return c.String(http.StatusOK, fmt.Sprintf("%s", c.Get("nonce")))
	}
}

func (h *Handler) ResetHandler() echo.HandlerFunc {
	return func(c echo.Context) error {
		cc := c.(*middleware.LoggerContext)
		cc.L.Debug("ResetHandler called")
		if err := h.Cache.DeleteAll(); err != nil {
			return err
		}
		h.Logger.Info("Memcache content deleted")
		return c.NoContent(http.StatusNoContent)
	}
}

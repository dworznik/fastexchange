package middleware

import (
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type LoggerContext struct {
	echo.Context
	L *zap.Logger
}

func RequestId(c echo.Context) string {
	req := c.Request()
	res := c.Response()
	id := req.Header.Get(echo.HeaderXRequestID)
	if id == "" {
		id = res.Header().Get(echo.HeaderXRequestID)
	}
	return id
}

func User(c echo.Context) string {
	return c.Request().Header.Get(UserHeader)
}

func Nonce(c echo.Context) string {
	return c.Request().Header.Get(NonceHeader)
}

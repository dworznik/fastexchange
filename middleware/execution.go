package middleware

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"time"
)

const DurationCtxVar = "ReqDuration"
const ExecutionHeader = "X-FEX-Execution-Time"

func Execution() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			res := c.Response()
			start := time.Now()
			err := next(c)
			duration := time.Since(start)
			c.Set(DurationCtxVar, duration)
			res.Header().Set(ExecutionHeader, fmt.Sprintf("%d", duration.Microseconds()))
			return err
		}
	}
}

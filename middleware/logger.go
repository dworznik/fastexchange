package middleware

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"time"
)

func ZapLogger(logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			res := c.Response()

			user := req.Header.Get(UserHeader)
			id := req.Header.Get(echo.HeaderXRequestID)
			if id == "" {
				id = res.Header().Get(echo.HeaderXRequestID)
			}

			cl := logger.With(zap.String("user", user),
				zap.String("requestId", id))
			cc := &LoggerContext{Context: c, L: cl}

			err := next(cc)
			if err != nil {
				c.Error(err)
			}

			duration := c.Get(DurationCtxVar).(time.Duration)

			fields := []zapcore.Field{
				zap.Int("status", res.Status),
				zap.String("execTime", fmt.Sprintf("%d", duration.Microseconds())),
				zap.String("method", req.Method),
				zap.String("uri", req.RequestURI),
				zap.String("host", req.Host),
				zap.String("remoteAddr", c.RealIP()),
			}
			if err != nil {
				fields = append(fields, zap.String("error", err.Error()))
			}

			n := res.Status
			switch {
			case n >= 500:
				cl.Error("Server error", fields...)
			case n >= 400:
				cl.Warn("Client error", fields...)
			case n >= 300:
				cl.Info("Redirection", fields...)
			default:
				cl.Info("Success", fields...)
			}
			return nil
		}
	}
}

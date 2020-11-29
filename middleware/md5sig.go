package middleware

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"github.com/dworznik/fastexchange/cache"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"io"
	"net/http"
)

const SigHeader = "X-FEX-Signature"
const SigIgnoreHeadersHeader = "Dev-Ignore-Sig"

func SigVerify(cache *cache.Client, logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			headers := req.Header

			user := headers.Get(UserHeader)
			sig := headers.Get(SigHeader)

			logger.Debug("Received headers",
				zap.String(UserHeader, user),
				zap.String(SigHeader, sig))

			if user == "" {
				return echo.NewHTTPError(http.StatusBadRequest, "missing user header")
			}

			if sig == "" {
				return echo.NewHTTPError(http.StatusBadRequest, "missing signature header")
			}

			if len(sig) != 32 {
				return echo.NewHTTPError(http.StatusBadRequest, "invalid signature header")
			}

			var body []byte
			if req.Body != nil { // Read
				body, _ = io.ReadAll(req.Body)
			}
			req.Body = io.NopCloser(bytes.NewBuffer(body))

			l := len(body)
			msg := make([]byte, l, l+132) // set capacity to fit the uri and headers
			copy(msg, body)

			if req.Header.Get(SigIgnoreHeadersHeader) == "" {
				msg = append(msg, []byte(req.RequestURI)...)
				msg = append(msg, []byte(User(c))...)
				msg = append(msg, []byte(Nonce(c))...)
			}

			hash := md5.Sum(msg)

			if hex.EncodeToString(hash[:]) != sig {
				return echo.NewHTTPError(http.StatusForbidden, "invalid signature")
			}
			return next(c)
		}
	}
}

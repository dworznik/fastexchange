package middleware

import (
	"fmt"
	"github.com/bradfitz/gomemcache/memcache"
	"github.com/dworznik/fastexchange/cache"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"strconv"
)

const NonceHeader = "X-FEX-Nonce"
const UserHeader = "X-FEX-User"

func NonceCheck(cach *cache.Client, log *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			headers := req.Header

			nonce := headers.Get(NonceHeader)
			user := headers.Get(UserHeader)

			// Shouldn't happen because the signature middleware runs before this
			if user == "" {
				return fmt.Errorf("missing address header")
			}

			if nonce == "" {
				return fmt.Errorf("missing nonce header")
			}

			reqNonce, err := strconv.ParseUint(nonce, 10, 64)

			if err != nil {
				return fmt.Errorf("invalid nonce header")
			}

			key := cache.NonceKeyPrefix + user
			item, err := cach.Get(key)

			var lastNonce uint64
			if err != nil {
				if err == memcache.ErrCacheMiss {
					err := cach.SetUint(key, reqNonce)
					if err != nil {
						log.Error(err.Error())
						return fmt.Errorf("nonce error")
					}
					lastNonce = 0
				} else {
					log.Error(err.Error())
					return fmt.Errorf("nonce error")
				}
			} else {
				lastNonce, err = strconv.ParseUint(string(item.Value), 10, 64)
				if err != nil {
					log.Error(err.Error())
					return fmt.Errorf("invalid nonce")
				}
			}

			if reqNonce <= lastNonce {
				return fmt.Errorf("nonce too low")
			}

			if item != nil {
				item.Value = []byte(nonce)
				if err := cach.CompareAndSwap(item); err != nil {
					log.Error(err.Error())
					return fmt.Errorf("nonce error")
				}
			}

			c.Set("nonce", nonce)
			return next(c)
		}
	}
}

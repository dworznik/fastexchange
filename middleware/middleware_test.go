package middleware_test

import (
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strings"
)

func newReq(e *echo.Echo, method string, path string, body string) (req *http.Request, rec *httptest.ResponseRecorder, ctx echo.Context, h echo.HandlerFunc) {
	req = httptest.NewRequest(method, path, strings.NewReader(body))
	rec = httptest.NewRecorder()
	ctx = e.NewContext(req, rec)
	h = func(c echo.Context) error {
		body, err := ioutil.ReadAll(c.Request().Body)
		if err != nil {
			return err
		}
		return c.String(http.StatusOK, string(body))
	}
	return
}

func initLogger() (*zap.Logger, error) {
	cfg := zap.Config{
		Level:       zap.NewAtomicLevelAt(zap.DebugLevel),
		Development: false,
		Sampling: &zap.SamplingConfig{
			Initial:    100,
			Thereafter: 100,
		},
		Encoding:         "json",
		EncoderConfig:    zap.NewProductionEncoderConfig(),
		OutputPaths:      []string{"stderr"},
		ErrorOutputPaths: []string{"stderr"},
	}
	return cfg.Build()
}

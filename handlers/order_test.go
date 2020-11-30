package handlers

import (
	"fmt"
	"github.com/dworznik/fastexchange/market"
	"github.com/labstack/echo/v4"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBind(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/",
		strings.NewReader("symbol=XXXYYY&amount=1.33&side=bid"))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)

	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	order := new(market.NewOrder)
	err := c.Bind(order)
	if err != nil {
		println(err.Error())
	} else {
		fmt.Printf("%v\n", order)
	}
}

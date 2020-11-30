package main

import (
	"github.com/bradfitz/gomemcache/memcache"
	"github.com/dworznik/fastexchange/cache"
	"github.com/dworznik/fastexchange/handlers"
	"github.com/dworznik/fastexchange/market"
	middle "github.com/dworznik/fastexchange/middleware"
	"github.com/dworznik/fastexchange/orderbook"
	"github.com/dworznik/fastexchange/server"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	"sync"
)

var config server.Config

func main() {
	//defer profile.Start().Stop()
	server.InitConfig(&config)
	logger, _ := server.InitLogger()
	defer logger.Sync()

	logger.Info("Starting orderbook API server...")
	mc := memcache.New(config.MemcacheURL())
	logger.Info("Connected to Memcache", zap.String("url", config.MemcacheURL()))
	cache := cache.NewClient(mc)

	handler := handlers.Handler{
		Cache: cache,
	}

	//engine := orderbook.Engine{M: &sync.Mutex{}}
	engine := orderbook.NewEngine(&sync.Mutex{})
	markt := market.NewMarket("FEX", "ETH")
	book := market.OrderBook{Market: markt, Engine: engine}

	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = server.CustomHTTPErrorHandler

	gm := e.Group("/market")
	gm.Use(middle.ZapLogger(logger))
	gm.Use(middle.Execution())
	gm.Use(middleware.BodyLimit("500B"))

	gm.GET("/pairs", handlers.MarketHandler(&markt))
	gm.GET("/depth", handler.OrderBookHandler())

	gt := e.Group("/trade")
	gt.Use(middleware.RequestID()) // TODO: disable request id in the request header
	gt.Use(middle.ZapLogger(logger))
	gt.Use(middle.Execution())
	gt.Use(middle.SigVerify(cache, logger))
	gt.Use(middle.NonceCheck(cache, logger))
	gt.Use(middleware.BodyLimit("1KB"))

	gt.POST("/nonce", handler.NonceHandler())
	gt.POST("/reset", handler.ResetHandler())
	gt.GET("/order/:id", handler.OrderStatusHandler(book))
	gt.POST("/order", handler.NewOrderHandler(book))

	//e.GET("/debug/pprof/*", echo.WrapHandler(http.DefaultServeMux))
	e.Logger.Fatal(e.Start(config.ServerAddress()))
}

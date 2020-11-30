package handlers

import (
	"github.com/dworznik/fastexchange/cache"
	"go.uber.org/zap"
)

type Handler struct {
	Logger *zap.Logger
	Cache  *cache.Client
}

package main

import (
	"os"

	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/yoezasapoetro/mobile-pc-monitor/internal/config"
	"github.com/yoezasapoetro/mobile-pc-monitor/internal/services"
	"go.uber.org/zap"
)

func init() {
}

func main() {
	whost := host.NewWmiLocalHost()

	logger := config.NewLogger()

	defer logger.Sync()

	met, err := services.GetOperatingSystemInfo(whost, logger)

	// TODO: implement cobra cmd with capability only start and stop server for now

	if err != nil {
		logger.Error("Failed to get metrics", zap.Error(err))
		os.Exit(1)
	}

	logger.Info("Metrics", zap.Any("metric", met))
}

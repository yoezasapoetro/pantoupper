package main

import (
	"context"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/segmentio/encoding/json"
	"github.com/yoezasapoetro/pantoupper/internal/handlers"
)

type Server interface {
	Start()
	Stop()
}

type server struct {
	port     string
	context  context.Context
	instance *fiber.App
	whost    *host.WmiHost
}

func NewServer() Server {
	s := &server{
		port: ":46969",
	}
	s.context = context.Background()
	s.whost = host.NewWmiLocalHost()

	return s
}

func (s *server) Start() {
	s.instance = fiber.New(fiber.Config{
		AppName:               "Pantoupper Service v1",
		DisableStartupMessage: true,
		JSONEncoder:           json.Marshal,
		JSONDecoder:           json.Unmarshal,
	})

	s.instance.Use(logger.New())

	handlers.RegisterRouteHandlers(s.instance, s.whost)

	if err := s.instance.Listen(s.port); err != nil {
		os.Exit(1)
	}
}

func (s *server) Stop() {
	if s.instance != nil {
		s.instance.ShutdownWithContext(s.context)
	}

	s.instance = nil
}

func main() {
	_server := NewServer()

	_server.Start()
}

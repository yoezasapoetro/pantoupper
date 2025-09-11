package server

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/yoezasapoetro/mobile-pc-monitor/internal/handlers"
)

type Server interface {
	Start()
	Stop()
}

type server struct {
	Port     string
	context  context.Context
	Instance *fiber.App
}

func Init() Server {
	s := &server{
		Port: ":46969",
	}
	s.context = context.Background()

	return s
}

func (s *server) Start() {
	s.Instance = fiber.New()

	handlers.RegisterRouteHandlers(s.Instance)

	s.Instance.Listen(s.Port)
}

func (s *server) Stop() {
	if s.Instance != nil {
		s.Instance.ShutdownWithContext(s.context)
	}

	s.Instance = nil
}

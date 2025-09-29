package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/segmentio/encoding/json"
	"github.com/yoezasapoetro/pantoupper/internal/handlers"
	"github.com/yoezasapoetro/pantoupper/internal/services"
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
		AppName:               "Pantoupper Service",
		DisableStartupMessage: true,
		JSONEncoder:           json.Marshal,
		JSONDecoder:           json.Unmarshal,
	})

	s.instance.Use(logger.New())

	handlers.RegisterRouteHandlers(s.instance, s.whost)

	if err := s.instance.Listen(s.port); err != nil {
		fmt.Printf("error starting server: %v\n", err)
		os.Exit(1)
	}
}

func (s *server) Stop() {
	fmt.Println("Shutting down server...")
	if s.instance != nil {
		if err := s.instance.ShutdownWithContext(s.context); err != nil {
			fmt.Printf("Error shutting down server: %v\n", err)
		}
	}

	s.instance = nil
	fmt.Println("Server gracefully stopped")
}

func main() {
	service := services.New(host.NewWmiLocalHost())

	basicInfo, err := service.GetBasicInfo()
	if err != nil {
		log.Fatalf("Error getting basic info: %v", err)
		return
	}

	log.Printf("Basic Info: %v", basicInfo)

	// detailInfo, err := service.GetDetailInfo()
	// if err != nil {
	// 	log.Fatalf("Error getting detail info: %v", err)
	// 	return
	// }

	// log.Printf("Detail Info: %v", detailInfo)
}

/*
func main() {
	_server := NewServer()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Println("Starting server on port 46969")
		_server.Start()
	}()

	<-stop

	_server.Stop()
}
*/

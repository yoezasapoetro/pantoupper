package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yoezasapoetro/pantoupper-engine/internal/collector/pdh"
	"github.com/yoezasapoetro/pantoupper-engine/internal/collector/wmi"
	"github.com/yoezasapoetro/pantoupper-engine/internal/server"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

var (
	serviceName = "PantoupperCollector"
)

type collectorService struct {
	realtimeCollector *pdh.Collector
	wmiCollector      *wmi.WMICollector
	httpServer        *server.Server
}

func main() {
	// Command line flags
	port := flag.String("port", "8080", "HTTP/HTTPS server port")
	useTLS := flag.Bool("tls", false, "Enable TLS/HTTPS")
	certPath := flag.String("cert", "cert.pem", "Path to TLS certificate file (required if -tls is set)")
	keyPath := flag.String("key", "key.pem", "Path to TLS private key file (required if -tls is set)")
	deviceStorage := flag.String("storage", "data/device.json", "Path to device storage file")

	// Service commands
	installFlag := flag.Bool("install", false, "Install as Windows service")
	uninstallFlag := flag.Bool("uninstall", false, "Uninstall Windows service")

	flag.Parse()

	// Handle service install/uninstall
	if *installFlag {
		if err := installService(); err != nil {
			log.Fatalf("Failed to install service: %v", err)
		}
		os.Exit(0)
	}
	if *uninstallFlag {
		if err := uninstallService(); err != nil {
			log.Fatalf("Failed to uninstall service: %v", err)
		}
		os.Exit(0)
	}

	// Check if running as a service
	isService, err := svc.IsWindowsService()
	if err != nil {
		log.Fatalf("failed to determine if we're running as service: %v", err)
	}

	if isService {
		runAsService()
	} else {
		runAsConsole(*port, *useTLS, *certPath, *keyPath, *deviceStorage)
	}
}

func runAsService() {
	log.Println("Running as Windows service")
	if err := svc.Run(serviceName, &service{}); err != nil {
		log.Fatalf("failed to run service: %v", err)
	}
}

func runAsConsole(port string, useTLS bool, certPath, keyPath, deviceStorage string) {
	log.Println("Running as console application")

	service := &collectorService{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := service.start(ctx, port, useTLS, certPath, keyPath, deviceStorage); err != nil {
		log.Fatalf("Failed to start: %v", err)
	}

	log.Println("Service started successfully. Press Ctrl+C to stop...")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	service.stop()
}

type service struct{}

func (s *service) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (ssec bool, errno uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown
	changes <- svc.Status{State: svc.StartPending}

	cs := &collectorService{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Default configuration for service mode
	port := "8080"
	useTLS := false
	certPath := "cert.pem"
	keyPath := "key.pem"
	deviceStorage := "data/device.json"

	if err := cs.start(ctx, port, useTLS, certPath, keyPath, deviceStorage); err != nil {
		log.Printf("Failed to start collector service: %v", err)
		changes <- svc.Status{State: svc.Stopped}
		return false, 1
	}

	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
	log.Println("Service started successfully")

loop:
	for {
		select {
		case c := <-r:
			switch c.Cmd {
			case svc.Interrogate:
				changes <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				log.Println("Service stop requested")
				break loop
			default:
				log.Printf("unexpected control request #%d", c)
			}
		}
	}

	changes <- svc.Status{State: svc.StopPending}
	cs.stop()
	changes <- svc.Status{State: svc.Stopped}

	return false, 0
}

func (cs *collectorService) start(_ context.Context, port string, useTLS bool, certPath, keyPath, deviceStorage string) error {
	var err error

	// Initialize WMI collector
	log.Println("Initializing WMI collector...")
	cs.wmiCollector, err = wmi.NewCollector()
	if err != nil {
		return fmt.Errorf("failed to initialize WMI collector: %w", err)
	}

	// Initialize PDH collector
	log.Println("Initializing PDH collector...")
	cs.realtimeCollector, err = pdh.NewRealtimeCollector()
	if err != nil {
		return fmt.Errorf("failed to initialize PDH collector: %w", err)
	}

	// Initialize HTTP server with both collectors
	cfg := server.Config{
		Port:          port,
		UseTLS:        useTLS,
		CertPath:      certPath,
		KeyPath:       keyPath,
		DeviceStorage: deviceStorage,
	}
	cs.httpServer = server.NewServer(cfg, cs.realtimeCollector, cs.wmiCollector)

	// Start HTTP server in background
	go func() {
		if err := cs.httpServer.Start(); err != nil {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	return nil
}

func (cs *collectorService) stop() {
	log.Println("Stopping service...")

	if cs.realtimeCollector != nil {
		cs.realtimeCollector.Close()
	}

	if cs.wmiCollector != nil {
		cs.wmiCollector.Close()
	}

	if cs.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cs.httpServer.Shutdown(ctx)
	}
}

// installService installs the Windows service
func installService() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err == nil {
		s.Close()
		return fmt.Errorf("service %s already exists", serviceName)
	}

	s, err = m.CreateService(serviceName, exePath, mgr.Config{
		DisplayName: "Pantoupper Device Collector",
		Description: "Collects device information and exposes it via HTTP API for Android app with device registration",
		StartType:   mgr.StartAutomatic,
	})
	if err != nil {
		return err
	}
	defer s.Close()

	log.Printf("Service %s installed successfully", serviceName)
	return nil
}

// uninstallService uninstalls the Windows service
func uninstallService() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()

	err = s.Delete()
	if err != nil {
		return err
	}

	log.Printf("Service %s uninstalled successfully", serviceName)
	return nil
}

package server

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	pdhCollector "github.com/yoezasapoetro/pantoupper-engine/internal/collector/pdh"
	wmiCollector "github.com/yoezasapoetro/pantoupper-engine/internal/collector/wmi"
	"github.com/yoezasapoetro/pantoupper-engine/pkg/api"
	"github.com/yoezasapoetro/pantoupper-engine/pkg/device"
)

type Config struct {
	Port          string
	UseTLS        bool
	CertPath      string
	KeyPath       string
	DeviceStorage string
}

type Server struct {
	httpServer        *http.Server
	realtimeCollector pdhCollector.RealtimeCollector
	staticCollector   wmiCollector.Collector
	staticData        *api.StaticData
	dataMutex         sync.RWMutex
	cfg               Config
	deviceStorage     *device.Storage
}

func NewServer(cfg Config, realtimeCollector pdhCollector.RealtimeCollector, staticCollector wmiCollector.Collector) *Server {
	return &Server{
		cfg:               cfg,
		realtimeCollector: realtimeCollector,
		staticCollector:   staticCollector,
	}
}

func (s *Server) Start() error {
	// Load device storage
	s.deviceStorage = device.NewStorage(s.cfg.DeviceStorage)
	if err := s.deviceStorage.Load(); err != nil {
		return fmt.Errorf("failed to load device storage: %w", err)
	}

	// Setup routes
	mux := http.NewServeMux()
	mux.HandleFunc("/register", s.registerHandler)
	mux.HandleFunc("/health", s.handleHealth)
	mux.Handle("/api/general", s.withAuthIfNeeded(http.HandlerFunc(s.handleStatic)))
	mux.Handle("/api/realtime/", s.withAuthIfNeeded(http.HandlerFunc(s.handleRealtimeMetric)))

	// Configure TLS if enabled
	var tlsConfig *tls.Config
	if s.cfg.UseTLS {
		cert, err := tls.LoadX509KeyPair(s.cfg.CertPath, s.cfg.KeyPath)
		if err != nil {
			return fmt.Errorf("failed to load TLS certificate: %w", err)
		}
		tlsConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
		}
	}

	s.httpServer = &http.Server{
		Addr:      ":" + s.cfg.Port,
		Handler:   mux,
		TLSConfig: tlsConfig,
	}

	// Start HTTP/HTTPS server
	addr := ":" + s.cfg.Port
	if s.cfg.UseTLS {
		log.Printf("Starting HTTPS server on %s", addr)
		return s.httpServer.ListenAndServeTLS("", "")
	} else {
		log.Printf("Starting HTTP server on %s", addr)
		return s.httpServer.ListenAndServe()
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpServer != nil {
		log.Println("Shutting down HTTP server...")
		return s.httpServer.Shutdown(ctx)
	}
	return nil
}

func (s *Server) registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		AndroidID string `json:"android_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.AndroidID == "" {
		http.Error(w, `{"error":"android_id is required"}`, http.StatusBadRequest)
		return
	}
	dev, err := s.deviceStorage.Register(req.AndroidID)
	if err != nil {
		if errors.Is(err, device.ErrDeviceAlreadyRegistered) {
			w.WriteHeader(http.StatusConflict)
			w.Write([]byte(`{"error":"device already registered"}`))
			return
		}
		http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err.Error()), http.StatusInternalServerError)
		return
	}
	resp := map[string]string{
		"api_key": dev.APIKey,
		"message": "device registered",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// withAuthIfNeeded checks if a device is registered. If so, it wraps the handler with authentication.
// If no device is registered, it allows direct access.
const API_KEY_HEADER = "X-API-Key"

func (s *Server) withAuthIfNeeded(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.deviceStorage.GetDevice() == nil {
			next.ServeHTTP(w, r)
			return
		}
		apiKey := r.Header.Get(API_KEY_HEADER)
		if err := s.deviceStorage.ValidateAPIKey(apiKey); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		next.ServeHTTP(w, r)
	}
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	s.dataMutex.RLock()
	var errs []error
	s.staticData, errs = s.staticCollector.CollectAll()
	defer s.dataMutex.RUnlock()

	if s.staticData == nil {
		log.Printf("No static data found, errors occured %v", errs)
		s.respondWithError(w, "Static data not available", http.StatusServiceUnavailable)
		return
	}

	s.respondWithJSON(w, api.APIResponse[*api.StaticData]{
		Success: true,
		Data:    s.staticData,
	})
}

func (s *Server) handleRealtimeMetric(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/realtime/")
	if path == "" || path == "/" {
		s.respondWithError(w, "Metric not specified. Use: /api/realtime/{cpu|memory|disk|network|processes}", http.StatusBadRequest)
		return
	}
	metric := strings.Trim(path, "/")
	switch metric {
	case "cpu":
		s.handleRealtimeCPU(w, r)
	case "memory":
		s.handleRealtimeMemory(w, r)
	case "disk":
		s.handleRealtimeDisk(w, r)
	case "network":
		s.handleRealtimeNetwork(w, r)
	case "processes":
		s.handleRealtimeProcesses(w, r)
	default:
		s.respondWithError(w, "Unknown metric: "+metric+". Available: cpu, memory, disk, network, processes", http.StatusNotFound)
	}
}

func (s *Server) handleRealtimeCPU(w http.ResponseWriter, r *http.Request) {
	data, err := s.realtimeCollector.CollectCPU()
	if err != nil {
		s.respondWithError(w, fmt.Sprintf("Failed to collect CPU data: %v", err), http.StatusInternalServerError)
		return
	}
	s.respondWithJSON(w, api.APIResponse[map[string]any]{
		Success: true,
		Data: map[string]any{
			"cpu": data,
		},
	})
}

func (s *Server) handleRealtimeMemory(w http.ResponseWriter, r *http.Request) {
	data, err := s.realtimeCollector.CollectMemory()
	if err != nil {
		s.respondWithError(w, fmt.Sprintf("Failed to collect memory data: %v", err), http.StatusInternalServerError)
		return
	}
	s.respondWithJSON(w, api.APIResponse[map[string]any]{
		Success: true,
		Data: map[string]any{
			"memory": data,
		},
	})
}

func (s *Server) handleRealtimeDisk(w http.ResponseWriter, r *http.Request) {
	data, err := s.realtimeCollector.CollectDisk()
	if err != nil {
		s.respondWithError(w, fmt.Sprintf("Failed to collect disk data: %v", err), http.StatusInternalServerError)
		return
	}
	s.respondWithJSON(w, api.APIResponse[map[string]any]{
		Success: true,
		Data: map[string]any{
			"disk_io": data,
		},
	})
}

func (s *Server) handleRealtimeNetwork(w http.ResponseWriter, r *http.Request) {
	data, err := s.realtimeCollector.CollectNetwork()
	if err != nil {
		s.respondWithError(w, fmt.Sprintf("Failed to collect network data: %v", err), http.StatusInternalServerError)
		return
	}
	s.respondWithJSON(w, api.APIResponse[map[string]any]{
		Success: true,
		Data: map[string]any{
			"network": data,
		},
	})
}

func (s *Server) handleRealtimeProcesses(w http.ResponseWriter, r *http.Request) {
	data, err := s.realtimeCollector.CollectProcesses()
	if err != nil {
		s.respondWithError(w, fmt.Sprintf("Failed to collect processes data: %v", err), http.StatusInternalServerError)
		return
	}
	s.respondWithJSON(w, api.APIResponse[map[string]any]{
		Success: true,
		Data: map[string]any{
			"processes": data,
		},
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.respondWithJSON(w, api.APIResponse[map[string]any]{
		Success: true,
		Data: map[string]any{
			"status":    "healthy",
			"timestamp": time.Now(),
		},
	})
}

func (s *Server) respondWithJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

func (s *Server) respondWithError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(api.APIResponse[string]{
		Success: false,
		Error:   message,
	})
}

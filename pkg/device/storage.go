package device

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	// ErrDeviceAlreadyRegistered is returned when attempting to register when a device is already registered.
	ErrDeviceAlreadyRegistered = errors.New("device already registered")
	// ErrNoDeviceRegistered is returned when no device is registered but authentication is attempted.
	ErrNoDeviceRegistered = errors.New("no device registered")
	// ErrInvalidAPIKey is returned when the provided API key does not match the registered device.
	ErrInvalidAPIKey = errors.New("invalid api key")
)

// Storage manages device registration, persistence, and authentication.
type Storage struct {
	mu     sync.RWMutex
	path   string
	device *DeviceInfo
}

// NewStorage creates a new Storage instance with the given file path.
func NewStorage(path string) *Storage {
	return &Storage{path: path}
}

// Load reads the device information from disk and populates the in-memory cache.
// If the file does not exist, it's treated as no device registered.
// If the file exists but cannot be read or parsed, the error is returned.
func (s *Storage) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if file exists.
	if _, err := os.Stat(s.path); err != nil {
		if os.IsNotExist(err) {
			s.device = nil
			return nil
		}
		return fmt.Errorf("error checking device file: %w", err)
	}

	// Read file.
	f, err := os.Open(s.path)
	if err != nil {
		return fmt.Errorf("error opening device file: %w", err)
	}
	defer f.Close()

	var d DeviceInfo
	if err := json.NewDecoder(f).Decode(&d); err != nil {
		return fmt.Errorf("error decoding device file: %w", err)
	}

	s.device = &d
	return nil
}

// GetDevice returns the currently registered device, or nil if none.
func (s *Storage) GetDevice() *DeviceInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.device
}

// Register registers a new Android device.
// It generates a secure API key, saves the device information atomically, and updates the cache.
// Returns an error if a device is already registered or if any step fails.
func (s *Storage) Register(androidID string) (*DeviceInfo, error) {
	if androidID == "" {
		return nil, errors.New("android_id is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.device != nil {
		return nil, ErrDeviceAlreadyRegistered
	}

	apiKey, err := GenerateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate api key: %w", err)
	}

	now := time.Now()
	newDevice := &DeviceInfo{
		AndroidID:    androidID,
		APIKey:       apiKey,
		RegisteredAt: now,
	}

	if err := s.save(newDevice); err != nil {
		return nil, fmt.Errorf("failed to save device: %w", err)
	}

	s.device = newDevice
	return newDevice, nil
}

// save writes the device info to disk atomically.
// Caller must hold the write lock (s.mu) when calling this.
func (s *Storage) save(device *DeviceInfo) error {
	// Ensure directory exists.
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	tmpPath := s.path + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer f.Close()

	if err := json.NewEncoder(f).Encode(device); err != nil {
		return fmt.Errorf("failed to encode device: %w", err)
	}

	// Flush to disk.
	if err := f.Sync(); err != nil {
		return fmt.Errorf("failed to sync temp file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	// Atomic rename replaces the original file.
	if err := os.Rename(tmpPath, s.path); err != nil {
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	// Ensure strict permissions on the final file.
	if err := os.Chmod(s.path, 0600); err != nil {
		log.Printf("Warning: failed to set file permissions: %v", err)
	}

	return nil
}

// ValidateAPIKey checks if the provided key matches the registered device's API key.
// It uses constant-time comparison to avoid timing attacks.
func (s *Storage) ValidateAPIKey(key string) error {
	if err := validateAPIKey(key); err != nil {
		return err
	}

	s.mu.RLock()
	dev := s.device
	s.mu.RUnlock()

	if dev == nil {
		return ErrNoDeviceRegistered
	}

	if subtle.ConstantTimeCompare([]byte(key), []byte(dev.APIKey)) != 1 {
		return ErrInvalidAPIKey
	}

	return nil
}

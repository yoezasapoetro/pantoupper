package device

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func tempFilePath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	return filepath.Join(dir, "device.json")
}

func TestStorage_Load(t *testing.T) {
	// Non-existing file
	path := tempFilePath(t)
	storage := NewStorage(path)
	if err := storage.Load(); err != nil {
		t.Fatalf("expected no error for non-existing file, got %v", err)
	}
	if storage.GetDevice() != nil {
		t.Error("expected device to be nil after load from non-existing file")
	}

	// Valid file
	validPath := tempFilePath(t)
	dev := &DeviceInfo{
		AndroidID:    "test123",
		APIKey:       "key123",
		RegisteredAt: time.Now(),
	}
	data, _ := json.Marshal(dev)
	if err := os.WriteFile(validPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	storage2 := NewStorage(validPath)
	if err := storage2.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	loaded := storage2.GetDevice()
	if loaded == nil {
		t.Fatal("expected device to be loaded")
	}
	if loaded.AndroidID != dev.AndroidID || loaded.APIKey != dev.APIKey {
		t.Errorf("expected device %+v, got %+v", dev, loaded)
	}

	// Corrupt file
	corruptPath := tempFilePath(t)
	os.WriteFile(corruptPath, []byte(`{invalid json`), 0600)
	storage3 := NewStorage(corruptPath)
	if err := storage3.Load(); err == nil {
		t.Fatal("expected error for corrupt file")
	}
}

func TestStorage_Register(t *testing.T) {
	path := tempFilePath(t)
	storage := NewStorage(path)

	// First registration should succeed
	dev1, err := storage.Register("android1")
	if err != nil {
		t.Fatalf("first registration failed: %v", err)
	}
	if dev1.AndroidID != "android1" {
		t.Errorf("unexpected android_id: %s", dev1.AndroidID)
	}
	if dev1.APIKey == "" {
		t.Error("expected non-empty api key")
	}
	// Verify persistence
	storage2 := NewStorage(path)
	if err := storage2.Load(); err != nil {
		t.Fatalf("load after registration failed: %v", err)
	}
	if storage2.GetDevice().APIKey != dev1.APIKey {
		t.Error("api key mismatch after load")
	}

	// Second registration should fail
	_, err = storage.Register("android2")
	if !errors.Is(err, ErrDeviceAlreadyRegistered) {
		t.Fatalf("expected device already registered error, got %v", err)
	}
}

func TestStorage_ValidateAPIKey(t *testing.T) {
	path := tempFilePath(t)
	storage := NewStorage(path)

	// No device registered
	longKey := strings.Repeat("a", 32)
	err := storage.ValidateAPIKey(longKey)
	if !errors.Is(err, ErrNoDeviceRegistered) {
		t.Fatalf("expected ErrNoDeviceRegistered, got %v", err)
	}

	// Register a device
	dev, err := storage.Register("android_test")
	if err != nil {
		t.Fatal(err)
	}

	// Valid key
	if err := storage.ValidateAPIKey(dev.APIKey); err != nil {
		t.Fatalf("expected valid key to succeed, got %v", err)
	}

	// Invalid key (long enough to pass length check)
	err = storage.ValidateAPIKey(strings.Repeat("b", 32))
	if !errors.Is(err, ErrInvalidAPIKey) {
		t.Fatalf("expected ErrInvalidAPIKey, got %v", err)
	}

	// Empty key
	err = storage.ValidateAPIKey("")
	if err == nil {
		t.Error("expected error for empty key")
	}
}

func TestStorage_ConcurrentRegister(t *testing.T) {
	path := tempFilePath(t)
	storage := NewStorage(path)

	const goroutines = 10
	var wg sync.WaitGroup
	wg.Add(goroutines)
	attemptedIDs := make([]string, goroutines)
	for i := 0; i < goroutines; i++ {
		attemptedIDs[i] = fmt.Sprintf("android_%d", i)
	}

	successCount := 0
	var mu sync.Mutex

	for i := 0; i < goroutines; i++ {
		id := attemptedIDs[i]
		go func() {
			defer wg.Done()
			_, err := storage.Register(id)
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			} else if !errors.Is(err, ErrDeviceAlreadyRegistered) {
				t.Errorf("unexpected error from registration: %v", err)
			}
		}()
	}
	wg.Wait()

	if successCount != 1 {
		t.Fatalf("expected exactly 1 successful registration, got %d", successCount)
	}

	// Verify file content
	storage2 := NewStorage(path)
	if err := storage2.Load(); err != nil {
		t.Fatalf("load after concurrent registration failed: %v", err)
	}
	dev := storage2.GetDevice()
	if dev == nil {
		t.Fatal("expected device to be registered")
	}
	// Check AndroidID is among attempted IDs
	found := false
	for _, id := range attemptedIDs {
		if dev.AndroidID == id {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("registered device AndroidID %s not among attempted IDs", dev.AndroidID)
	}
}

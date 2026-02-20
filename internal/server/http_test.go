package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yoezasapoetro/pantoupper-engine/internal/collector/mocks"
	"github.com/yoezasapoetro/pantoupper-engine/pkg/api"
)

func newTestServer() *Server {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	cfg := Config{
		Port:          "8080",
		UseTLS:        false,
		CertPath:      "",
		KeyPath:       "",
		DeviceStorage: "",
	}
	return NewServer(cfg, realtimeCollector, staticCollector)
}

func TestNewServer(t *testing.T) {
	server := newTestServer()
	assert.NotNil(t, server)
}

func TestServer_HandleStatic(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/static", nil)
	w := httptest.NewRecorder()

	server.handleStatic(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response api.APIResponse[*api.StaticData]
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Success)
	assert.NotNil(t, response.Data)
}

func TestServer_HandleStatic_Error(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	staticCollector.SetProcessorError(errors.New("processor error"))
	staticCollector.SetMemoryError(errors.New("memory error"))
	staticCollector.SetDiskError(errors.New("disk error"))
	staticCollector.SetOSError(errors.New("os error"))
	staticCollector.SetSystemError(errors.New("system error"))
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/static", nil)
	w := httptest.NewRecorder()

	server.handleStatic(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestServer_HandleRealtimeCPU(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/cpu", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeCPU(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	assert.NotNil(t, response["data"])

	data := response["data"].(map[string]interface{})
	cpu := data["cpu"].(map[string]interface{})
	assert.Equal(t, 45.5, cpu["total_usage_percent"])
}

func TestServer_HandleRealtimeCPU_Error(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	realtimeCollector.SetCPUError(errors.New("CPU collection failed"))
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/cpu", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeCPU(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	var response api.APIResponse[interface{}]
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.False(t, response.Success)
	assert.Contains(t, response.Error, "Failed to collect CPU data")
}

func TestServer_HandleRealtimeMemory(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/memory", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeMemory(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
	assert.NotNil(t, response["data"])

	data := response["data"].(map[string]interface{})
	memory := data["memory"].(map[string]interface{})
	assert.Equal(t, 8192.5, memory["available_mbytes"])
	assert.Equal(t, 50.2, memory["used_percent"])
}

func TestServer_HandleRealtimeMemory_Error(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	realtimeCollector.SetMemoryError(errors.New("memory collection failed"))
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/memory", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeMemory(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestServer_HandleRealtimeDisk(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/disk", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeDisk(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
}

func TestServer_HandleRealtimeDisk_Error(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	realtimeCollector.SetDiskError(errors.New("disk collection failed"))
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/disk", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeDisk(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestServer_HandleRealtimeNetwork(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/network", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeNetwork(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
}

func TestServer_HandleRealtimeNetwork_Error(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	realtimeCollector.SetNetworkError(errors.New("network collection failed"))
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/network", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeNetwork(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestServer_HandleRealtimeProcesses(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/processes", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeProcesses(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool))
}

func TestServer_HandleRealtimeProcesses_Error(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	realtimeCollector.SetProcessesError(errors.New("process collection failed"))
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/processes", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeProcesses(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestServer_HandleRealtimeMetric_Invalid(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/invalid", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeMetric(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var response api.APIResponse[interface{}]
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.False(t, response.Success)
	assert.Contains(t, response.Error, "Unknown metric")
}

func TestServer_HandleRealtimeMetric_NoMetric(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/realtime/", nil)
	w := httptest.NewRecorder()

	server.handleRealtimeMetric(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var response api.APIResponse[interface{}]
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.False(t, response.Success)
	assert.Contains(t, response.Error, "Metric not specified")
}

func TestServer_HandleHealth(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	req := httptest.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()

	server.handleHealth(w, req)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var response api.APIResponse[interface{}]
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.True(t, response.Success)

	data := response.Data.(map[string]interface{})
	assert.Equal(t, "healthy", data["status"])
	assert.NotNil(t, data["timestamp"])
}

func TestServer_RespondWithJSON(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	w := httptest.NewRecorder()
	data := map[string]string{"test": "value"}

	server.respondWithJSON(w, data)

	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))
}

func TestServer_RespondWithError(t *testing.T) {
	realtimeCollector := mocks.NewMockRealtimeCollector()
	staticCollector := mocks.NewMockWMICollector()
	server := NewServer(Config{Port: "8080", UseTLS: false, CertPath: "", KeyPath: "", DeviceStorage: ""}, realtimeCollector, staticCollector)

	w := httptest.NewRecorder()
	server.respondWithError(w, "Test error", http.StatusBadRequest)

	resp := w.Result()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var response api.APIResponse[interface{}]
	err := json.NewDecoder(resp.Body).Decode(&response)
	assert.NoError(t, err)
	assert.False(t, response.Success)
	assert.Equal(t, "Test error", response.Error)
}

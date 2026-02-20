package device

import "time"

// DeviceInfo represents a registered Android device.
type DeviceInfo struct {
	AndroidID    string    `json:"android_id"`
	APIKey       string    `json:"api_key"`
	RegisteredAt time.Time `json:"registered_at"`
}

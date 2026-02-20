package api

import (
	"time"
)

// StaticData represents the complete hardware inventory of the system
type StaticData struct {
	Processors []ProcessorInfo `json:"processors"`
	Memory     MemoryInfo      `json:"memory"`
	Disks      []DiskInfo      `json:"disks"`
	OS         OSInfo          `json:"os"`
	System     SystemInfo      `json:"system"`
}

// RealtimeData represents real-time performance metrics
type RealtimeData struct {
	Timestamp time.Time      `json:"timestamp"`
	CPU       CPUStats       `json:"cpu"`
	Memory    MemoryStats    `json:"memory"`
	DiskIO    []DiskStats    `json:"disk_io"`
	Network   NetworkStats   `json:"network"`
	Processes []ProcessStats `json:"processes"`
}

// ProcessorInfo contains detailed CPU information
type ProcessorInfo struct {
	Name                 string `json:"name"`
	Manufacturer         string `json:"manufacturer"`
	NumberOfCores        uint32 `json:"number_of_cores"`
	NumberOfLogicalCores uint32 `json:"number_of_logical_cores"`
	Architecture         uint32 `json:"architecture"`
	MaxClockSpeed        uint32 `json:"max_clock_speed_mhz"`
	ProcessorId          string `json:"processor_id"`
}

// MemoryInfo contains RAM information
type MemoryInfo struct {
	TotalPhysicalMemory uint64 `json:"total_physical_memory_bytes"`
	TotalMemoryMB       uint64 `json:"total_memory_mb"`
}

// DiskInfo contains storage device information
type DiskInfo struct {
	Model           string `json:"model"`
	InterfaceType   string `json:"interface_type"`
	MediaType       string `json:"media_type"`
	Size            uint64 `json:"size_bytes"`
	SerialNumber    string `json:"serial_number"`
	FirmwareVersion string `json:"firmware_version"`
	PartitionCount  uint32 `json:"partition_count"`
}

// OSInfo contains operating system information
type OSInfo struct {
	Name             string    `json:"name"`
	Version          string    `json:"version"`
	BuildNumber      string    `json:"build_number"`
	Architecture     string    `json:"architecture"`
	InstallDate      time.Time `json:"install_date"`
	LastBootUpTime   time.Time `json:"last_boot_up_time"`
	RegisteredUser   string    `json:"registered_user"`
	Organization     string    `json:"organization"`
	SerialNumber     string    `json:"serial_number"`
	WindowsDirectory string    `json:"windows_directory"`
	SystemDirectory  string    `json:"system_directory"`
}

// SystemInfo contains general system information
type SystemInfo struct {
	Manufacturer       string `json:"manufacturer"`
	Model              string `json:"model"`
	SystemType         string `json:"system_type"`
	TotalPhysicalRAM   uint64 `json:"total_physical_ram_bytes"`
	NumberOfProcessors uint16 `json:"number_of_processors"`
	Domain             string `json:"domain"`
	CurrentUser        string `json:"current_user"`
	BIOSVendor         string `json:"bios_vendor"`
	BIOSVersion        string `json:"bios_version"`
	BIOSDate           string `json:"bios_date"`
	SerialNumber       string `json:"serial_number"`
}

// CPUStats contains real-time CPU metrics
type CPUStats struct {
	TotalUsagePercent float64   `json:"total_usage_percent"`
	PerCoreUsage      []float64 `json:"per_core_usage"`
}

// MemoryStats contains real-time memory metrics
type MemoryStats struct {
	AvailableMBytes float64 `json:"available_mbytes"`
	PagesPerSec     float64 `json:"pages_per_sec"`
	UsedPercent     float64 `json:"used_percent"`
}

// DiskStats contains real-time disk I/O metrics
type DiskStats struct {
	Name          string  `json:"name"`
	PercentTime   float64 `json:"percent_time"`
	ReadBytesSec  float64 `json:"read_bytes_sec"`
	WriteBytesSec float64 `json:"write_bytes_sec"`
}

// NetworkStats contains real-time network metrics
type NetworkStats struct {
	TotalPacketsSec float64            `json:"total_packets_sec"`
	Interfaces      []NetworkInterface `json:"interfaces"`
}

// NetworkInterface contains per-interface network metrics
type NetworkInterface struct {
	Name         string  `json:"name"`
	PacketsSec   float64 `json:"packets_sec"`
	BytesSentSec float64 `json:"bytes_sent_sec"`
	BytesRecvSec float64 `json:"bytes_recv_sec"`
}

// ProcessStats contains process-level metrics
type ProcessStats struct {
	Name           string  `json:"name"`
	Pid            uint32  `json:"pid"`
	CPUPercent     float64 `json:"cpu_percent"`
	WorkingSet     uint64  `json:"working_set_bytes"`
	DiskIOBytesSec uint64  `json:"disk_io_bytes_sec"`
}

// APIResponse represents the standard API response format
type APIResponse[T any] struct {
	Success bool   `json:"success"`
	Data    T      `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

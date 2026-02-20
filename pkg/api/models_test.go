package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestStaticDataJSON(t *testing.T) {
	data := StaticData{
		Processors: []ProcessorInfo{
			{
				Name:                 "Intel Core i7",
				Manufacturer:         "Intel",
				NumberOfCores:        4,
				NumberOfLogicalCores: 8,
				MaxClockSpeed:        3200,
			},
		},
		Memory: MemoryInfo{
			TotalPhysicalMemory: 17179869184,
			TotalMemoryMB:       16384,
		},
	}

	jsonData, err := json.Marshal(data)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "\"processors\"")
	assert.Contains(t, string(jsonData), "Intel Core i7")
	assert.Contains(t, string(jsonData), "\"total_memory_mb\":16384")
}

func TestProcessorInfoJSON(t *testing.T) {
	proc := ProcessorInfo{
		Name:                 "AMD Ryzen 9",
		Manufacturer:         "AMD",
		NumberOfCores:        12,
		NumberOfLogicalCores: 24,
		Architecture:         9,
		MaxClockSpeed:        3700,
		ProcessorId:          "BFEBFBFF00000A20",
	}

	jsonData, err := json.Marshal(proc)
	assert.NoError(t, err)

	var unmarshaled ProcessorInfo
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, proc.Name, unmarshaled.Name)
	assert.Equal(t, proc.NumberOfCores, unmarshaled.NumberOfCores)
	assert.Equal(t, proc.MaxClockSpeed, unmarshaled.MaxClockSpeed)
}

func TestMemoryInfoJSON(t *testing.T) {
	mem := MemoryInfo{
		TotalPhysicalMemory: 8589934592,
		TotalMemoryMB:       8192,
	}

	jsonData, err := json.Marshal(mem)
	assert.NoError(t, err)

	var unmarshaled MemoryInfo
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, mem.TotalMemoryMB, unmarshaled.TotalMemoryMB)
}

func TestDiskInfoJSON(t *testing.T) {
	disk := DiskInfo{
		Model:          "Samsung SSD 860",
		InterfaceType:  "SCSI",
		MediaType:      "SSD",
		Size:           512110190592,
		SerialNumber:   "S3Z8NB0K123456",
		PartitionCount: 3,
	}

	jsonData, err := json.Marshal(disk)
	assert.NoError(t, err)

	var unmarshaled DiskInfo
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, disk.Model, unmarshaled.Model)
	assert.Equal(t, disk.MediaType, unmarshaled.MediaType)
}

func TestOSInfoJSON(t *testing.T) {
	os := OSInfo{
		Name:             "Microsoft Windows 11 Pro",
		Version:          "10.0.22000",
		BuildNumber:      "22000",
		Architecture:     "64-bit",
		RegisteredUser:   "Test User",
		WindowsDirectory: "C:\\Windows",
	}

	jsonData, err := json.Marshal(os)
	assert.NoError(t, err)

	var unmarshaled OSInfo
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, os.Name, unmarshaled.Name)
	assert.Equal(t, os.BuildNumber, unmarshaled.BuildNumber)
}

func TestSystemInfoJSON(t *testing.T) {
	sys := SystemInfo{
		Manufacturer:       "Dell Inc.",
		Model:              "XPS 15",
		TotalPhysicalRAM:   17179869184,
		NumberOfProcessors: 1,
		BIOSVendor:         "Dell Inc.",
		SerialNumber:       "ABC123",
	}

	jsonData, err := json.Marshal(sys)
	assert.NoError(t, err)

	var unmarshaled SystemInfo
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, sys.Manufacturer, unmarshaled.Manufacturer)
	assert.Equal(t, sys.SerialNumber, unmarshaled.SerialNumber)
}

func TestCPUStatsJSON(t *testing.T) {
	cpu := CPUStats{
		TotalUsagePercent: 45.5,
		PerCoreUsage:      []float64{50.0, 40.0, 55.0, 37.0},
	}

	jsonData, err := json.Marshal(cpu)
	assert.NoError(t, err)

	var unmarshaled CPUStats
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, cpu.TotalUsagePercent, unmarshaled.TotalUsagePercent)
	assert.Len(t, unmarshaled.PerCoreUsage, 4)
}

func TestMemoryStatsJSON(t *testing.T) {
	mem := MemoryStats{
		AvailableMBytes: 8192.5,
		PagesPerSec:     125.3,
		UsedPercent:     50.2,
	}

	jsonData, err := json.Marshal(mem)
	assert.NoError(t, err)

	var unmarshaled MemoryStats
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.InDelta(t, mem.AvailableMBytes, unmarshaled.AvailableMBytes, 0.01)
}

func TestDiskStatsJSON(t *testing.T) {
	disk := DiskStats{
		Name:          "0 C:",
		PercentTime:   25.5,
		ReadBytesSec:  1048576.0,
		WriteBytesSec: 524288.0,
	}

	jsonData, err := json.Marshal(disk)
	assert.NoError(t, err)

	var unmarshaled DiskStats
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, disk.Name, unmarshaled.Name)
	assert.InDelta(t, disk.PercentTime, unmarshaled.PercentTime, 0.01)
}

func TestNetworkStatsJSON(t *testing.T) {
	net := NetworkStats{
		TotalPacketsSec: 1523.5,
		Interfaces: []NetworkInterface{
			{
				Name:         "Ethernet",
				PacketsSec:   1250.3,
				BytesSentSec: 1048576.0,
				BytesRecvSec: 2097152.0,
			},
		},
	}

	jsonData, err := json.Marshal(net)
	assert.NoError(t, err)

	var unmarshaled NetworkStats
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, net.TotalPacketsSec, unmarshaled.TotalPacketsSec)
	assert.Len(t, unmarshaled.Interfaces, 1)
}

func TestProcessStatsJSON(t *testing.T) {
	proc := ProcessStats{
		Name:           "chrome",
		Pid:            1234,
		CPUPercent:     12.5,
		WorkingSet:     209715200,
		DiskIOBytesSec: 1048576,
	}

	jsonData, err := json.Marshal(proc)
	assert.NoError(t, err)

	var unmarshaled ProcessStats
	err = json.Unmarshal(jsonData, &unmarshaled)
	assert.NoError(t, err)
	assert.Equal(t, proc.Name, unmarshaled.Name)
	assert.Equal(t, proc.Pid, unmarshaled.Pid)
}

func TestAPIResponseJSON(t *testing.T) {
	successResp := APIResponse[map[string]string]{
		Success: true,
		Data: map[string]string{
			"status": "healthy",
		},
	}

	jsonData, err := json.Marshal(successResp)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "\"success\":true")

	errorResp := APIResponse[any]{
		Success: false,
		Error:   "Test error message",
	}

	jsonData, err = json.Marshal(errorResp)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "\"success\":false")
	assert.Contains(t, string(jsonData), "Test error message")
}

func TestRealtimeDataJSON(t *testing.T) {
	now := time.Now()
	data := RealtimeData{
		Timestamp: now,
		CPU: CPUStats{
			TotalUsagePercent: 50.0,
		},
		Memory: MemoryStats{
			UsedPercent: 60.0,
		},
	}

	jsonData, err := json.Marshal(data)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "\"timestamp\"")
	assert.Contains(t, string(jsonData), "\"cpu\"")
	assert.Contains(t, string(jsonData), "\"memory\"")
}

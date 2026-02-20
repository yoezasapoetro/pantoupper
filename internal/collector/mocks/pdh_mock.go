package mocks

import (
	"errors"
	"github.com/yoezasapoetro/pantoupper-engine/pkg/api"
)

type MockRealtimeCollector struct {
	CPUStats       *api.CPUStats
	MemoryStats    *api.MemoryStats
	DiskStats      []api.DiskStats
	NetworkStats   *api.NetworkStats
	ProcessStats   []api.ProcessStats
	TotalMemory    uint64
	cpuError       error
	memoryError    error
	diskError      error
	networkError   error
	processesError error
}

func NewMockRealtimeCollector() *MockRealtimeCollector {
	return &MockRealtimeCollector{
		CPUStats: &api.CPUStats{
			TotalUsagePercent: 45.5,
			PerCoreUsage:      []float64{50.0, 40.0, 55.0, 37.0},
		},
		MemoryStats: &api.MemoryStats{
			AvailableMBytes: 8192.5,
			PagesPerSec:     125.3,
			UsedPercent:     50.2,
		},
		DiskStats: []api.DiskStats{
			{
				Name:          "0 C:",
				PercentTime:   25.5,
				ReadBytesSec:  1048576.0,
				WriteBytesSec: 524288.0,
			},
			{
				Name:          "1 D:",
				PercentTime:   10.2,
				ReadBytesSec:  524288.0,
				WriteBytesSec: 262144.0,
			},
		},
		NetworkStats: &api.NetworkStats{
			TotalPacketsSec: 1523.5,
			Interfaces: []api.NetworkInterface{
				{
					Name:         "Ethernet",
					PacketsSec:   1250.3,
					BytesSentSec: 1048576.0,
					BytesRecvSec: 2097152.0,
				},
				{
					Name:         "Wi-Fi",
					PacketsSec:   273.2,
					BytesSentSec: 524288.0,
					BytesRecvSec: 1048576.0,
				},
			},
		},
		ProcessStats: []api.ProcessStats{
			{
				Name:           "chrome",
				Pid:            1234,
				CPUPercent:     12.5,
				WorkingSet:     209715200,
				DiskIOBytesSec: 1048576,
			},
			{
				Name:           "vscode",
				Pid:            5678,
				CPUPercent:     8.3,
				WorkingSet:     157286400,
				DiskIOBytesSec: 524288,
			},
		},
	}
}

func (m *MockRealtimeCollector) CollectCPU() (*api.CPUStats, error) {
	if m.cpuError != nil {
		return nil, m.cpuError
	}
	return m.CPUStats, nil
}

func (m *MockRealtimeCollector) CollectMemory() (*api.MemoryStats, error) {
	if m.memoryError != nil {
		return nil, m.memoryError
	}
	return m.MemoryStats, nil
}

func (m *MockRealtimeCollector) CollectDisk() ([]api.DiskStats, error) {
	if m.diskError != nil {
		return nil, m.diskError
	}
	return m.DiskStats, nil
}

func (m *MockRealtimeCollector) CollectNetwork() (*api.NetworkStats, error) {
	if m.networkError != nil {
		return nil, m.networkError
	}
	return m.NetworkStats, nil
}

func (m *MockRealtimeCollector) CollectProcesses() ([]api.ProcessStats, error) {
	if m.processesError != nil {
		return nil, m.processesError
	}
	return m.ProcessStats, nil
}

func (m *MockRealtimeCollector) SetTotalMemory(total uint64) {
	m.TotalMemory = total
}

func (m *MockRealtimeCollector) Close() {
}

func (m *MockRealtimeCollector) SetCPUError(err error) {
	m.cpuError = err
}

func (m *MockRealtimeCollector) SetMemoryError(err error) {
	m.memoryError = err
}

func (m *MockRealtimeCollector) SetDiskError(err error) {
	m.diskError = err
}

func (m *MockRealtimeCollector) SetNetworkError(err error) {
	m.networkError = err
}

func (m *MockRealtimeCollector) SetProcessesError(err error) {
	m.processesError = err
}

func NewMockRealtimeCollectorWithErrors() *MockRealtimeCollector {
	mock := NewMockRealtimeCollector()
	mock.cpuError = errors.New("CPU collection failed")
	mock.memoryError = errors.New("Memory collection failed")
	mock.diskError = errors.New("Disk collection failed")
	mock.networkError = errors.New("Network collection failed")
	mock.processesError = errors.New("Process collection failed")
	return mock
}

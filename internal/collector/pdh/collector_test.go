package pdh

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yoezasapoetro/pantoupper-engine/internal/collector/mocks"
	"github.com/yoezasapoetro/pantoupper-engine/pkg/api"
)

func TestNewRealtimeCollector(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()
	assert.NotNil(t, collector)
}

func TestRealtimeCollector_SetTotalMemory(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()

	totalMemory := uint64(17179869184)
	collector.SetTotalMemory(totalMemory)
	assert.Equal(t, totalMemory, collector.TotalMemory)
}

func TestRealtimeCollector_CollectCPU(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()

	stats, err := collector.CollectCPU()
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, 45.5, stats.TotalUsagePercent)
	assert.Equal(t, 4, len(stats.PerCoreUsage))
	assert.Equal(t, []float64{50.0, 40.0, 55.0, 37.0}, stats.PerCoreUsage)
}

func TestRealtimeCollector_CollectCPU_Error(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()
	testError := errors.New("CPU collection failed")
	collector.SetCPUError(testError)

	stats, err := collector.CollectCPU()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, stats)
}

func TestRealtimeCollector_CollectMemory(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()

	stats, err := collector.CollectMemory()
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, 8192.5, stats.AvailableMBytes)
	assert.Equal(t, 125.3, stats.PagesPerSec)
	assert.Equal(t, 50.2, stats.UsedPercent)
}

func TestRealtimeCollector_CollectMemory_Error(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()
	testError := errors.New("memory collection failed")
	collector.SetMemoryError(testError)

	stats, err := collector.CollectMemory()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, stats)
}

func TestRealtimeCollector_CollectDisk(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()

	stats, err := collector.CollectDisk()
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, 2, len(stats))

	assert.Equal(t, "0 C:", stats[0].Name)
	assert.Equal(t, 25.5, stats[0].PercentTime)
	assert.Equal(t, 1048576.0, stats[0].ReadBytesSec)
	assert.Equal(t, 524288.0, stats[0].WriteBytesSec)

	assert.Equal(t, "1 D:", stats[1].Name)
	assert.Equal(t, 10.2, stats[1].PercentTime)
}

func TestRealtimeCollector_CollectDisk_Error(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()
	testError := errors.New("disk collection failed")
	collector.SetDiskError(testError)

	stats, err := collector.CollectDisk()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, stats)
}

func TestRealtimeCollector_CollectNetwork(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()

	stats, err := collector.CollectNetwork()
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, 1523.5, stats.TotalPacketsSec)
	assert.Equal(t, 2, len(stats.Interfaces))

	assert.Equal(t, "Ethernet", stats.Interfaces[0].Name)
	assert.Equal(t, 1250.3, stats.Interfaces[0].PacketsSec)
	assert.Equal(t, 1048576.0, stats.Interfaces[0].BytesSentSec)
	assert.Equal(t, 2097152.0, stats.Interfaces[0].BytesRecvSec)
}

func TestRealtimeCollector_CollectNetwork_Error(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()
	testError := errors.New("network collection failed")
	collector.SetNetworkError(testError)

	stats, err := collector.CollectNetwork()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, stats)
}

func TestRealtimeCollector_CollectProcesses(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()

	stats, err := collector.CollectProcesses()
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, 2, len(stats))

	assert.Equal(t, "chrome", stats[0].Name)
	assert.Equal(t, uint32(1234), stats[0].Pid)
	assert.Equal(t, 12.5, stats[0].CPUPercent)
	assert.Equal(t, uint64(209715200), stats[0].WorkingSet)

	assert.Equal(t, "vscode", stats[1].Name)
	assert.Equal(t, uint32(5678), stats[1].Pid)
}

func TestRealtimeCollector_CollectProcesses_Error(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()
	testError := errors.New("process collection failed")
	collector.SetProcessesError(testError)

	stats, err := collector.CollectProcesses()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, stats)
}

func TestRealtimeCollector_Close(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()
	collector.Close()
}

func TestRealtimeCollector_AllErrors(t *testing.T) {
	collector := mocks.NewMockRealtimeCollectorWithErrors()

	_, err := collector.CollectCPU()
	assert.Error(t, err)

	_, err = collector.CollectMemory()
	assert.Error(t, err)

	_, err = collector.CollectDisk()
	assert.Error(t, err)

	_, err = collector.CollectNetwork()
	assert.Error(t, err)

	_, err = collector.CollectProcesses()
	assert.Error(t, err)
}

func TestRealtimeCollector_CustomData(t *testing.T) {
	collector := mocks.NewMockRealtimeCollector()

	collector.CPUStats = &api.CPUStats{
		TotalUsagePercent: 75.5,
		PerCoreUsage:      []float64{80.0, 70.0, 75.0, 77.0},
	}

	stats, err := collector.CollectCPU()
	assert.NoError(t, err)
	assert.Equal(t, 75.5, stats.TotalUsagePercent)
	assert.Equal(t, 4, len(stats.PerCoreUsage))
}

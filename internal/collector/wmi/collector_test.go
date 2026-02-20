package wmi

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yoezasapoetro/pantoupper-engine/internal/collector/mocks"
	"github.com/yoezasapoetro/pantoupper-engine/pkg/api"
)

func TestNewCollector(t *testing.T) {
	collector := mocks.NewMockWMICollector()
	assert.NotNil(t, collector)
}

func TestCollector_Close(t *testing.T) {
	collector := mocks.NewMockWMICollector()
	err := collector.Close()
	assert.NoError(t, err)
}

func TestCollector_GetProcessorInfo(t *testing.T) {
	collector := mocks.NewMockWMICollector()

	procs, err := collector.GetProcessorInfo()
	assert.NoError(t, err)
	assert.NotEmpty(t, procs)
	assert.Equal(t, 1, len(procs))

	proc := procs[0]
	assert.Equal(t, "Intel Core i7-9700K", proc.Name)
	assert.Equal(t, "Intel", proc.Manufacturer)
	assert.Equal(t, uint32(8), proc.NumberOfCores)
	assert.Equal(t, uint32(8), proc.NumberOfLogicalCores)
	assert.Equal(t, uint32(9), proc.Architecture)
	assert.Equal(t, uint32(3600), proc.MaxClockSpeed)
}

func TestCollector_GetProcessorInfo_Error(t *testing.T) {
	collector := mocks.NewMockWMICollector()
	testError := errors.New("WMI query failed")
	collector.SetProcessorError(testError)

	procs, err := collector.GetProcessorInfo()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, procs)
}

func TestCollector_GetMemoryInfo(t *testing.T) {
	collector := mocks.NewMockWMICollector()

	mem, err := collector.GetMemoryInfo()
	assert.NoError(t, err)
	assert.NotNil(t, mem)
	assert.Equal(t, uint64(17179869184), mem.TotalPhysicalMemory)
	assert.Equal(t, uint64(16384), mem.TotalMemoryMB)
}

func TestCollector_GetMemoryInfo_Error(t *testing.T) {
	collector := mocks.NewMockWMICollector()
	testError := errors.New("memory query failed")
	collector.SetMemoryError(testError)

	mem, err := collector.GetMemoryInfo()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, mem)
}

func TestCollector_GetDiskInfo(t *testing.T) {
	collector := mocks.NewMockWMICollector()

	disks, err := collector.GetDiskInfo()
	assert.NoError(t, err)
	assert.NotNil(t, disks)
	assert.Equal(t, 1, len(disks))

	disk := disks[0]
	assert.Equal(t, "Samsung SSD 860 EVO 500GB", disk.Model)
	assert.Equal(t, "SCSI", disk.InterfaceType)
	assert.Equal(t, "SSD", disk.MediaType)
	assert.Equal(t, uint64(500107862016), disk.Size)
	assert.Equal(t, "S3Z8NB0K123456", disk.SerialNumber)
	assert.Equal(t, uint32(3), disk.PartitionCount)
}

func TestCollector_GetDiskInfo_Error(t *testing.T) {
	collector := mocks.NewMockWMICollector()
	testError := errors.New("disk query failed")
	collector.SetDiskError(testError)

	disks, err := collector.GetDiskInfo()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, disks)
}

func TestCollector_GetOSInfo(t *testing.T) {
	collector := mocks.NewMockWMICollector()

	os, err := collector.GetOSInfo()
	assert.NoError(t, err)
	assert.NotNil(t, os)
	assert.Equal(t, "Microsoft Windows 11 Pro", os.Name)
	assert.Equal(t, "10.0.22000", os.Version)
	assert.Equal(t, "22000", os.BuildNumber)
	assert.Equal(t, "64-bit", os.Architecture)
}

func TestCollector_GetOSInfo_Error(t *testing.T) {
	collector := mocks.NewMockWMICollector()
	testError := errors.New("OS query failed")
	collector.SetOSError(testError)

	os, err := collector.GetOSInfo()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, os)
}

func TestCollector_GetSystemInfo(t *testing.T) {
	collector := mocks.NewMockWMICollector()

	sys, err := collector.GetSystemInfo()
	assert.NoError(t, err)
	assert.NotNil(t, sys)
	assert.Equal(t, "Dell Inc.", sys.Manufacturer)
	assert.Equal(t, "XPS 15 9520", sys.Model)
	assert.Equal(t, "x64-based PC", sys.SystemType)
	assert.Equal(t, uint64(17179869184), sys.TotalPhysicalRAM)
}

func TestCollector_GetSystemInfo_Error(t *testing.T) {
	collector := mocks.NewMockWMICollector()
	testError := errors.New("system query failed")
	collector.SetSystemError(testError)

	sys, err := collector.GetSystemInfo()
	assert.Error(t, err)
	assert.Equal(t, testError, err)
	assert.Nil(t, sys)
}

func TestCollector_CollectAll(t *testing.T) {
	collector := mocks.NewMockWMICollector()

	data, errors := collector.CollectAll()
	assert.NotNil(t, data)
	assert.Empty(t, errors)
	assert.NotEmpty(t, data.Processors)
	assert.NotNil(t, data.Memory)
	assert.NotEmpty(t, data.Disks)
	assert.NotNil(t, data.OS)
	assert.NotNil(t, data.System)
}

func TestCollector_CollectAll_WithErrors(t *testing.T) {
	collector := mocks.NewMockWMICollector()
	collector.SetMemoryError(errors.New("memory error"))
	collector.SetDiskError(errors.New("disk error"))

	data, errs := collector.CollectAll()
	assert.NotNil(t, data)
	assert.Equal(t, 2, len(errs))
	assert.NotEmpty(t, data.Processors)
	assert.Empty(t, data.Memory.TotalPhysicalMemory)
	assert.Empty(t, data.Disks)
	assert.NotNil(t, data.OS)
	assert.NotNil(t, data.System)
}

func TestCollector_CustomData(t *testing.T) {
	collector := mocks.NewMockWMICollector()

	collector.ProcessorInfo = []api.ProcessorInfo{
		{
			Name:                 "Custom CPU",
			Manufacturer:         "Custom Manufacturer",
			NumberOfCores:        16,
			NumberOfLogicalCores: 32,
		},
	}

	procs, err := collector.GetProcessorInfo()
	assert.NoError(t, err)
	assert.Equal(t, "Custom CPU", procs[0].Name)
	assert.Equal(t, uint32(16), procs[0].NumberOfCores)
}

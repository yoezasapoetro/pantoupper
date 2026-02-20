package mocks

import (
	"github.com/yoezasapoetro/pantoupper-engine/pkg/api"
)

type MockWMICollector struct {
	ProcessorInfo  []api.ProcessorInfo
	MemoryInfo     *api.MemoryInfo
	DiskInfo       []api.DiskInfo
	OSInfo         *api.OSInfo
	SystemInfo     *api.SystemInfo
	Errors         []error
	processorError error
	memoryError    error
	diskError      error
	osError        error
	systemError    error
}

func NewMockWMICollector() *MockWMICollector {
	return &MockWMICollector{
		ProcessorInfo: []api.ProcessorInfo{
			{
				Name:                 "Intel Core i7-9700K",
				Manufacturer:         "Intel",
				NumberOfCores:        8,
				NumberOfLogicalCores: 8,
				Architecture:         9,
				MaxClockSpeed:        3600,
				ProcessorId:          "BFEBFBFF000906EA",
			},
		},
		MemoryInfo: &api.MemoryInfo{
			TotalPhysicalMemory: 17179869184,
			TotalMemoryMB:       16384,
		},
		DiskInfo: []api.DiskInfo{
			{
				Model:           "Samsung SSD 860 EVO 500GB",
				InterfaceType:   "SCSI",
				MediaType:       "SSD",
				Size:            500107862016,
				SerialNumber:    "S3Z8NB0K123456",
				FirmwareVersion: "2B6Q",
				PartitionCount:  3,
			},
		},
		OSInfo: &api.OSInfo{
			Name:             "Microsoft Windows 11 Pro",
			Version:          "10.0.22000",
			BuildNumber:      "22000",
			Architecture:     "64-bit",
			RegisteredUser:   "Test User",
			Organization:     "Test Org",
			SerialNumber:     "00330-80000-00000-AA000",
			WindowsDirectory: "C:\\Windows",
			SystemDirectory:  "C:\\Windows\\system32",
		},
		SystemInfo: &api.SystemInfo{
			Manufacturer:       "Dell Inc.",
			Model:              "XPS 15 9520",
			SystemType:         "x64-based PC",
			TotalPhysicalRAM:   17179869184,
			NumberOfProcessors: 1,
			Domain:             "WORKGROUP",
			CurrentUser:        "TestUser",
			BIOSVendor:         "Dell Inc.",
			BIOSVersion:        "1.0.0",
			BIOSDate:           "20220101000000.000000+000",
			SerialNumber:       "ABC123DEF456",
		},
	}
}

func (m *MockWMICollector) GetProcessorInfo() ([]api.ProcessorInfo, error) {
	if m.processorError != nil {
		return nil, m.processorError
	}
	return m.ProcessorInfo, nil
}

func (m *MockWMICollector) GetMemoryInfo() (*api.MemoryInfo, error) {
	if m.memoryError != nil {
		return nil, m.memoryError
	}
	return m.MemoryInfo, nil
}

func (m *MockWMICollector) GetDiskInfo() ([]api.DiskInfo, error) {
	if m.diskError != nil {
		return nil, m.diskError
	}
	return m.DiskInfo, nil
}

func (m *MockWMICollector) GetOSInfo() (*api.OSInfo, error) {
	if m.osError != nil {
		return nil, m.osError
	}
	return m.OSInfo, nil
}

func (m *MockWMICollector) GetSystemInfo() (*api.SystemInfo, error) {
	if m.systemError != nil {
		return nil, m.systemError
	}
	return m.SystemInfo, nil
}

func (m *MockWMICollector) CollectAll() (*api.StaticData, []error) {
	data := &api.StaticData{}
	var errors []error

	if proc, err := m.GetProcessorInfo(); err == nil {
		data.Processors = proc
	} else {
		errors = append(errors, err)
	}

	if mem, err := m.GetMemoryInfo(); err == nil {
		data.Memory = *mem
	} else {
		errors = append(errors, err)
	}

	if disks, err := m.GetDiskInfo(); err == nil {
		data.Disks = disks
	} else {
		errors = append(errors, err)
	}

	if os, err := m.GetOSInfo(); err == nil {
		data.OS = *os
	} else {
		errors = append(errors, err)
	}

	if sys, err := m.GetSystemInfo(); err == nil {
		data.System = *sys
	} else {
		errors = append(errors, err)
	}

	return data, errors
}

func (m *MockWMICollector) Close() error {
	return nil
}

func (m *MockWMICollector) SetProcessorError(err error) {
	m.processorError = err
}

func (m *MockWMICollector) SetMemoryError(err error) {
	m.memoryError = err
}

func (m *MockWMICollector) SetDiskError(err error) {
	m.diskError = err
}

func (m *MockWMICollector) SetOSError(err error) {
	m.osError = err
}

func (m *MockWMICollector) SetSystemError(err error) {
	m.systemError = err
}

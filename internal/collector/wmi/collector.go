package wmi

import (
	"fmt"

	"github.com/yoezasapoetro/pantoupper-engine/pkg/api"
	"github.com/yusufpapurcu/wmi"
)

func NewCollector() (*WMICollector, error) {
	return &WMICollector{}, nil
}

func (c *WMICollector) Close() error {
	return nil
}

func (c *WMICollector) CollectAll() (*api.StaticData, []error) {
	result := &api.StaticData{}
	var errors []error

	if proc, err := c.GetProcessorInfo(); err == nil {
		result.Processors = proc
	} else {
		errors = append(errors, fmt.Errorf("processor: %w", err))
	}

	if mem, err := c.GetMemoryInfo(); err == nil {
		result.Memory = *mem
	} else {
		errors = append(errors, fmt.Errorf("memory: %w", err))
	}

	if disks, err := c.GetDiskInfo(); err == nil {
		result.Disks = disks
	} else {
		errors = append(errors, fmt.Errorf("disks: %w", err))
	}

	if os, err := c.GetOSInfo(); err == nil {
		result.OS = *os
	} else {
		errors = append(errors, fmt.Errorf("os: %w", err))
	}

	if sys, err := c.GetSystemInfo(); err == nil {
		result.System = *sys
	} else {
		errors = append(errors, fmt.Errorf("system: %w", err))
	}

	return result, errors
}

func (c *WMICollector) GetProcessorInfo() ([]api.ProcessorInfo, error) {
	var win32Proc []Win32_Processor
	err := wmi.Query("SELECT * FROM Win32_Processor", &win32Proc)
	if err != nil {
		return nil, err
	}

	var results []api.ProcessorInfo
	for _, p := range win32Proc {
		results = append(results, api.ProcessorInfo{
			Name:                 p.Name,
			Manufacturer:         p.Manufacturer,
			NumberOfCores:        p.NumberOfCores,
			NumberOfLogicalCores: p.NumberOfLogicalProcessors,
			Architecture:         uint32(p.Architecture),
			MaxClockSpeed:        p.MaxClockSpeed,
			ProcessorId:          p.ProcessorId,
		})
	}

	return results, nil
}

func (c *WMICollector) GetMemoryInfo() (*api.MemoryInfo, error) {
	var win32CS []Win32_ComputerSystem
	err := wmi.Query("SELECT * FROM Win32_ComputerSystem", &win32CS)
	if err != nil {
		return nil, err
	}

	if len(win32CS) == 0 {
		return nil, nil
	}

	total := win32CS[0].TotalPhysicalMemory

	return &api.MemoryInfo{
		TotalPhysicalMemory: total,
		TotalMemoryMB:       total / 1024 / 1024,
	}, nil
}

func (c *WMICollector) GetDiskInfo() ([]api.DiskInfo, error) {
	var win32Disks []Win32_DiskDrive
	err := wmi.Query("SELECT * FROM Win32_DiskDrive", &win32Disks)
	if err != nil {
		return nil, err
	}

	var disks []api.DiskInfo
	for _, d := range win32Disks {
		disks = append(disks, api.DiskInfo{
			Model:           d.Model,
			InterfaceType:   d.InterfaceType,
			Size:            d.Size,
			SerialNumber:    d.SerialNumber,
			FirmwareVersion: d.FirmwareRevision,
			PartitionCount:  d.Partitions,
			MediaType:       "Unknown",
		})
	}

	return disks, nil
}

func (c *WMICollector) GetOSInfo() (*api.OSInfo, error) {
	var win32OS []Win32_OperatingSystem
	err := wmi.Query("SELECT * FROM Win32_OperatingSystem", &win32OS)
	if err != nil {
		return nil, err
	}

	if len(win32OS) == 0 {
		return nil, nil
	}

	os := win32OS[0]

	return &api.OSInfo{
		Name:             os.Caption,
		Version:          os.Version,
		BuildNumber:      os.BuildNumber,
		Architecture:     os.OSArchitecture,
		InstallDate:      os.InstallDate,
		LastBootUpTime:   os.LastBootUpTime,
		RegisteredUser:   os.RegisteredUser,
		Organization:     os.Organization,
		SerialNumber:     os.SerialNumber,
		WindowsDirectory: os.WindowsDirectory,
		SystemDirectory:  os.SystemDirectory,
	}, nil
}

func (c *WMICollector) GetSystemInfo() (*api.SystemInfo, error) {
	var win32CS []Win32_ComputerSystem
	err := wmi.Query("SELECT * FROM Win32_ComputerSystem", &win32CS)
	if err != nil {
		return nil, err
	}

	var win32BIOS []Win32_BIOS
	err = wmi.Query("SELECT * FROM Win32_BIOS", &win32BIOS)
	if err != nil {
		return nil, err
	}

	if len(win32CS) == 0 || len(win32BIOS) == 0 {
		return nil, nil
	}

	cs := win32CS[0]
	bios := win32BIOS[0]

	return &api.SystemInfo{
		Manufacturer:       cs.Manufacturer,
		Model:              cs.Model,
		TotalPhysicalRAM:   cs.TotalPhysicalMemory,
		NumberOfProcessors: cs.NumberOfLogicalProcessors,
		Domain:             cs.Domain,
		BIOSVendor:         bios.Manufacturer,
		BIOSVersion:        bios.SMBIOSBIOSVersion,
		BIOSDate:           bios.ReleaseDate,
		SerialNumber:       bios.SerialNumber,
	}, nil
}

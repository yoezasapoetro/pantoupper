package wmi

import (
	"time"

	"github.com/yoezasapoetro/pantoupper-engine/pkg/api"
)

type Collector interface {
	GetProcessorInfo() ([]api.ProcessorInfo, error)
	GetMemoryInfo() (*api.MemoryInfo, error)
	GetDiskInfo() ([]api.DiskInfo, error)
	GetOSInfo() (*api.OSInfo, error)
	GetSystemInfo() (*api.SystemInfo, error)
	CollectAll() (*api.StaticData, []error)
	Close() error
}

type Win32_Processor struct {
	Name                      string
	Manufacturer              string
	NumberOfCores             uint32
	NumberOfLogicalProcessors uint32
	Architecture              uint16
	MaxClockSpeed             uint32
	ProcessorId               string
}

type Win32_ComputerSystem struct {
	AdminPasswordStatus       uint16
	TotalPhysicalMemory       uint64
	Manufacturer              string
	Model                     string
	NumberOfLogicalProcessors uint16
	Domain                    string
}

type Win32_BIOS struct {
	Manufacturer      string
	SMBIOSBIOSVersion string
	ReleaseDate       string
	SerialNumber      string
}

type Win32_OperatingSystem struct {
	Caption          string
	Version          string
	BuildNumber      string
	OSArchitecture   string
	InstallDate      time.Time
	LastBootUpTime   time.Time
	RegisteredUser   string
	Organization     string
	SerialNumber     string
	WindowsDirectory string
	SystemDirectory  string
}

type Win32_DiskDrive struct {
	Model            string
	InterfaceType    string
	Size             uint64
	SerialNumber     string
	FirmwareRevision string
	Partitions       uint32
}

type WMICollector struct{}

package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	basewmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
	"github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type OperatingSystemInfo struct {
	BuildNumber            string `json:"build_number"`
	BuildType              string `json:"build_type"`
	Caption                string `json:"os_caption"`
	CountryCode            string `json:"country_code"`
	CurrentTimeZone        int16  `json:"current_time_zone"`
	InstallDate            string `json:"install_date"`
	Locale                 string `json:"locale"`
	FreePhysicalMemory     uint64 `json:"free_physical_memory_kb"`
	LastBootUpTime         string `json:"last_boot_up_time"`
	LocalDateTime          string `json:"local_date_time"`
	Manufacturer           string `json:"os_manufacturer"`
	NumberOfUsers          uint32 `json:"number_of_users"`
	Organization           string `json:"organization"`
	OperatingSystemSKU     uint32 `json:"operating_system_sku"`
	OSArchitecture         string `json:"os_architecture"`
	OSLanguage             uint32 `json:"os_language"`
	OSType                 uint16 `json:"os_type"`
	RegisteredUser         string `json:"registered_user"`
	SerialNumber           string `json:"serial_number"`
	SuiteMask              uint32 `json:"suite_mask"`
	TotalVisibleMemorySize uint64 `json:"total_visible_memory_size_kb"`
	Version                string `json:"version"`
}

type ComputerSystemInfo struct {
	BootupState         string `json:"bootup_state"`
	Caption             string `json:"pc_caption"`
	ChassisBootupState  uint16 `json:"chassis_bootup_state"`
	ChassisSKUNumber    string `json:"chassis_sku_number"`
	HypervisorPresent   bool   `json:"hypervisor_present"`
	Manufacturer        string `json:"pc_manufacturer"`
	Model               string `json:"model"`
	PCSystemType        uint16 `json:"pc_system_type"`
	PCSystemTypeEx      uint16 `json:"pc_system_type_ex"`
	PowerState          uint16 `json:"power_state"`
	SystemFamily        string `json:"system_family"`
	SystemSKUNumber     string `json:"system_sku_number"`
	SystemType          string `json:"system_type"`
	TotalPhysicalMemory uint64 `json:"total_physical_memory"`
}

type OperatingSystem struct {
	*cimv2.Win32_OperatingSystem
}

type ComputerSystem struct {
	*cimv2.Win32_ComputerSystem
}

type SystemInfo struct {
	OperatingSystem
	ComputerSystem
}

/*
func operatingSystemEx1(baseinstance *basewmi.WmiInstance) (*OperatingSystem, error) {
	wmivm, err := cimv2.NewWin32_OperatingSystemEx1(baseinstance)
	if err != nil {
		return nil, err
	}

	return &OperatingSystem{wmivm}, nil
}

func getOperatingSystemInfo(whost *host.WmiHost) (OperatingSystemInfo, error) {
	queryBuilder := wmi.NewWMIQueryBuilder("Win32_OperatingSystem").
		AddSelectFields("BuildNumber", "BuildType", "Caption", "CountryCode",
			"CurrentTimeZone", "InstallDate", "Locale", "FreePhysicalMemory",
			"LastBootUpTime", "LocalDateTime", "Manufacturer", "NumberOfUsers",
			"Organization", "OperatingSystemSKU", "OSArchitecture", "OSLanguage",
			"OSType", "RegisteredUser", "SerialNumber", "SuiteMask",
			"TotalVisibleMemorySize", "Version")

	wmiHandler := wmi.NewWMIHandler(whost).QueryBuilder(queryBuilder)

	instances, err := wmiHandler.QueryInstances()
	if err != nil {
		return OperatingSystemInfo{}, err
	}
	defer instances.Close()

	osInfo := OperatingSystemInfo{}

	for _, instance := range instances {
		os, err := operatingSystemEx1(instance)
		if err != nil {
			return OperatingSystemInfo{}, err
		}

		err = wmi.NewWMIPropertyBuilder(os, &osInfo).
			GetInstanceProperty("BuildNumber").
			GetInstanceProperty("BuildType").
			GetInstanceProperty("Caption").
			GetInstanceProperty("CountryCode").
			GetInstanceProperty("CurrentTimeZone").
			GetInstanceProperty("InstallDate").
			GetInstanceProperty("Locale").
			GetInstanceProperty("FreePhysicalMemory").
			GetInstanceProperty("LastBootUpTime").
			GetInstanceProperty("LocalDateTime").
			GetInstanceProperty("Manufacturer").
			GetInstanceProperty("NumberOfUsers").
			GetInstanceProperty("Organization").
			GetInstanceProperty("OperatingSystemSKU").
			GetInstanceProperty("OSArchitecture").
			GetInstanceProperty("OSLanguage").
			GetInstanceProperty("OSType").
			GetInstanceProperty("RegisteredUser").
			GetInstanceProperty("SerialNumber").
			GetInstanceProperty("SuiteMask").
			GetInstanceProperty("TotalVisibleMemorySize").
			GetInstanceProperty("Version").
			Extract()

		if err != nil {
			return OperatingSystemInfo{}, err
		}
	}

	return osInfo, nil
}

func computerSystemEx1(baseinstance *basewmi.WmiInstance) (*ComputerSystem, error) {
	wmivm, err := cimv2.NewWin32_ComputerSystemEx1(baseinstance)
	if err != nil {
		return nil, err
	}

	return &ComputerSystem{wmivm}, nil
}

func getComputerSystemInfo(whost *host.WmiHost) (ComputerSystemInfo, error) {
	queryBuilder := wmi.NewWMIQueryBuilder("Win32_ComputerSystem").
		AddSelectFields("BootupState", "Caption", "ChassisBootupState", "ChassisSKUNumber",
			"HypervisorPresent", "Manufacturer", "Model", "PCSystemType",
			"PCSystemTypeEx", "PowerState", "SystemFamily", "SystemSKUNumber",
			"SystemType", "TotalPhysicalMemory")

	instances, err := wmi.NewWMIHandler(whost).
		QueryBuilder(queryBuilder).
		QueryInstances()

	if err != nil {
		return ComputerSystemInfo{}, err
	}
	defer instances.Close()

	csInfo := ComputerSystemInfo{}

	for _, instance := range instances {
		cs, err := computerSystemEx1(instance)
		if err != nil {
			return ComputerSystemInfo{}, err
		}

		err = wmi.NewWMIPropertyBuilder(cs, &csInfo).
			GetInstanceProperty("BootupState").
			GetInstanceProperty("Caption").
			GetInstanceProperty("ChassisBootupState").
			GetInstanceProperty("ChassisSKUNumber").
			GetInstanceProperty("HypervisorPresent").
			GetInstanceProperty("Manufacturer").
			GetInstanceProperty("Model").
			GetInstanceProperty("PCSystemType").
			GetInstanceProperty("PCSystemTypeEx").
			GetInstanceProperty("PowerState").
			GetInstanceProperty("SystemFamily").
			GetInstanceProperty("SystemSKUNumber").
			GetInstanceProperty("SystemType").
			GetInstanceProperty("TotalPhysicalMemory").
			Extract()

		if err != nil {
			return ComputerSystemInfo{}, err
		}
	}

	return csInfo, nil
}
*/

func getSystemMetric(whost *host.WmiHost) (SystemInfo, error) {
	var os OperatingSystem
	var cs ComputerSystem

	wmiService := wmi.NewWmiComponentBuilder(whost)

	err := wmiService.
		WithQuery("Win32_OperatingSystem", func(builder *wmi.WmiComponentQueryBuilder) *wmi.WmiComponentQueryBuilder {
			builder.WithSelectedFields("BuildNumber", "BuildType", "Caption", "CountryCode",
				"CurrentTimeZone", "InstallDate", "Locale", "FreePhysicalMemory",
				"LastBootUpTime", "LocalDateTime", "Manufacturer", "NumberOfUsers",
				"Organization", "OperatingSystemSKU", "OSArchitecture", "OSLanguage",
				"OSType", "RegisteredUser", "SerialNumber", "SuiteMask",
				"TotalVisibleMemorySize", "Version")

			return builder
		}).
		WithComponentInstance(func(instance *basewmi.WmiInstance) (interface{}, error) {
			wmivm, err := cimv2.NewWin32_OperatingSystemEx1(instance)
			if err != nil {
				return nil, err
			}

			return &OperatingSystem{wmivm}, nil
		}).
		WithResults(&os).
		Build()

	if err != nil {
		return SystemInfo{}, err
	}

	err = wmiService.
		WithQuery("Win32_ComputerSystem", func(builder *wmi.WmiComponentQueryBuilder) *wmi.WmiComponentQueryBuilder {
			builder.WithSelectedFields("BootupState", "Caption", "ChassisBootupState", "ChassisSKUNumber",
				"HypervisorPresent", "Manufacturer", "Model", "PCSystemType",
				"PCSystemTypeEx", "PowerState", "SystemFamily", "SystemSKUNumber",
				"SystemType", "TotalPhysicalMemory")

			return builder
		}).
		WithComponentInstance(func(instance *basewmi.WmiInstance) (interface{}, error) {
			wmivm, err := cimv2.NewWin32_ComputerSystemEx1(instance)
			if err != nil {
				return nil, err
			}

			return &ComputerSystem{wmivm}, nil
		}).
		WithResults(&cs).
		Build()

	if err != nil {
		return SystemInfo{}, err
	}

	return SystemInfo{
		os,
		cs,
	}, nil
}

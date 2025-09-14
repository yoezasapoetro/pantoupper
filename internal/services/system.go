package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type SystemInfo struct {
	OperatingSystem OperatingSystemInfo `json:"operating_system"`
	ComputerSystem  ComputerSystemInfo  `json:"computer_system"`
}

type OperatingSystemInfo struct {
	BuildNumber            string `json:"build_number"`
	BuildType              string `json:"build_type"`
	Caption                string `json:"caption"`
	CountryCode            string `json:"country_code"`
	CurrentTimeZone        int16  `json:"current_time_zone"`
	InstallDate            string `json:"install_date"`
	Locale                 string `json:"locale"`
	FreePhysicalMemory     uint64 `json:"free_physical_memory_kb"`
	LastBootUpTime         string `json:"last_boot_up_time"`
	LocalDateTime          string `json:"local_date_time"`
	Manufacturer           string `json:"manufacturer"`
	NumberOfUsers          uint32 `json:"number_of_users"`
	Organization           string `json:"organization"`
	OperatingSystemSKU     uint32 `json:"operating_system_sku"`
	OSArchitecture         string `json:"os_architecture"`
	OSLanguage             uint32 `json:"os_language"`
	OSType                 uint32 `json:"os_type"`
	RegisteredUser         string `json:"registered_user"`
	SerialNumber           string `json:"serial_number"`
	SuiteMask              uint32 `json:"suite_mask"`
	TotalVisibleMemorySize uint64 `json:"total_visible_memory_size_kb"`
	Version                string `json:"version"`
}

type ComputerSystemInfo struct {
	BootupState         string `json:"bootup_state"`
	Caption             string `json:"caption"`
	ChassisBootupState  uint16 `json:"chassis_bootup_state"`
	ChassisSKUNumber    string `json:"chassis_sku_number"`
	HypervisorPresent   bool   `json:"hypervisor_present"`
	Manufacturer        string `json:"manufacturer"`
	Model               string `json:"model"`
	PCSystemType        uint16 `json:"pc_system_type"`
	PCSystemTypeEx      uint16 `json:"pc_system_type_ex"`
	PowerState          uint16 `json:"power_state"`
	SystemFamily        string `json:"system_family"`
	SystemSKUNumber     string `json:"system_sku_number"`
	SystemType          string `json:"system_type"`
	TotalPhysicalMemory uint64 `json:"total_physical_memory"`
}

func GetSystemInfo(whost *host.WmiHost) (*SystemInfo, error) {
	osInfo, err := getOperatingSystemInfo(whost)
	if err != nil {
		return nil, err
	}

	csInfo, err := getComputerSystemInfo(whost)
	if err != nil {
		return nil, err
	}

	return &SystemInfo{
		OperatingSystem: *osInfo,
		ComputerSystem:  *csInfo,
	}, nil
}

func getOperatingSystemInfo(whost *host.WmiHost) (*OperatingSystemInfo, error) {
	queryBuilder := wmi.NewWMIQueryBuilder("Win32_OperatingSystem").
		AddSelectFields([]string{
			"BuildNumber", "BuildType", "Caption", "CountryCode",
			"CurrentTimeZone", "InstallDate", "Locale", "FreePhysicalMemory",
			"LastBootUpTime", "LocalDateTime", "Manufacturer", "NumberOfUsers",
			"Organization", "OperatingSystemSKU", "OSArchitecture", "OSLanguage",
			"OSType", "RegisteredUser", "SerialNumber", "SuiteMask",
			"TotalVisibleMemorySize", "Version",
		})

	wmiHandler := wmi.NewWMIHandler(whost).Builder(queryBuilder)

	instances, err := wmiHandler.QueryInstances()
	if err != nil {
		return nil, err
	}
	defer instances.Close()

	osInfo := &OperatingSystemInfo{}

	for _, instance := range instances {
		propertyBuilder := wmi.NewWMIPropertyBuilder(instance, osInfo).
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
			GetInstanceProperty("Version")

		properties, err := propertyBuilder.GetProperties()
		if err != nil {
			return nil, err
		}

		for _, property := range properties {
			switch property.Name {
			case "BuildNumber":
				osInfo.BuildNumber = property.Value.(string)
			case "BuildType":
				osInfo.BuildType = property.Value.(string)
			case "Caption":
				osInfo.Caption = property.Value.(string)
			case "CountryCode":
				osInfo.CountryCode = property.Value.(string)
			case "CurrentTimeZone":
				osInfo.CurrentTimeZone = property.Value.(int16)
			case "InstallDate":
				osInfo.InstallDate = property.Value.(string)
			case "Locale":
				osInfo.Locale = property.Value.(string)
			case "FreePhysicalMemory":
				osInfo.FreePhysicalMemory = property.Value.(uint64)
			case "LastBootUpTime":
				osInfo.LastBootUpTime = property.Value.(string)
			case "LocalDateTime":
				osInfo.LocalDateTime = property.Value.(string)
			case "Manufacturer":
				osInfo.Manufacturer = property.Value.(string)
			case "NumberOfUsers":
				osInfo.NumberOfUsers = property.Value.(uint32)
			case "Organization":
				osInfo.Organization = property.Value.(string)
			case "OperatingSystemSKU":
				osInfo.OperatingSystemSKU = property.Value.(uint32)
			case "OSArchitecture":
				osInfo.OSArchitecture = property.Value.(string)
			case "OSLanguage":
				osInfo.OSLanguage = property.Value.(uint32)
			case "OSType":
				osInfo.OSType = property.Value.(uint32)
			case "RegisteredUser":
				osInfo.RegisteredUser = property.Value.(string)
			case "SerialNumber":
				osInfo.SerialNumber = property.Value.(string)
			case "SuiteMask":
				osInfo.SuiteMask = property.Value.(uint32)
			case "TotalVisibleMemorySize":
				osInfo.TotalVisibleMemorySize = property.Value.(uint64)
			case "Version":
				osInfo.Version = property.Value.(string)
			}
		}
	}

	return osInfo, nil
}

func getComputerSystemInfo(whost *host.WmiHost) (*ComputerSystemInfo, error) {
	queryBuilder := wmi.NewWMIQueryBuilder("Win32_ComputerSystem").
		AddSelectFields([]string{
			"BootupState", "Caption", "ChassisBootupState", "ChassisSKUNumber",
			"HypervisorPresent", "Manufacturer", "Model", "PCSystemType",
			"PCSystemTypeEx", "PowerState", "SystemFamily", "SystemSKUNumber",
			"SystemType", "TotalPhysicalMemory",
		})

	wmiHandler := wmi.NewWMIHandler(whost).Builder(queryBuilder)

	instances, err := wmiHandler.QueryInstances()
	if err != nil {
		return nil, err
	}
	defer instances.Close()

	csInfo := &ComputerSystemInfo{}

	for _, instance := range instances {
		propertyBuilder := wmi.NewWMIPropertyBuilder(instance, csInfo).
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
			GetInstanceProperty("TotalPhysicalMemory")

		properties, err := propertyBuilder.GetProperties()
		if err != nil {
			return nil, err
		}

		for _, property := range properties {
			switch property.Name {
			case "BootupState":
				csInfo.BootupState = property.Value.(string)
			case "Caption":
				csInfo.Caption = property.Value.(string)
			case "ChassisBootupState":
				csInfo.ChassisBootupState = property.Value.(uint16)
			case "ChassisSKUNumber":
				csInfo.ChassisSKUNumber = property.Value.(string)
			case "HypervisorPresent":
				csInfo.HypervisorPresent = property.Value.(bool)
			case "Manufacturer":
				csInfo.Manufacturer = property.Value.(string)
			case "Model":
				csInfo.Model = property.Value.(string)
			case "PCSystemType":
				csInfo.PCSystemType = property.Value.(uint16)
			case "PCSystemTypeEx":
				csInfo.PCSystemTypeEx = property.Value.(uint16)
			case "PowerState":
				csInfo.PowerState = property.Value.(uint16)
			case "SystemFamily":
				csInfo.SystemFamily = property.Value.(string)
			case "SystemSKUNumber":
				csInfo.SystemSKUNumber = property.Value.(string)
			case "SystemType":
				csInfo.SystemType = property.Value.(string)
			case "TotalPhysicalMemory":
				csInfo.TotalPhysicalMemory = property.Value.(uint64)
			}
		}
	}

	return csInfo, nil
}

func getSystemInfo(whost *host.WmiHost) (*SystemInfo, error) {
	osInfo, err := getOperatingSystemInfo(whost)
	if err != nil {
		return nil, err
	}

	csInfo, err := getComputerSystemInfo(whost)
	if err != nil {
		return nil, err
	}

	return &SystemInfo{
		OperatingSystem: *osInfo,
		ComputerSystem:  *csInfo,
	}, nil
}

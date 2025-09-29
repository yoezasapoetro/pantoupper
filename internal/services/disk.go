package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	basewmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
	wmi "github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type DiskUsage struct {
	Name string `json:"name"`
	Size uint64 `json:"size"`
}

type DiskUsageInfo struct {
	Name             string `json:"name"`
	FreeMegabytes    uint32 `json:"free_megabytes"`
	PercentFreeSpace uint32 `json:"percent_free_space"`
}

type DiskInfo struct {
	Name             string `json:"name"`
	Size             uint64 `json:"size"`
	FreeMegabytes    uint32 `json:"free_megabytes"`
	PercentFreeSpace uint32 `json:"percent_free_space"`
}

type LogicalDisk struct {
	*cimv2.Win32_LogicalDisk
}

type PerfLogicalDisk struct {
	*cimv2.Win32_PerfFormattedData_PerfDisk_LogicalDisk
}

type DiskDrive struct {
	*cimv2.Win32_DiskDrive
}

type DiskPartition struct {
	*cimv2.Win32_DiskDriveToDiskPartition
}

func diskDriveEx1(baseinstance *basewmi.WmiInstance) (*DiskDrive, error) {
	wmivm, err := cimv2.NewWin32_DiskDriveEx1(baseinstance)
	if err != nil {
		return nil, err
	}

	return &DiskDrive{wmivm}, nil
}

func logicalDiskEx1(baseinstance *basewmi.WmiInstance) (*LogicalDisk, error) {
	wmivm, err := cimv2.NewWin32_LogicalDiskEx1(baseinstance)
	if err != nil {
		return nil, err
	}

	return &LogicalDisk{wmivm}, nil
}

func perfLogicalDiskEx1(baseinstance *basewmi.WmiInstance) (*PerfLogicalDisk, error) {
	wmivm, err := cimv2.NewWin32_PerfFormattedData_PerfDisk_LogicalDiskEx1(baseinstance)
	if err != nil {
		return nil, err
	}

	return &PerfLogicalDisk{wmivm}, nil
}

func getDiskUsage(whost *host.WmiHost) ([]DiskUsage, error) {
	diskQueryBuilder := wmi.NewWMIQueryBuilder("Win32_LogicalDisk").
		AddSelectFields("Name", "BlockSize", "Size")

	instances, err := wmi.NewWMIHandler(whost).
		QueryBuilder(diskQueryBuilder).
		QueryInstances()

	if err != nil {
		return nil, err
	}
	defer instances.Close()

	var diskUsages []DiskUsage
	for _, instance := range instances {
		diskUsage := DiskUsage{}
		inst, err := logicalDiskEx1(instance)
		if err != nil {
			return nil, err
		}

		err = wmi.NewWMIPropertyBuilder(inst, &diskUsage).
			GetInstanceProperty("Name").
			GetInstanceProperty("BlockSize").
			GetInstanceProperty("Size").
			Extract()

		if err != nil {
			return nil, err
		}

		diskUsages = append(diskUsages, diskUsage)
	}

	return diskUsages, nil
}

func getDiskUsageInfo(whost *host.WmiHost) ([]DiskUsageInfo, error) {
	perfQueryBuilder := wmi.NewWMIQueryBuilder("Win32_PerfFormattedData_PerfDisk_LogicalDisk").
		AddSelectFields("Name", "FreeMegabytes", "PercentFreeSpace")

	instances, err := wmi.NewWMIHandler(whost).
		QueryBuilder(perfQueryBuilder).
		QueryInstances()

	if err != nil {
		return nil, err
	}
	defer instances.Close()
	var diskUsageInfos []DiskUsageInfo

	for _, instance := range instances {
		diskInfo := DiskUsageInfo{}
		inst, err := perfLogicalDiskEx1(instance)
		if err != nil {
			return nil, err
		}

		err = wmi.NewWMIPropertyBuilder(inst, &diskInfo).
			GetInstanceProperty("Name").
			GetInstanceProperty("FreeMegabytes").
			GetInstanceProperty("PercentFreeSpace").
			Extract()

		if err != nil {
			return nil, err
		}

		diskUsageInfos = append(diskUsageInfos, diskInfo)
	}

	return diskUsageInfos, nil
}

func getDisksMetric(whost *host.WmiHost) ([]DiskInfo, error) {
	diskUsages, err := getDiskUsage(whost)
	if err != nil {
		return nil, err
	}

	diskUsageInfos, err := getDiskUsageInfo(whost)
	if err != nil {
		return nil, err
	}

	var diskInfos []DiskInfo

	diskUsageInfoMap := make(map[string]DiskUsageInfo)
	for _, diskUsageInfo := range diskUsageInfos {
		diskUsageInfoMap[diskUsageInfo.Name] = diskUsageInfo
	}

	for _, diskUsage := range diskUsages {
		if diskUsageInfo, ok := diskUsageInfoMap[diskUsage.Name]; ok {
			diskInfos = append(diskInfos, DiskInfo{
				Name:             diskUsage.Name,
				Size:             diskUsage.Size,
				FreeMegabytes:    diskUsageInfo.FreeMegabytes,
				PercentFreeSpace: diskUsageInfo.PercentFreeSpace,
			})
		}
	}

	return diskInfos, nil
}

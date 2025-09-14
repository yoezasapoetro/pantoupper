package services

import (
	"slices"

	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/server2019/root/cimv2"
	"github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type DiskUsage struct {
	Name string `json:"name"`
}

type DiskUsageInfo struct {
	DiskUsage
	FreeMegabytes    uint32 `json:"free_megabytes"`
	PercentFreeSpace uint32 `json:"percent_free_space"`
}

type LogicalDisk struct {
	*cimv2.Win32_LogicalDisk
}

func getLogicalDisks(whost *host.WmiHost) ([]*DiskUsageInfo, error) {
	// Get volume disks first to filter only actual volumes
	volumeQueryBuilder := wmi.NewWMIQueryBuilder("Win32_LogicalDisk").
		AddSelectFields([]string{"Name"})

	volumeWmiHandler := wmi.NewWMIHandler(whost).Builder(volumeQueryBuilder)

	volumeInstances, err := volumeWmiHandler.QueryInstances()
	if err != nil {
		return nil, err
	}
	defer volumeInstances.Close()

	var volumeDisks []string
	for _, instance := range volumeInstances {
		logicalDisk := &LogicalDisk{}
		propertyBuilder := wmi.NewWMIPropertyBuilder(instance, logicalDisk).
			GetInstanceProperty("Name")

		properties, err := propertyBuilder.GetProperties()
		if err != nil {
			return nil, err
		}

		for _, property := range properties {
			if property.Name == "Name" {
				volumeDisks = append(volumeDisks, property.Value.(string))
			}
		}
	}

	// Get performance data for disks
	perfQueryBuilder := wmi.NewWMIQueryBuilder("Win32_PerfFormattedData_PerfDisk_LogicalDisk").
		AddSelectFields([]string{"Name", "FreeMegabytes", "PercentFreeSpace"})

	perfWmiHandler := wmi.NewWMIHandler(whost).Builder(perfQueryBuilder)

	perfInstances, err := perfWmiHandler.QueryInstances()
	if err != nil {
		return nil, err
	}
	defer perfInstances.Close()

	var disks []*DiskUsageInfo
	for _, instance := range perfInstances {
		diskInfo := &DiskUsageInfo{}
		propertyBuilder := wmi.NewWMIPropertyBuilder(instance, diskInfo).
			GetInstanceProperty("Name").
			GetInstanceProperty("FreeMegabytes").
			GetInstanceProperty("PercentFreeSpace")

		properties, err := propertyBuilder.GetProperties()
		if err != nil {
			return nil, err
		}

		for _, property := range properties {
			switch property.Name {
			case "Name":
				diskInfo.Name = property.Value.(string)
			case "FreeMegabytes":
				diskInfo.FreeMegabytes = property.Value.(uint32)
			case "PercentFreeSpace":
				diskInfo.PercentFreeSpace = property.Value.(uint32)
			}
		}

		// Only include disks that are actual volumes
		if slices.Contains(volumeDisks, diskInfo.Name) {
			disks = append(disks, diskInfo)
		}
	}

	return disks, nil
}

package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/server2019/root/cimv2"
	"github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type MemoryInfo struct {
	Total     uint64 `json:"total"`
	Available uint64 `json:"available"`
	Free      uint64 `json:"free"`
}

type PerfMemory struct {
	*cimv2.Win32_PerfFormattedData_PerfOS_Memory
}

func getMemory(whost *host.WmiHost) (*MemoryInfo, error) {
	queryBuilder := wmi.NewWMIQueryBuilder("Win32_PerfFormattedData_PerfOS_Memory").
		AddSelectFields([]string{"CommittedBytes", "AvailableBytes", "FreeAndZeroPageListBytes"})

	wmiHandler := wmi.NewWMIHandler(whost).Builder(queryBuilder)

	instances, err := wmiHandler.QueryInstances()
	if err != nil {
		return nil, err
	}

	defer instances.Close()

	memoryInfo := &MemoryInfo{}

	for _, instance := range instances {
		memory := &PerfMemory{}
		propertyBuilder := wmi.NewWMIPropertyBuilder(instance, memory).
			GetInstanceProperty("CommittedBytes").
			GetInstanceProperty("AvailableBytes").
			GetInstanceProperty("FreeAndZeroPageListBytes")

		properties, err := propertyBuilder.GetProperties()
		if err != nil {
			return nil, err
		}

		for _, property := range properties {
			switch property.Name {
			case "CommittedBytes":
				comittedBytes := property.Value
				memoryInfo.Total = comittedBytes.(uint64) * 1024
			case "AvailableBytes":
				availableBytes := property.Value
				memoryInfo.Available = availableBytes.(uint64) * 1024
			case "FreeAndZeroPageListBytes":
				freeAndZeroPageListBytes := property.Value
				memoryInfo.Free = freeAndZeroPageListBytes.(uint64) * 1024
			}
		}
	}

	return memoryInfo, nil
}

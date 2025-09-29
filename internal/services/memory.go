package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	basewmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
	"github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type MemoryInfo struct {
	CommittedBytes           uint64 `json:"total"`
	AvailableBytes           uint64 `json:"available"`
	FreeAndZeroPageListBytes uint64 `json:"free"`
}

type PerfMemory struct {
	*cimv2.Win32_PerfFormattedData_PerfOS_Memory
}

func memoryEx1(baseinstance *basewmi.WmiInstance) (*PerfMemory, error) {
	inst, err := cimv2.NewWin32_PerfFormattedData_PerfOS_MemoryEx1(baseinstance)
	if err != nil {
		return nil, err
	}

	return &PerfMemory{inst}, nil
}

func getMemoryMetric(whost *host.WmiHost) (MemoryInfo, error) {
	queryBuilder := wmi.NewWMIQueryBuilder("Win32_PerfFormattedData_PerfOS_Memory").
		AddSelectFields("CommittedBytes", "AvailableBytes", "FreeAndZeroPageListBytes")

	instances, err := wmi.NewWMIHandler(whost).
		QueryBuilder(queryBuilder).
		QueryInstances()

	if err != nil {
		return MemoryInfo{}, err
	}

	defer instances.Close()

	memoryInfo := MemoryInfo{}

	for _, instance := range instances {
		inst, err := memoryEx1(instance)
		if err != nil {
			return MemoryInfo{}, err
		}

		err = wmi.NewWMIPropertyBuilder(inst, &memoryInfo).
			GetInstanceProperty("CommittedBytes").
			GetInstanceProperty("AvailableBytes").
			GetInstanceProperty("FreeAndZeroPageListBytes").
			Extract()

		if err != nil {
			return MemoryInfo{}, err
		}
	}

	return memoryInfo, nil
}

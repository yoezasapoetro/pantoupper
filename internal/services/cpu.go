package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/pkg/base/query"
	"github.com/microsoft/wmi/server2019/root/cimv2"
	wmi "github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type ProcessorInfo struct {
	LoadPercentage uint64 `json:"load_percentage"`
}

type Processor struct {
	*cimv2.Win32_PerfFormattedData_PerfOS_Processor
}

func getProcessors(whost *host.WmiHost) (processorPercentage uint64, err error) {
	builder := wmi.NewWMIQueryBuilder("Win32_PerfFormattedData_PerfOS_Processor").
		AddFilterWithComparer("Name", "_Total", query.Like).
		AddSelectFields(wmi.WMIQuerySelectFields{"PercentProcessorTime"})

	wmiHandler := wmi.NewWMIHandler(whost).Builder(builder)

	instances, err := wmiHandler.QueryInstances()
	if err != nil {
		return 0, err
	}

	defer instances.Close()

	processorPercentage = 0
	var propertyBuilder *wmi.WMIPropertyBuilder

	for _, tmp := range instances {
		processor := &Processor{}

		propertyBuilder = wmi.NewWMIPropertyBuilder(tmp, processor).
			GetInstanceProperty("PercentProcessorTime")

		properties, err := propertyBuilder.GetProperties()
		if err != nil {
			return 0, err
		}

		for _, property := range properties {
			if property.Name == "PercentProcessorTime" {
				val := property.Value
				processorPercentage += val.(uint64)
			}
		}
	}

	return processorPercentage, nil
}

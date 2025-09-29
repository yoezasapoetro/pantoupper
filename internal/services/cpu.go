package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	basewmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
	"github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type PerfProcessor struct {
	PercentProcessorTime uint64 `json:"percent_processor_time"`
}

type Processor struct {
	Architecture              uint16 `json:"architecture"`
	CurrentVoltage            uint16 `json:"current_voltage"`
	LoadPercentage            uint16 `json:"load_percentage"`
	Name                      string `json:"name"`
	Manufacturer              string `json:"manufacturer"`
	NumberOfCores             uint32 `json:"number_of_cores"`
	NumberOfLogicalProcessors uint32 `json:"number_of_logical_processors"`
	ProcessorType             uint16 `json:"processor_type"`
	ThreadCount               uint32 `json:"thread_count"`
}

type ProcessorInfo struct {
	Processor
	PerfProcessor
}

type WmiProcessor struct {
	*cimv2.Win32_Processor
}

type WmiPerfProcessor struct {
	*cimv2.Win32_PerfFormattedData_PerfOS_Processor
}

/*
func getPerfProcessor(whost *host.WmiHost) (*ProcessorPerf, error) {
	builder := wmi.NewWMIQueryBuilder("Win32_PerfFormattedData_PerfOS_Processor").
		AddFilter("Name", "_Total").
		AddSelectFields("PercentProcessorTime")

	instances, err := wmi.NewWMIHandler(whost).
		QueryBuilder(builder).
		QueryInstances()

	if err != nil {
		return nil, err
	}

	defer instances.Close()

	processor := ProcessorPerf{}

	for _, tmp := range instances {
		inst, err := perfProcessorEx1(tmp)
		if err != nil {
			return nil, err
		}

		err = wmi.NewWMIPropertyBuilder(inst, &processor).
			GetInstanceProperty("PercentProcessorTime").
			Extract()

		if err != nil {
			return nil, err
		}
	}

	return &processor, nil
}

func getProcessor(whost *host.WmiHost) (*ProcessorBasic, error) {
	builder := wmi.NewWMIQueryBuilder("Win32_Processor").
		AddSelectFields("Architecture", "CurrentVoltage", "LoadPercentage", "Name", "Manufacturer", "NumberOfCores",
			"NumberOfLogicalProcessors", "ProcessorType", "ThreadCount")

	instances, err := wmi.NewWMIHandler(whost).
		QueryBuilder(builder).
		QueryInstances()

	if err != nil {
		return nil, err
	}

	defer instances.Close()

	processor := ProcessorBasic{}

	for _, instance := range instances {
		inst, err := processorEx1(instance)
		if err != nil {
			return nil, err
		}

		err = wmi.NewWMIPropertyBuilder(inst, &processor).
			GetInstanceProperty("Architecture").
			GetInstanceProperty("CurrentVoltage").
			GetInstanceProperty("LoadPercentage").
			GetInstanceProperty("Name").
			GetInstanceProperty("Manufacturer").
			GetInstanceProperty("NumberOfCores").
			GetInstanceProperty("NumberOfLogicalProcessors").
			GetInstanceProperty("ProcessorType").
			GetInstanceProperty("ThreadCount").
			Extract()

		if err != nil {
			return nil, err
		}
	}

	return &processor, nil
}

func getProcessorData(whost *host.WmiHost) (ProcessorBasicInfo, error) {
	perf, err := getPerfProcessor(whost)
	if err != nil {
		return ProcessorBasicInfo{}, err
	}

	basic, err := getProcessor(whost)
	if err != nil {
		return ProcessorBasicInfo{}, err
	}

	return ProcessorBasicInfo{
		Basic: basic,
		Perf:  perf,
	}, nil
}
*/

func getProcessorMetric(whost *host.WmiHost) (ProcessorInfo, error) {

	wmiService := wmi.NewWmiComponentBuilder(whost)

	var processor Processor
	var perfProcessor PerfProcessor

	err := wmiService.
		WithQuery("Win32_Processor", func(builder *wmi.WmiComponentQueryBuilder) *wmi.WmiComponentQueryBuilder {
			builder.WithSelectedFields("Architecture", "CurrentVoltage", "LoadPercentage", "Name", "Manufacturer", "NumberOfCores",
				"NumberOfLogicalProcessors", "ProcessorType", "ThreadCount")

			return builder
		}).
		WithComponentInstance(func(instance *basewmi.WmiInstance) (interface{}, error) {
			wmivm, err := cimv2.NewWin32_ProcessorEx1(instance)
			if err != nil {
				return nil, err
			}

			return &WmiProcessor{wmivm}, nil
		}).
		WithResults(&processor).
		Build()

	if err != nil {
		return ProcessorInfo{}, err
	}

	err = wmiService.
		WithQuery("Win32_PerfFormattedData_PerfOS_Processor", func(builder *wmi.WmiComponentQueryBuilder) *wmi.WmiComponentQueryBuilder {
			builder.WithFilter("Name", "_Total")
			builder.WithSelectedFields("PercentProcessorTime")

			return builder
		}).
		WithComponentInstance(func(instance *basewmi.WmiInstance) (interface{}, error) {
			wmivm, err := cimv2.NewWin32_PerfFormattedData_PerfOS_ProcessorEx1(instance)
			if err != nil {
				return nil, err
			}

			return &WmiPerfProcessor{wmivm}, nil
		}).
		WithResults(&perfProcessor).
		Build()

	if err != nil {
		return ProcessorInfo{}, err
	}

	return ProcessorInfo{
		processor,
		perfProcessor,
	}, nil
}

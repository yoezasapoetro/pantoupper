package services

import (
	"strconv"

	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/pkg/base/query"
	wmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
)

type ProcessorUnit struct {
	LoadPercentage uint64
}

func createProcessorUnit() *ProcessorUnit {
	return &ProcessorUnit{}
}

func (p *ProcessorUnit) SetLoadPercentage(loadPercentage uint64) {
	p.LoadPercentage = loadPercentage
}

type Processor struct {
	*cimv2.Win32_PerfFormattedData_PerfOS_Processor
}

func createProcessor(instance *wmi.WmiInstance) (*Processor, error) {
	wmivm, err := cimv2.NewWin32_PerfFormattedData_PerfOS_ProcessorEx1(instance)
	if err != nil {
		return nil, err
	}
	return &Processor{wmivm}, nil
}

type ProcessorExtraction struct {
	instance  *Processor
	errorBag  []error
	processor *ProcessorUnit
}

func makeProcExtraction(instance *wmi.WmiInstance) *ProcessorExtraction {
	procInstance, err := createProcessor(instance)
	_instance := &ProcessorExtraction{
		instance:  procInstance,
		errorBag:  []error{},
		processor: createProcessorUnit(),
	}

	if err != nil {
		_instance.errorBag = append(_instance.errorBag, err)
	}

	return _instance
}

func (p *ProcessorExtraction) GetLoadPercentage() *ProcessorExtraction {
	loadPercentageVar, err := p.instance.GetProperty("PercentProcessorTime")

	if err != nil {
		p.errorBag = append(p.errorBag, err)
	} else {
		loadPercentage, err := strconv.ParseUint(loadPercentageVar.(string), 10, 64)

		if err != nil {
			p.processor.SetLoadPercentage(0)
		} else {
			p.processor.SetLoadPercentage(loadPercentage)
		}
	}

	return p
}

func (p *ProcessorExtraction) Extract() (*ProcessorUnit, error) {
	for _, err := range p.errorBag {
		return nil, err
	}

	return p.processor, nil
}

func GetProcessor(whost *host.WmiHost) (processorPercentage uint64, err error) {
	selectList := []string{"PercentProcessorTime"}
	q := query.NewWmiQueryWithSelectList("Win32_PerfFormattedData_PerfOS_Processor", selectList)
	q.AddFilterWithComparer("Name", "_Total", query.Like)

	procInstances, err := instanceHandler(whost, q)
	if err != nil {
		return 0, err
	}

	defer procInstances.Close()

	processorPercentage = 0

	for _, tmp := range procInstances {
		procs, err := makeProcExtraction(tmp).
			GetLoadPercentage().
			Extract()

		if err != nil {
			return 0, err
		}

		processorPercentage += procs.LoadPercentage
	}

	return processorPercentage, nil
}

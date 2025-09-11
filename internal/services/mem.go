package services

import (
	"strconv"

	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/pkg/base/query"
	wmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
)

type Memory struct {
	Total     uint64
	Available uint64
	Free      uint64
}

func createMemory() *Memory {
	return &Memory{}
}

func (m *Memory) SetTotal(total uint64) {
	m.Total = total
}

func (m *Memory) SetAvailable(available uint64) {
	m.Available = available
}

func (m *Memory) SetFree(free uint64) {
	m.Free = free
}

type PerfMemory struct {
	*cimv2.Win32_PerfFormattedData_PerfOS_Memory
}

func createPerfMemory(instance *wmi.WmiInstance) (*PerfMemory, error) {
	wmivm, err := cimv2.NewWin32_PerfFormattedData_PerfOS_MemoryEx1(instance)
	if err != nil {
		return nil, err
	}
	return &PerfMemory{wmivm}, nil
}

type PerfMemoryExtraction struct {
	instance *PerfMemory
	errorBag []error
	memory   *Memory
}

func makePerfMemoryExtraction(instance *wmi.WmiInstance) *PerfMemoryExtraction {
	memInstance, err := createPerfMemory(instance)
	_instance := &PerfMemoryExtraction{
		instance: memInstance,
		errorBag: make([]error, 0),
		memory:   createMemory(),
	}

	if err != nil {
		_instance.errorBag = append(_instance.errorBag, err)
	}

	return _instance
}

func (p *PerfMemoryExtraction) GetTotal() *PerfMemoryExtraction {
	committedVar, err := p.instance.GetProperty("CommittedBytes")
	if err != nil {
		p.errorBag = append(p.errorBag, err)
	} else {
		committed, err := strconv.ParseUint(committedVar.(string), 10, 64)
		if err != nil {
			p.errorBag = append(p.errorBag, err)
		}

		p.memory.SetTotal(committed)
	}

	return p
}

func (p *PerfMemoryExtraction) GetAvailable() *PerfMemoryExtraction {
	availableVar, err := p.instance.GetProperty("AvailableBytes")
	if err != nil {
		p.errorBag = append(p.errorBag, err)
	} else {
		available, err := strconv.ParseUint(availableVar.(string), 10, 64)
		if err != nil {
			p.errorBag = append(p.errorBag, err)
		}

		p.memory.SetAvailable(available)
	}

	return p
}

func (p *PerfMemoryExtraction) GetFree() *PerfMemoryExtraction {
	freeVar, err := p.instance.GetProperty("FreeAndZeroPageListBytes")
	if err != nil {
		p.errorBag = append(p.errorBag, err)
	} else {
		free, err := strconv.ParseUint(freeVar.(string), 10, 64)
		if err != nil {
			p.errorBag = append(p.errorBag, err)
		}

		p.memory.SetFree(free)
	}

	return p
}

func (p *PerfMemoryExtraction) Extract() (*Memory, error) {
	for _, err := range p.errorBag {
		return nil, err
	}

	return p.memory, nil
}

func GetMemory(whost *host.WmiHost) (*Memory, error) {
	q := query.NewWmiQuery("Win32_PerfFormattedData_PerfOS_Memory")
	memInstances, err := instanceHandler(whost, q)

	if err != nil {
		return nil, err
	}

	var memory *Memory
	for _, instance := range memInstances {
		mem, err := makePerfMemoryExtraction(instance).
			GetTotal().
			GetAvailable().
			GetFree().
			Extract()

		if err != nil {
			return nil, err
		}

		memory = mem
	}

	return memory, nil
}

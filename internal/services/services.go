package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
)

type MetricService interface {
	GetBasicInfo() (BasicInfo, error)
	GetDetailInfo() (DetailInfo, error)
}

type metrics struct {
	whost *host.WmiHost
}

type BasicInfo struct {
	UserInfo   UserInfo   `json:"user_info"`
	SystemInfo SystemInfo `json:"system_info"`
}

type DetailInfo struct {
	MemoryInfo    MemoryInfo    `json:"memory_info"`
	DisksInfo     []DiskInfo    `json:"disks_info"`
	ProcessorInfo ProcessorInfo `json:"processor_info"`
}

func New(whost *host.WmiHost) *metrics {
	return &metrics{whost: whost}
}

func (m *metrics) getMemory() (MemoryInfo, error) {
	return getMemoryMetric(m.whost)
}

func (m *metrics) getDisks() ([]DiskInfo, error) {
	return getDisksMetric(m.whost)
}

func (m *metrics) getProcessor() (ProcessorInfo, error) {
	return getProcessorMetric(m.whost)
}

func (m *metrics) getUserInfo() (UserInfo, error) {
	return getUserMetric(m.whost)
}

func (m *metrics) getSystemMetric() (SystemInfo, error) {
	return getSystemMetric(m.whost)
}

func (m *metrics) GetBasicInfo() (BasicInfo, error) {
	user, err := m.getUserInfo()
	if err != nil {
		return BasicInfo{}, err
	}

	sys, err := m.getSystemMetric()
	if err != nil {
		return BasicInfo{}, err
	}

	return BasicInfo{
		UserInfo:   user,
		SystemInfo: sys,
	}, nil
}

func (m *metrics) GetDetailInfo() (DetailInfo, error) {
	memory, err := m.getMemory()
	if err != nil {
		return DetailInfo{}, err
	}

	disks, err := m.getDisks()
	if err != nil {
		return DetailInfo{}, err
	}

	processor, err := m.getProcessor()
	if err != nil {
		return DetailInfo{}, err
	}

	return DetailInfo{
		MemoryInfo:    memory,
		DisksInfo:     disks,
		ProcessorInfo: processor,
	}, nil
}

// func (m *metrics) GetProcesses() ([]*ProcessInfo, error) {
// 	return GetProcesses(m.whost)
// }

// func (m *metrics) GetNetworks() {
// 	// Implementation for getting networks
// }

package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
)

type MetricService interface {
	getMemories() (*MemoryInfo, error)
	getDisks() ([]*DiskUsageInfo, error)
	getProcessors() (uint64, error)
	getSystems() (*SystemInfo, error)
	getUserInfo() (*UserInfo, error)
	GetBasicInfo() (*BasicInfo, error)
	GetDetailInfo() (*DetailInfo, error)
}

type metrics struct {
	whost *host.WmiHost
}

type BasicInfo struct {
	UserInfo   *UserInfo   `json:"user_info"`
	SystemInfo *SystemInfo `json:"system_info"`
}

type DetailInfo struct {
	MemoryInfo    *MemoryInfo      `json:"memory_info"`
	DiskUsageInfo []*DiskUsageInfo `json:"disk_usage_info"`
	Processors    uint64           `json:"processors"`
}

func New(whost *host.WmiHost) *metrics {
	return &metrics{whost: whost}
}

func (m *metrics) getMemories() (*MemoryInfo, error) {
	return getMemory(m.whost)
}

func (m *metrics) getDisks() ([]*DiskUsageInfo, error) {
	return getLogicalDisks(m.whost)
}

func (m *metrics) getProcessors() (uint64, error) {
	return getProcessors(m.whost)
}

func (m *metrics) getUserInfo() (*UserInfo, error) {
	return getUserInfo(m.whost)
}

func (m *metrics) getSystems() (*SystemInfo, error) {
	return getSystemInfo(m.whost)
}

func (m *metrics) GetBasicInfo() (*BasicInfo, error) {
	user, err := m.getUserInfo()
	if err != nil {
		return nil, err
	}

	sys, err := m.getSystems()
	if err != nil {
		return nil, err
	}

	return &BasicInfo{
		UserInfo:   user,
		SystemInfo: sys,
	}, nil
}

func (m *metrics) GetDetailInfo() (*DetailInfo, error) {
	memory, err := m.getMemories()
	if err != nil {
		return nil, err
	}

	disks, err := m.getDisks()
	if err != nil {
		return nil, err
	}

	processors, err := m.getProcessors()
	if err != nil {
		return nil, err
	}

	return &DetailInfo{
		MemoryInfo:    memory,
		DiskUsageInfo: disks,
		Processors:    processors,
	}, nil
}

// func (m *metrics) GetProcesses() ([]*ProcessInfo, error) {
// 	return GetProcesses(m.whost)
// }

// func (m *metrics) GetNetworks() {
// 	// Implementation for getting networks
// }

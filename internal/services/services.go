package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	"go.uber.org/zap"
)

type MetricService interface {
	getMemories()
	getDisks()
	getProcessors()
	getSystems()
	getUserInfo()
	GetBasicInfo()
	GetDetailInfo()
}

type metrics struct {
	whost  *host.WmiHost
	logger *zap.Logger
}

type BasicInfo struct {
	UserInfo   *UserInfo
	SystemInfo *SystemInfo
}

type DetailInfo struct {
	MemoryInfo    *MemoryInfo
	DiskUsageInfo []*DiskUsageInfo
	Processors    uint64
}

func New(whost *host.WmiHost, logger *zap.Logger) *metrics {
	return &metrics{whost: whost, logger: logger}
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

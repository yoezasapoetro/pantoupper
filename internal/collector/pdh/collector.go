package pdh

import (
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
	"github.com/yoezasapoetro/pantoupper-engine/pkg/api"
)

func NewRealtimeCollector() (*Collector, error) {
	return &Collector{}, nil
}

func (c *Collector) CollectCPU() (*api.CPUStats, error) {
	stats := &api.CPUStats{}

	totalPercent, err := cpu.Percent(time.Second, false)
	if err == nil && len(totalPercent) > 0 {
		stats.TotalUsagePercent = totalPercent[0]
	}

	perCore, err := cpu.Percent(time.Second, true)
	if err == nil {
		stats.PerCoreUsage = perCore
	}

	return stats, nil
}

func (c *Collector) CollectMemory() (*api.MemoryStats, error) {
	stats := &api.MemoryStats{}

	memInfo, err := mem.VirtualMemory()
	if err != nil {
		return stats, err
	}

	stats.AvailableMBytes = float64(memInfo.Available) / 1024 / 1024
	stats.UsedPercent = memInfo.UsedPercent
	stats.PagesPerSec = 0

	return stats, nil
}

func (c *Collector) CollectDisk() ([]api.DiskStats, error) {
	var stats []api.DiskStats

	ioCounters, err := disk.IOCounters()
	if err != nil {
		return stats, err
	}

	for _, counter := range ioCounters {
		stats = append(stats, api.DiskStats{
			Name:          counter.Name,
			PercentTime:   0,
			ReadBytesSec:  float64(counter.ReadBytes),
			WriteBytesSec: float64(counter.WriteBytes),
		})
	}

	return stats, nil
}

func (c *Collector) CollectNetwork() (*api.NetworkStats, error) {
	stats := &api.NetworkStats{}

	ioCounters, err := net.IOCounters(true)
	if err != nil {
		return stats, err
	}

	var totalPackets float64
	for _, counter := range ioCounters {
		totalPackets += float64(counter.PacketsSent + counter.PacketsRecv)
		stats.Interfaces = append(stats.Interfaces, api.NetworkInterface{
			Name:         counter.Name,
			PacketsSec:   float64(counter.PacketsSent + counter.PacketsRecv),
			BytesSentSec: float64(counter.BytesSent),
			BytesRecvSec: float64(counter.BytesRecv),
		})
	}
	stats.TotalPacketsSec = totalPackets

	return stats, nil
}

func (c *Collector) CollectProcesses() ([]api.ProcessStats, error) {
	var stats []api.ProcessStats

	procs, err := process.Processes()
	if err != nil {
		return stats, err
	}

	for _, p := range procs {
		cpuPercent, err := p.CPUPercent()
		if err != nil {
			continue
		}

		memInfo, err := p.MemoryInfo()
		if err != nil {
			continue
		}

		name, err := p.Name()
		if err != nil {
			continue
		}

		if cpuPercent < 1.0 && memInfo.RSS < 50*1024*1024 {
			continue
		}

		stats = append(stats, api.ProcessStats{
			Name:           name,
			Pid:            uint32(p.Pid),
			CPUPercent:     cpuPercent,
			WorkingSet:     memInfo.RSS,
			DiskIOBytesSec: 0,
		})
	}

	return stats, nil
}

func (c *Collector) SetTotalMemory(total uint64) {
	c.totalMemory = total
}

func (c *Collector) Close() {
}

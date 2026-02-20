package pdh

import "github.com/yoezasapoetro/pantoupper-engine/pkg/api"

type RealtimeCollector interface {
	CollectCPU() (*api.CPUStats, error)
	CollectMemory() (*api.MemoryStats, error)
	CollectDisk() ([]api.DiskStats, error)
	CollectNetwork() (*api.NetworkStats, error)
	CollectProcesses() ([]api.ProcessStats, error)
	SetTotalMemory(total uint64)
	Close()
}

type Collector struct {
	totalMemory uint64
}

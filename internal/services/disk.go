package services

import (
	"slices"

	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/pkg/base/query"
	wmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
)

type DiskUsage struct {
	Name             string
	FreeMegabytes    uint32
	PercentFreeSpace uint32
}

func createDiskUsage() *DiskUsage {
	return &DiskUsage{}
}

func (d *DiskUsage) SetFreeMegabytes(freeMegabytes uint32) {
	d.FreeMegabytes = freeMegabytes
}

func (d *DiskUsage) SetPercentFreeSpace(percentFreeSpace uint32) {
	d.PercentFreeSpace = percentFreeSpace
}

func (d *DiskUsage) SetName(name string) {
	d.Name = name
}

type PerfLogicalDisk struct {
	*cimv2.Win32_PerfFormattedData_PerfDisk_LogicalDisk
}

type LogicalDisk struct {
	*cimv2.Win32_LogicalDisk
}

func createPerfLogicalDisk(instance *wmi.WmiInstance) (*PerfLogicalDisk, error) {
	wmivm, err := cimv2.NewWin32_PerfFormattedData_PerfDisk_LogicalDiskEx1(instance)
	if err != nil {
		return nil, err
	}
	return &PerfLogicalDisk{wmivm}, nil
}

func createLogicalDisk(instance *wmi.WmiInstance) (*LogicalDisk, error) {
	wmivm, err := cimv2.NewWin32_LogicalDiskEx1(instance)
	if err != nil {
		return nil, err
	}
	return &LogicalDisk{wmivm}, nil
}

type PerfLogicalDiskExtraction struct {
	instance *PerfLogicalDisk
	errorBag []error
	disk     *DiskUsage
}

func makePerfLogicalDiskExtraction(instance *wmi.WmiInstance) *PerfLogicalDiskExtraction {
	diskInstance, err := createPerfLogicalDisk(instance)
	_instance := &PerfLogicalDiskExtraction{
		instance: diskInstance,
		errorBag: make([]error, 0),
		disk:     createDiskUsage(),
	}

	if err != nil {
		_instance.errorBag = append(_instance.errorBag, err)
	}
	return _instance
}

func (l *PerfLogicalDiskExtraction) GetName() *PerfLogicalDiskExtraction {
	name, err := l.instance.GetPropertyName()
	if err != nil {
		l.errorBag = append(l.errorBag, err)
	} else {
		l.disk.SetName(name)
	}

	return l
}

func (l *PerfLogicalDiskExtraction) GetFreeMegabytes() *PerfLogicalDiskExtraction {
	freeMegabytesVar, err := l.instance.GetProperty("FreeMegabytes")
	if err != nil {
		l.errorBag = append(l.errorBag, err)
	} else {
		freeMegabytes := freeMegabytesVar.(int32)

		l.disk.SetFreeMegabytes(uint32(freeMegabytes))
	}

	return l
}

func (l *PerfLogicalDiskExtraction) GetPercentFreeSpace() *PerfLogicalDiskExtraction {
	percentFreeSpaceVar, err := l.instance.GetProperty("PercentFreeSpace")
	if err != nil {
		l.errorBag = append(l.errorBag, err)
	} else {
		percentFreeSpace := percentFreeSpaceVar.(int32)

		l.disk.SetPercentFreeSpace(uint32(percentFreeSpace))
	}

	return l
}

func (l *PerfLogicalDiskExtraction) Extract() (*DiskUsage, error) {
	for _, err := range l.errorBag {
		return nil, err
	}

	return l.disk, nil
}

func getVolumeDisk(whost *host.WmiHost) ([]string, error) {
	q := query.NewWmiQuery("Win32_LogicalDisk")

	diskInstances, err := instanceHandler(whost, q)
	if err != nil {
		return nil, err
	}

	defer diskInstances.Close()

	var volumeDisks []string

	for _, tmp := range diskInstances {
		diskInstance, err := createLogicalDisk(tmp)
		if err != nil {
			return nil, err
		}

		volumeDisk, err := diskInstance.GetPropertyName()
		if err != nil {
			return nil, err
		}

		volumeDisks = append(volumeDisks, volumeDisk)
	}

	return volumeDisks, nil
}

func GetLogicalDisks(whost *host.WmiHost) (disks []*DiskUsage, err error) {
	volumeDisks, err := getVolumeDisk(whost)
	if err != nil {
		return nil, err
	}

	q := query.NewWmiQuery("Win32_PerfFormattedData_PerfDisk_LogicalDisk")

	diskInstances, err := instanceHandler(whost, q)
	if err != nil {
		return nil, err
	}

	defer diskInstances.Close()

	for _, tmp := range diskInstances {
		disk, err := makePerfLogicalDiskExtraction(tmp).
			GetName().
			GetFreeMegabytes().
			GetPercentFreeSpace().
			Extract()

		if err != nil {
			return nil, err
		}

		if ok := slices.Contains(volumeDisks, disk.Name); ok {
			disks = append(disks, disk)
		}
	}

	return disks, nil
}

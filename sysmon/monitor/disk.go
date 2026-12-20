package monitor

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

type DiskMount struct {
	Device      string
	MountPoint  string
	FSType      string
	TotalGB     float64
	UsedGB      float64
	FreeGB      float64
	UsedPercent float64
}

type DiskIO struct {
	ReadBytesPerSec  uint64
	WriteBytesPerSec uint64
}

type DiskTracker struct {
	prevReadSectors  uint64
	prevWriteSectors uint64
}

func NewDiskTracker() *DiskTracker {
	r, w := getTotalDiskSectors()
	return &DiskTracker{
		prevReadSectors:  r,
		prevWriteSectors: w,
	}
}

func (dt *DiskTracker) GetDiskStats(elapsedSec float64) ([]DiskMount, DiskIO) {
	mounts := getMountedFilesystems()

	currRead, currWrite := getTotalDiskSectors()
	var readRate, writeRate uint64

	// Linux kernel diskstats always reports sectors in 512-byte units
	const sectorSize = 512
	if elapsedSec > 0 && currRead >= dt.prevReadSectors && currWrite >= dt.prevWriteSectors {
		readBytes := (currRead - dt.prevReadSectors) * sectorSize
		writeBytes := (currWrite - dt.prevWriteSectors) * sectorSize
		readRate = uint64(float64(readBytes) / elapsedSec)
		writeRate = uint64(float64(writeBytes) / elapsedSec)
	}
	dt.prevReadSectors, dt.prevWriteSectors = currRead, currWrite

	return mounts, DiskIO{
		ReadBytesPerSec:  readRate,
		WriteBytesPerSec: writeRate,
	}
}

func getMountedFilesystems() []DiskMount {
	file, err := os.Open("/proc/mounts")
	if err != nil {
		return nil
	}
	defer file.Close()

	// Ignore virtual/pseudo filesystems
	ignoreFS := map[string]bool{
		"proc": true, "sysfs": true, "devtmpfs": true, "devpts": true,
		"tmpfs": true, "cgroup": true, "cgroup2": true, "pstore": true,
		"bpf": true, "tracefs": true, "debugfs": true, "mqueue": true,
		"hugetlbfs": true, "fusectl": true, "configfs": true, "securityfs": true,
		"overlay": true, "squashfs": true, "nsfs": true, "autofs": true,
	}

	seenDevices := make(map[string]bool)
	var mounts []DiskMount

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 {
			continue
		}

		device := fields[0]
		mountPoint := fields[1]
		fsType := fields[2]

		if ignoreFS[fsType] || !strings.HasPrefix(device, "/dev/") {
			continue
		}
		// Skip snap loop devices
		if strings.HasPrefix(device, "/dev/loop") {
			continue
		}
		// Deduplicate bind mounts sharing the same block device
		if seenDevices[device] {
			continue
		}
		seenDevices[device] = true

		var stat syscall.Statfs_t
		if err := syscall.Statfs(mountPoint, &stat); err != nil {
			continue
		}

		totalBytes := stat.Blocks * uint64(stat.Bsize)
		freeBytes := stat.Bfree * uint64(stat.Bsize)
		availBytes := stat.Bavail * uint64(stat.Bsize)
		usedBytes := totalBytes - freeBytes

		if totalBytes == 0 {
			continue
		}

		const gb = 1024 * 1024 * 1024
		usedPct := (float64(usedBytes) / float64(totalBytes)) * 100.0

		mounts = append(mounts, DiskMount{
			Device:      device,
			MountPoint:  mountPoint,
			FSType:      fsType,
			TotalGB:     float64(totalBytes) / gb,
			UsedGB:      float64(usedBytes) / gb,
			FreeGB:      float64(availBytes) / gb,
			UsedPercent: usedPct,
		})
	}

	sort.Slice(mounts, func(i, j int) bool {
		return mounts[i].MountPoint < mounts[j].MountPoint
	})

	return mounts
}

func getTotalDiskSectors() (readSectors, writeSectors uint64) {
	file, err := os.Open("/proc/diskstats")
	if err != nil {
		return 0, 0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 10 {
			continue
		}

		devName := fields[2]
		// Only count whole physical disks (e.g., sda, nvme0n1, vda) to avoid double-counting partitions (sda1, nvme0n1p1)
		if strings.HasPrefix(devName, "loop") || strings.HasPrefix(devName, "ram") || strings.HasPrefix(devName, "dm-") {
			continue
		}
		if isPartition(devName) {
			continue
		}

		rSec, _ := strconv.ParseUint(fields[5], 10, 64)
		wSec, _ := strconv.ParseUint(fields[9], 10, 64)
		readSectors += rSec
		writeSectors += wSec
	}
	return readSectors, writeSectors
}

func isPartition(dev string) bool {
	// NVMe partitions end with p<digit> (e.g., nvme0n1p1)
	if strings.HasPrefix(dev, "nvme") {
		return strings.Contains(dev, "p") && len(dev) > 7
	}
	// Standard SCSI/VirtIO drives (sda1, vda2) end with a digit
	lastChar := dev[len(dev)-1]
	return lastChar >= '0' && lastChar <= '9'
}

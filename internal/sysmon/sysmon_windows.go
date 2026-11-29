//go:build windows

package sysmon

import (
	"syscall"
	"unsafe"
)

var (
	kernel32            = syscall.NewLazyDLL("kernel32.dll")
	psapi               = syscall.NewLazyDLL("psapi.dll")
	procGlobalMemory    = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetSystemTimes  = kernel32.NewProc("GetSystemTimes")
	procDiskFreeSpaceEx = kernel32.NewProc("GetDiskFreeSpaceExW")
	procGetTickCount64  = kernel32.NewProc("GetTickCount64")
	procGetProcessMem   = psapi.NewProc("GetProcessMemoryInfo")
)

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

type processMemoryCounters struct {
	Cb                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

func ft(f syscall.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }

// cpuTimes memakai GetSystemTimes (kernel time sudah termasuk idle).
func cpuTimes() (idle, all uint64, ok bool) {
	var i, k, u syscall.Filetime
	r, _, _ := procGetSystemTimes.Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	if r == 0 {
		return 0, 0, false
	}
	return ft(i), ft(k) + ft(u), true
}

func fillPlatform(s *Snapshot, path string) {
	m := memoryStatusEx{Length: uint32(unsafe.Sizeof(memoryStatusEx{}))}
	if r, _, _ := procGlobalMemory.Call(uintptr(unsafe.Pointer(&m))); r != 0 {
		s.MemTotal = m.TotalPhys
		s.MemUsed = m.TotalPhys - m.AvailPhys
		if m.TotalPageFile > m.TotalPhys {
			s.SwapTotal = m.TotalPageFile - m.TotalPhys
			used := (m.TotalPageFile - m.AvailPageFile)
			if used > s.MemUsed {
				s.SwapUsed = used - s.MemUsed
			}
		}
	}
	pc := processMemoryCounters{Cb: uint32(unsafe.Sizeof(processMemoryCounters{}))}
	if h, err := syscall.GetCurrentProcess(); err == nil {
		if r, _, _ := procGetProcessMem.Call(uintptr(h), uintptr(unsafe.Pointer(&pc)), uintptr(pc.Cb)); r != 0 {
			s.ProcRSS = uint64(pc.WorkingSetSize)
		}
	}
	if p, err := syscall.UTF16PtrFromString(path); err == nil {
		var free, total, totalFree uint64
		if r, _, _ := procDiskFreeSpaceEx.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&totalFree))); r != 0 {
			s.DiskTotal, s.DiskFree = total, free
		}
	}
	if r, _, _ := procGetTickCount64.Call(); r != 0 {
		s.Uptime = int64(r / 1000)
	}
}

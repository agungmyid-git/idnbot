//go:build linux

package sysmon

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// cpuTimes membaca baris "cpu" di /proc/stat (jumlah jiffies idle & total).
func cpuTimes() (idle, all uint64, ok bool) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		return 0, 0, false
	}
	fields := strings.Fields(sc.Text())
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0, false
	}
	for i, v := range fields[1:] {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			continue
		}
		if i == 7 || i == 8 { // guest & guest_nice sudah termasuk di user/nice
			continue
		}
		all += n
		if i == 3 || i == 4 { // idle + iowait
			idle += n
		}
	}
	return idle, all, true
}

func fillPlatform(s *Snapshot, path string) {
	// RAM & swap.
	if f, err := os.Open("/proc/meminfo"); err == nil {
		vals := map[string]uint64{}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			parts := strings.Fields(sc.Text())
			if len(parts) >= 2 {
				n, _ := strconv.ParseUint(parts[1], 10, 64)
				vals[strings.TrimSuffix(parts[0], ":")] = n * 1024
			}
		}
		f.Close()
		s.MemTotal = vals["MemTotal"]
		if avail, ok := vals["MemAvailable"]; ok && avail <= s.MemTotal {
			s.MemUsed = s.MemTotal - avail
		}
		s.SwapTotal = vals["SwapTotal"]
		if vals["SwapFree"] <= s.SwapTotal {
			s.SwapUsed = s.SwapTotal - vals["SwapFree"]
		}
	}
	// Memori proses IDNBot (RSS).
	if b, err := os.ReadFile("/proc/self/status"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "VmRSS:") {
				if f := strings.Fields(line); len(f) >= 2 {
					if n, err := strconv.ParseUint(f[1], 10, 64); err == nil {
						s.ProcRSS = n * 1024
					}
				}
			}
		}
	}
	// Beban rata-rata 1 menit.
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			if v, err := strconv.ParseFloat(f[0], 64); err == nil {
				s.Load1 = v
			}
		}
	}
	// Lama menyala.
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			if v, err := strconv.ParseFloat(f[0], 64); err == nil {
				s.Uptime = int64(v)
			}
		}
	}
	// Disk.
	var st syscall.Statfs_t
	if syscall.Statfs(path, &st) == nil {
		s.DiskTotal = uint64(st.Blocks) * uint64(st.Bsize)
		s.DiskFree = uint64(st.Bavail) * uint64(st.Bsize)
	}
	// Suhu: zona termal terpanas yang masuk akal (STB/Raspberry Pi/PC).
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
	for _, z := range zones {
		b, err := os.ReadFile(z)
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
		if err != nil {
			continue
		}
		if v > 1000 {
			v /= 1000 // miliderajat Celsius
		}
		if v > 0 && v < 150 && v > s.TempC {
			s.TempC = v
		}
	}
}

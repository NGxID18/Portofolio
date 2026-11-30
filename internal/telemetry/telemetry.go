package telemetry

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const dynamicCacheTTL = 2 * time.Second

// Snapshot represents a safe, container-aware point-in-time view of host/container metrics.
type Snapshot struct {
	OS           string
	Host         string
	Kernel       string
	Architecture string
	CPU          string
	Uptime       string
	LoadAvg      string
	MemUsedMB    int
	MemTotalMB   int
	MemPercent   int
	MemSource    string
	UpdatedTime  string
}

type staticInfo struct {
	os           string
	host         string
	kernel       string
	architecture string
	cpu          string
}

// Collector reads static host info once and caches dynamic telemetry for a short TTL.
type Collector struct {
	static     staticInfo
	fullKernel bool

	mu        sync.RWMutex
	cached    Snapshot
	expiresAt time.Time
}

// NewCollector builds a Collector with cached static host metadata.
func NewCollector(hostLabel string, fullKernel bool) *Collector {
	return &Collector{
		static:     readStaticInfo(hostLabel, fullKernel),
		fullKernel: fullKernel,
	}
}

// Snapshot returns current telemetry, refreshing dynamic /proc and cgroup counters if TTL expired.
func (c *Collector) Snapshot() Snapshot {
	now := time.Now()

	c.mu.RLock()
	if now.Before(c.expiresAt) {
		snap := c.cached
		c.mu.RUnlock()
		return snap
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	if now.Before(c.expiresAt) {
		return c.cached
	}

	memUsed, memTotal, memPct, memSource := readMemory()
	snap := Snapshot{
		OS:           c.static.os,
		Host:         c.static.host,
		Kernel:       c.static.kernel,
		Architecture: c.static.architecture,
		CPU:          c.static.cpu,
		Uptime:       readUptime(),
		LoadAvg:      readLoadAvg(),
		MemUsedMB:    memUsed,
		MemTotalMB:   memTotal,
		MemPercent:   memPct,
		MemSource:    memSource,
		UpdatedTime:  now.UTC().Format("15:04:05 UTC"),
	}
	c.cached = snap
	c.expiresAt = now.Add(dynamicCacheTTL)
	return snap
}

func readStaticInfo(hostLabel string, fullKernel bool) staticInfo {
	info := staticInfo{
		os:           "Distroless Linux (OCI Container)",
		host:         "portofolio-node",
		kernel:       runtime.GOOS,
		architecture: runtime.GOARCH,
		cpu:          fmt.Sprintf("%d vCPU (%s)", runtime.NumCPU(), runtime.GOARCH),
	}

	if hostLabel != "" {
		info.host = hostLabel
	} else if h, err := os.Hostname(); err == nil && strings.TrimSpace(h) != "" {
		info.host = strings.TrimSpace(h)
	}

	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		if parsed := parseOSRelease(string(b)); parsed != "" {
			info.os = parsed
		}
	}

	if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		raw := strings.TrimSpace(string(b))
		if raw != "" {
			if fullKernel {
				info.kernel = raw
			} else {
				info.kernel = maskKernel(raw)
			}
		}
	}

	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		if model := parseCPUModel(string(b)); model != "" {
			info.cpu = fmt.Sprintf("%s (%d vCPU)", model, runtime.NumCPU())
		}
	}

	return info
}

func parseOSRelease(content string) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			val := strings.TrimPrefix(line, "PRETTY_NAME=")
			return strings.Trim(val, `"'`)
		}
	}
	return ""
}

func maskKernel(raw string) string {
	core := raw
	if idx := strings.IndexAny(core, "-+"); idx > 0 {
		core = core[:idx]
	}
	parts := strings.Split(core, ".")
	if len(parts) >= 2 {
		return parts[0] + "." + parts[1] + ".x"
	}
	return core
}

func parseCPUModel(content string) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "model name") || strings.HasPrefix(line, "Model") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				val := strings.TrimSpace(parts[1])
				if val != "" {
					return val
				}
			}
		}
	}
	return ""
}

func readUptime() string {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return "-"
	}
	return formatUptime(string(b))
}

func formatUptime(raw string) string {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return "-"
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || secs < 0 {
		return "-"
	}
	total := int(secs)
	d := total / 86400
	h := (total % 86400) / 3600
	m := (total % 3600) / 60
	if d > 0 {
		return fmt.Sprintf("%dd %dh %dm", d, h, m)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

func readLoadAvg() string {
	b, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return "-"
	}
	return parseLoadAvg(string(b))
}

func parseLoadAvg(raw string) string {
	fields := strings.Fields(raw)
	if len(fields) < 3 {
		return "-"
	}
	return fmt.Sprintf("%s, %s, %s", fields[0], fields[1], fields[2])
}

func readMemory() (usedMB, totalMB, pct int, source string) {
	currBytes, errCurr := os.ReadFile("/sys/fs/cgroup/memory.current")
	maxBytes, errMax := os.ReadFile("/sys/fs/cgroup/memory.max")
	if errCurr == nil && errMax == nil {
		if u, tot, p, ok := parseCgroupMemory(string(currBytes), string(maxBytes)); ok {
			return u, tot, p, "cgroups v2"
		}
	}

	if memInfo, err := os.ReadFile("/proc/meminfo"); err == nil {
		if u, tot, p, ok := parseMemInfo(string(memInfo)); ok {
			return u, tot, p, "/proc/meminfo"
		}
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	allocMB := int(ms.Alloc / (1024 * 1024))
	return allocMB, 0, 0, "go-runtime"
}

func parseCgroupMemory(currRaw, maxRaw string) (usedMB, totalMB, pct int, ok bool) {
	maxStr := strings.TrimSpace(maxRaw)
	if maxStr == "" || maxStr == "max" {
		return 0, 0, 0, false
	}
	curr, err1 := strconv.ParseUint(strings.TrimSpace(currRaw), 10, 64)
	maxVal, err2 := strconv.ParseUint(maxStr, 10, 64)
	if err1 != nil || err2 != nil || maxVal == 0 {
		return 0, 0, 0, false
	}
	if curr > maxVal {
		curr = maxVal
	}
	usedMB = int(curr / (1024 * 1024))
	totalMB = int(maxVal / (1024 * 1024))
	pct = int((float64(curr) / float64(maxVal)) * 100)
	return usedMB, totalMB, pct, true
}

func parseMemInfo(raw string) (usedMB, totalMB, pct int, ok bool) {
	var totalKB, availKB, freeKB, buffersKB, cachedKB int
	var hasAvail bool

	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		val, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			totalKB = val
		case "MemAvailable:":
			availKB = val
			hasAvail = true
		case "MemFree:":
			freeKB = val
		case "Buffers:":
			buffersKB = val
		case "Cached:":
			cachedKB = val
		}
	}

	if totalKB <= 0 {
		return 0, 0, 0, false
	}
	if !hasAvail {
		availKB = freeKB + buffersKB + cachedKB
	}
	if availKB > totalKB {
		availKB = totalKB
	}
	usedKB := totalKB - availKB
	usedMB = usedKB / 1024
	totalMB = totalKB / 1024
	pct = int((float64(usedKB) / float64(totalKB)) * 100)
	return usedMB, totalMB, pct, true
}

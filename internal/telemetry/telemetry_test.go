package telemetry

import "testing"

func TestMaskKernel(t *testing.T) {
	cases := map[string]string{
		"6.12.15-amd64":                 "6.12.x",
		"7.3.6-300.fc45.x86_64":         "7.3.x",
		"6.8.0+custom":                  "6.8.x",
		"6.1":                           "6.1.x",
	}
	for in, want := range cases {
		if got := maskKernel(in); got != want {
			t.Errorf("maskKernel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseCgroupMemory(t *testing.T) {
	if _, _, _, ok := parseCgroupMemory("1048576", "max\n"); ok {
		t.Fatal("expected ok=false when memory.max is max")
	}

	used, total, pct, ok := parseCgroupMemory("268435456\n", "536870912\n")
	if !ok {
		t.Fatal("expected ok=true for valid cgroup limits")
	}
	if used != 256 || total != 512 || pct != 50 {
		t.Fatalf("got (%d, %d, %d%%), want (256, 512, 50%%)", used, total, pct)
	}
}

func TestParseMemInfoFallback(t *testing.T) {
	sample := "MemTotal:       2048000 kB\nMemFree:         512000 kB\nBuffers:         128000 kB\nCached:          384000 kB\n"
	used, total, pct, ok := parseMemInfo(sample)
	if !ok {
		t.Fatal("expected ok=true")
	}
	if total != 2000 || used != 1000 || pct != 50 {
		t.Fatalf("got (%d, %d, %d%%), want (1000, 2000, 50%%)", used, total, pct)
	}
}

func TestFormatUptimeAndLoadAvg(t *testing.T) {
	if got := formatUptime("90061.50 12345.00"); got != "1d 1h 1m" {
		t.Fatalf("formatUptime = %q, want 1d 1h 1m", got)
	}
	if got := parseLoadAvg("0.21 0.18 0.14 1/240 1234"); got != "0.21, 0.18, 0.14" {
		t.Fatalf("parseLoadAvg = %q, want 0.21, 0.18, 0.14", got)
	}
}

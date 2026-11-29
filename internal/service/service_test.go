package service

import (
	"strings"
	"testing"
)

func TestFreshPlan(t *testing.T) {
	p := MakePlan(Options{}, "/home/u/idnbot", "")
	if p.BinDir != "/opt/idnbot/bin" || p.DataDir != "/opt/idnbot/data" || p.User != "idnbot" {
		t.Fatalf("plan: %+v", p)
	}
	for _, want := range []string{"ExecStart=/opt/idnbot/bin/idnbot", "WorkingDirectory=/opt/idnbot/data", "ReadWritePaths=/opt/idnbot\n", "Restart=always", "ProtectSystem=strict", "User=idnbot"} {
		if !strings.Contains(p.Unit, want) {
			t.Errorf("unit tidak memuat %q:\n%s", want, p.Unit)
		}
	}
}

// Kasus STB pengguna: program di /data/idnbot/bin dikunci ProtectSystem=strict.
func TestReuseLockedInstall(t *testing.T) {
	old := `[Service]
User=agung
WorkingDirectory=/data/idnbot/data
ExecStart=/data/idnbot/bin/idnbot
ProtectSystem=strict
ReadWritePaths=/data/idnbot/data
`
	e := ParseUnit(old)
	if !e.Found || e.ExecDir != "/data/idnbot/bin" || e.DataDir != "/data/idnbot/data" || e.User != "agung" || !e.Locked {
		t.Fatalf("parse: %+v", e)
	}
	p := MakePlan(Options{}, "/data/idnbot/bin/idnbot", old)
	if p.BinDir != "/data/idnbot/bin" || p.DataDir != "/data/idnbot/data" || p.User != "agung" {
		t.Fatalf("plan: %+v", p)
	}
	if !strings.Contains(p.Unit, "ReadWritePaths=/data/idnbot\n") {
		t.Fatalf("folder program harus bisa ditulisi:\n%s", p.Unit)
	}
	// Setelah dipasang ulang, unit baru tidak lagi terkunci.
	if ParseUnit(p.Unit).Locked {
		t.Fatal("unit baru masih terkunci")
	}
}

func TestOptionsOverride(t *testing.T) {
	p := MakePlan(Options{Dir: "/srv/bot", Data: "/mnt/ext/idnbot", User: "bot", Port: 48000}, "/tmp/idnbot", "")
	if p.BinDir != "/srv/bot/bin" || p.DataDir != "/mnt/ext/idnbot" || p.User != "bot" {
		t.Fatalf("plan: %+v", p)
	}
	if !strings.Contains(p.Unit, "IDNBOT_PORT=48000") || !strings.Contains(p.Unit, "ReadWritePaths=/srv/bot/bin /mnt/ext/idnbot") {
		t.Fatalf("unit:\n%s", p.Unit)
	}
}

func TestCommonRoot(t *testing.T) {
	cases := map[[2]string]string{
		{"/opt/idnbot/bin", "/opt/idnbot/data"}: "/opt/idnbot",
		{"/data/idnbot/bin", "/data/idnbot"}:    "/data/idnbot",
		{"/a/bin", "/b/data"}:                   "/a/bin /b/data",
	}
	for in, want := range cases {
		if got := commonRoot(in[0], in[1]); got != want {
			t.Errorf("commonRoot(%v) = %q, mau %q", in, got, want)
		}
	}
}

func TestHomeDataNotLocked(t *testing.T) {
	u := Unit("/home/pi/idnbot/bin", "/home/pi/idnbot/data", "pi", 0)
	if strings.Contains(u, "ProtectHome") {
		t.Fatalf("data di home tidak boleh dikunci:\n%s", u)
	}
	if !strings.Contains(Unit("/opt/idnbot/bin", "/opt/idnbot/data", "idnbot", 0), "ProtectHome=read-only") {
		t.Fatal("ProtectHome hilang untuk /opt")
	}
}

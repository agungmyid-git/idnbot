// Package service memasang IDNBot sebagai layanan systemd di Linux (STB,
// Raspberry Pi, VPS): `sudo idnbot install`. Program menyalin dirinya ke
// folder yang bisa diperbarui sendiri, membuat pengguna sistem khusus, dan
// menulis unit systemd yang menyala otomatis, restart bila mati, dan tetap
// dikunci (ProtectSystem=strict) kecuali folder IDNBot sendiri.
package service

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// UnitPath adalah lokasi unit systemd IDNBot.
const UnitPath = "/etc/systemd/system/idnbot.service"

// Options adalah pilihan pemasangan.
type Options struct {
	Dir    string // folder pemasangan; program di Dir/bin, data di DataDir
	Data   string // folder data (kosong = Dir/data, atau data pemasangan lama)
	User   string // pengguna sistem yang menjalankan IDNBot
	Port   int    // 0 = bawaan IDNBot
	DryRun bool   // hanya tampilkan langkah, tanpa mengubah sistem
	Out    io.Writer
}

// Existing adalah informasi pemasangan systemd yang sudah ada.
type Existing struct {
	Found   bool
	ExecDir string // folder program lama
	DataDir string // WorkingDirectory lama
	User    string
	Locked  bool // ProtectSystem=strict tanpa izin tulis ke folder program
}

// ParseUnit membaca unit systemd yang ada (untuk memakai ulang folder data).
func ParseUnit(text string) Existing {
	e := Existing{Found: true}
	var rw []string
	strict := false
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "ExecStart":
			if f := strings.Fields(strings.TrimLeft(v, "-@!+:")); len(f) > 0 {
				e.ExecDir = filepath.Dir(f[0])
			}
		case "WorkingDirectory":
			e.DataDir = strings.TrimPrefix(v, "-")
		case "User":
			e.User = v
		case "ProtectSystem":
			strict = v == "strict"
		case "ReadWritePaths":
			rw = append(rw, strings.Fields(v)...)
		case "ReadOnlyPaths":
			for _, p := range strings.Fields(v) {
				if e.ExecDir != "" && strings.HasPrefix(e.ExecDir, strings.TrimPrefix(p, "-")) {
					e.Locked = true
				}
			}
		}
	}
	if strict && e.ExecDir != "" {
		e.Locked = true
		for _, p := range rw {
			if strings.HasPrefix(e.ExecDir, strings.TrimPrefix(p, "-")) {
				e.Locked = false
			}
		}
	}
	return e
}

// Unit membuat isi unit systemd.
func Unit(binDir, dataDir, user string, port int) string {
	var env strings.Builder
	env.WriteString("Environment=IDNBOT_NO_BROWSER=1\n")
	if port > 0 {
		fmt.Fprintf(&env, "Environment=IDNBOT_PORT=%d\n", port)
	}
	root := commonRoot(binDir, dataDir)
	home := "ProtectHome=read-only\n"
	for _, d := range []string{binDir, dataDir} {
		if strings.HasPrefix(d, "/home/") || strings.HasPrefix(d, "/root") {
			home = "" // data di folder home: jangan dikunci
		}
	}
	return fmt.Sprintf(`# Dibuat oleh "idnbot install". Ubah lewat: sudo systemctl edit idnbot
[Unit]
Description=IDNBot — asisten AI pribadi (Ultralight · Supersmart · Effortless)
Wants=network-online.target
After=network-online.target

[Service]
Type=simple
User=%s
Group=%s
WorkingDirectory=%s
ExecStart=%s
%s# Pembaruan otomatis: proses keluar setelah program baru terpasang (kode 75),
# lalu systemd menyalakannya lagi.
Restart=always
RestartSec=3
# Keamanan: sistem hanya-baca kecuali folder IDNBot sendiri (agar IDNBot bisa
# memperbarui programnya dan menyimpan data).
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
%sReadWritePaths=%s

[Install]
WantedBy=multi-user.target
`, user, user, dataDir, filepath.Join(binDir, "idnbot"), env.String(), home, root)
}

// commonRoot mengembalikan folder yang perlu ditulisi (program + data).
func commonRoot(a, b string) string {
	if a == b || strings.HasPrefix(b, a+string(filepath.Separator)) {
		return a
	}
	if strings.HasPrefix(a, b+string(filepath.Separator)) {
		return b
	}
	pa, pb := filepath.Dir(a), filepath.Dir(b)
	if pa == pb && pa != "/" {
		return pa
	}
	return a + " " + b
}

// Plan adalah rencana pemasangan yang sudah diputuskan.
type Plan struct {
	BinDir, DataDir, User string
	Exe                   string // program yang sedang dijalankan (sumber salinan)
	Existing              Existing
	Unit                  string
}

// MakePlan menentukan folder & pengguna, memakai ulang pemasangan lama bila ada.
func MakePlan(o Options, exe string, existingUnit string) Plan {
	p := Plan{Exe: exe, User: o.User}
	if existingUnit != "" {
		p.Existing = ParseUnit(existingUnit)
	}
	dir := o.Dir
	if dir == "" {
		dir = "/opt/idnbot"
		if p.Existing.ExecDir != "" {
			// Pakai folder pemasangan lama (mis. /data/idnbot/bin → /data/idnbot).
			if filepath.Base(p.Existing.ExecDir) == "bin" {
				dir = filepath.Dir(p.Existing.ExecDir)
			} else {
				dir = p.Existing.ExecDir
			}
		}
	}
	p.BinDir = filepath.Join(dir, "bin")
	switch {
	case o.Data != "":
		p.DataDir = o.Data
	case p.Existing.DataDir != "":
		p.DataDir = p.Existing.DataDir
	default:
		p.DataDir = filepath.Join(dir, "data")
	}
	if p.User == "" {
		p.User = "idnbot"
		if p.Existing.User != "" {
			p.User = p.Existing.User
		}
	}
	p.Unit = Unit(p.BinDir, p.DataDir, p.User, o.Port)
	return p
}

// ErrNotSupported berarti sistem ini tidak memakai systemd / bukan Linux.
var ErrNotSupported = errors.New("pemasang layanan hanya untuk Linux dengan systemd — di Windows, pakai shortcut Desktop (idnbot-bg.exe)")

// Install memasang atau memperbarui layanan.
func Install(o Options) error {
	out := o.Out
	if out == nil {
		out = os.Stdout
	}
	if runtime.GOOS != "linux" {
		return ErrNotSupported
	}
	if _, err := exec.LookPath("systemctl"); err != nil && !o.DryRun {
		return ErrNotSupported
	}
	if os.Geteuid() != 0 && !o.DryRun {
		return errors.New("jalankan dengan sudo: sudo ./idnbot install")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	old, _ := os.ReadFile(UnitPath)
	p := MakePlan(o, exe, string(old))
	step := func(f string, a ...any) { fmt.Fprintf(out, "• "+f+"\n", a...) }
	run := func(name string, args ...string) error {
		step("%s %s", name, strings.Join(args, " "))
		if o.DryRun {
			return nil
		}
		cmd := exec.Command(name, args...)
		cmd.Stdout, cmd.Stderr = out, out
		return cmd.Run()
	}

	fmt.Fprintf(out, "Memasang IDNBot sebagai layanan systemd\n  program : %s\n  data    : %s\n  pengguna: %s\n", filepath.Join(p.BinDir, "idnbot"), p.DataDir, p.User)
	if p.Existing.Found {
		fmt.Fprintf(out, "  (pemasangan lama ditemukan — data di %s dipakai ulang", p.Existing.DataDir)
		if p.Existing.Locked {
			fmt.Fprint(out, "; folder program yang terkunci dibuka agar pembaruan otomatis berjalan")
		}
		fmt.Fprintln(out, ")")
	}
	if p.User != "root" {
		if exec.Command("id", "-u", p.User).Run() != nil {
			if err := run("useradd", "--system", "--home-dir", filepath.Dir(p.BinDir), "--no-create-home", "--shell", "/usr/sbin/nologin", p.User); err != nil {
				return fmt.Errorf("gagal membuat pengguna %s: %w", p.User, err)
			}
		} else {
			step("pengguna %s sudah ada", p.User)
		}
	}
	for _, d := range []string{p.BinDir, p.DataDir} {
		step("buat folder %s", d)
		if !o.DryRun {
			if err := os.MkdirAll(d, 0o750); err != nil {
				return err
			}
		}
	}
	target := filepath.Join(p.BinDir, "idnbot")
	if target != exe {
		step("salin %s → %s", exe, target)
		if !o.DryRun {
			if err := copyFile(exe, target); err != nil {
				return fmt.Errorf("gagal menyalin program: %w", err)
			}
		}
	}
	if p.User != "root" {
		if err := run("chown", "-R", p.User+":"+p.User, p.BinDir, p.DataDir); err != nil {
			return err
		}
	}
	if p.Existing.Found {
		step("cadangkan unit lama → %s.bak", UnitPath)
		if !o.DryRun {
			os.WriteFile(UnitPath+".bak", old, 0o644)
		}
	}
	step("tulis %s", UnitPath)
	if o.DryRun {
		fmt.Fprintln(out, "\n"+p.Unit)
	} else if err := os.WriteFile(UnitPath, []byte(p.Unit), 0o644); err != nil {
		return err
	}
	if err := run("systemctl", "daemon-reload"); err != nil {
		return err
	}
	if err := run("systemctl", "enable", "idnbot"); err != nil {
		return err
	}
	if err := run("systemctl", "restart", "idnbot"); err != nil {
		return err
	}
	fmt.Fprint(out, `
✅ IDNBot terpasang dan menyala otomatis saat perangkat dinyalakan.

Buka dashboard dari laptop/HP lewat terowongan SSH (dashboard hanya
mendengarkan di perangkat ini, demi keamanan):
    ssh -L 47200:localhost:47200 <pengguna>@<alamat-perangkat>
lalu buka http://localhost:47200 di browser laptop.

Perintah berguna:
    sudo systemctl status idnbot      # status
    journalctl -u idnbot -f           # log
    sudo systemctl restart idnbot     # nyalakan ulang
    sudo /opt/idnbot/bin/idnbot uninstall   # hapus layanan (data tetap)
`)
	if p.BinDir != "/opt/idnbot/bin" {
		fmt.Fprintf(out, "    (program ada di %s)\n", filepath.Join(p.BinDir, "idnbot"))
	}
	return nil
}

// Uninstall menghentikan dan menghapus layanan. Program & data dibiarkan.
func Uninstall(out io.Writer, dryRun bool) error {
	if out == nil {
		out = os.Stdout
	}
	if runtime.GOOS != "linux" {
		return ErrNotSupported
	}
	if os.Geteuid() != 0 && !dryRun {
		return errors.New("jalankan dengan sudo: sudo idnbot uninstall")
	}
	old, err := os.ReadFile(UnitPath)
	if err != nil {
		return errors.New("layanan IDNBot tidak terpasang")
	}
	e := ParseUnit(string(old))
	for _, args := range [][]string{{"disable", "--now", "idnbot"}} {
		fmt.Fprintf(out, "• systemctl %s\n", strings.Join(args, " "))
		if !dryRun {
			exec.Command("systemctl", args...).Run()
		}
	}
	fmt.Fprintf(out, "• hapus %s\n", UnitPath)
	if !dryRun {
		os.Remove(UnitPath)
		exec.Command("systemctl", "daemon-reload").Run()
	}
	fmt.Fprintf(out, "\nLayanan dihapus. Program (%s) dan data (%s) tidak dihapus.\n", e.ExecDir, e.DataDir)
	return nil
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	tmp := dst + ".new"
	if err := os.WriteFile(tmp, b, 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		os.Rename(dst, dst+".old")
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	os.Remove(dst + ".old")
	return nil
}

// Status menampilkan ringkasan layanan.
func Status(out io.Writer) error {
	old, err := os.ReadFile(UnitPath)
	if err != nil {
		fmt.Fprintln(out, "Layanan IDNBot belum terpasang. Pasang dengan: sudo ./idnbot install")
		return nil
	}
	e := ParseUnit(string(old))
	state, _ := exec.Command("systemctl", "is-active", "idnbot").Output()
	fmt.Fprintf(out, "Layanan IDNBot: %s\n  program : %s\n  data    : %s\n  pengguna: %s\n", bytes.TrimSpace(state), e.ExecDir, e.DataDir, e.User)
	if e.Locked {
		fmt.Fprintln(out, "  ⚠ folder program terkunci — pembaruan otomatis tidak bisa berjalan. Perbaiki dengan: sudo idnbot install")
	}
	return nil
}

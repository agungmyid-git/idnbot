// Package netx mengatur perilaku jaringan keluar IDNBot (semua klien HTTP
// memakai http.DefaultTransport) dan menyediakan diagnosis koneksi.
package netx

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// ForceIPv4 membuat semua koneksi keluar lewat http.DefaultTransport memakai
// IPv4 saja. Untuk jaringan yang punya rute IPv6 tetapi IPv6-nya macet
// (koneksi tersambung lalu menggantung), sehingga panggilan ke Telegram/
// API model berakhir "context deadline exceeded" padahal curl berhasil.
func ForceIPv4() {
	t, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return
	}
	d := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network == "tcp" {
			network = "tcp4"
		}
		return d.DialContext(ctx, network, addr)
	}
}

// probe adalah satu percobaan HTTPS.
type probe struct {
	label   string
	network string // "" = bawaan (IPv4+IPv6, proxy dari env)
}

func transportFor(network string) *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	if network != "" {
		d := &net.Dialer{Timeout: 8 * time.Second}
		t.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
			return d.DialContext(ctx, network, addr)
		}
	}
	return t
}

func tryHTTPS(url, network string) (string, time.Duration, error) {
	client := &http.Client{Transport: transportFor(network), Timeout: 12 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	start := time.Now()
	resp, err := client.Get(url)
	if err != nil {
		return "", time.Since(start), err
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	resp.Body.Close()
	return resp.Status, time.Since(start), nil
}

type verdict struct {
	ok   bool
	text string
}

// diagnoseHost menguji satu host: DNS, HTTPS lewat jalur bawaan, IPv4 saja,
// dan IPv6 saja (bila ada alamat IPv6), lalu menyimpulkan penyebabnya.
func diagnoseHost(w io.Writer, host string) verdict {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	cancel()
	if err != nil {
		fmt.Fprintf(w, "DNS      : GAGAL — %v\n", err)
		return verdict{false, "nama host tidak dapat ditemukan (DNS gagal/diblokir). Coba DNS lain (mis. 1.1.1.1) atau jaringan lain."}
	}
	has6 := false
	var list []string
	for _, a := range addrs {
		list = append(list, a.IP.String())
		if a.IP.To4() == nil {
			has6 = true
		}
	}
	fmt.Fprintf(w, "DNS      : %s\n", strings.Join(list, ", "))
	probes := []probe{{"bawaan", ""}, {"IPv4", "tcp4"}}
	if has6 {
		probes = append(probes, probe{"IPv6", "tcp6"})
	}
	okBy := map[string]bool{}
	for _, p := range probes {
		status, dur, err := tryHTTPS("https://"+host+"/", p.network)
		if err != nil {
			fmt.Fprintf(w, "%-9s: GAGAL setelah %.1f dtk — %v\n", p.label, dur.Seconds(), err)
		} else {
			fmt.Fprintf(w, "%-9s: OK %s (%.2f dtk)\n", p.label, status, dur.Seconds())
		}
		okBy[p.label] = err == nil
	}
	switch {
	case okBy["bawaan"]:
		return verdict{true, "OK."}
	case okBy["IPv4"] && has6 && !okBy["IPv6"]:
		return verdict{false, "IPv6 di jaringan ini macet, IPv4 lancar — jalankan IDNBot dengan IPv4 saja: " +
			`PowerShell: $env:IDNBOT_IPV4 = "1"; .\idnbot.exe  —  Linux/Mac: IDNBOT_IPV4=1 ./idnbot`}
	case okBy["IPv4"]:
		return verdict{false, "jalur bawaan gagal tetapi IPv4 langsung berhasil — proxy di environment (HTTPS_PROXY) kemungkinan bermasalah; " +
			`coba: $env:HTTPS_PROXY = ""; $env:IDNBOT_IPV4 = "1"; .\idnbot.exe`}
	default:
		return verdict{false, "semua percobaan dari program ini gagal. Bila curl.exe ke host yang sama berhasil, idnbot.exe " +
			"kemungkinan ditahan antivirus/firewall — izinkan koneksi keluarnya, lalu jalankan diag lagi. Bila curl juga gagal, jaringan memblokir host ini."}
	}
}

// Diagnose menguji koneksi ke host penting dan mencetak hasil + saran ke w.
// Tidak mengirim token atau API key apa pun.
func Diagnose(w io.Writer, hosts []string) {
	fmt.Fprintln(w, "=== Diagnosis jaringan IDNBot ===")
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "NO_PROXY", "IDNBOT_IPV4"} {
		if v := os.Getenv(k); v != "" {
			if i := strings.Index(v, "@"); i > 0 {
				v = "****" + v[i:] // sembunyikan kredensial proxy
			}
			fmt.Fprintf(w, "env %s = %s\n", k, v)
		}
	}
	problems := 0
	for _, host := range hosts {
		fmt.Fprintf(w, "\n--- %s ---\n", host)
		verdict := diagnoseHost(w, host)
		fmt.Fprintf(w, "Kesimpulan: %s\n", verdict.text)
		if !verdict.ok {
			problems++
		}
	}
	fmt.Fprintln(w)
	if problems == 0 {
		fmt.Fprintln(w, "Semua koneksi dari IDNBot normal. Bila Setup tadi gagal, coba klik Periksa lagi.")
	} else {
		fmt.Fprintf(w, "%d host bermasalah — ikuti saran di bagian Kesimpulan di atas.\n", problems)
	}
}

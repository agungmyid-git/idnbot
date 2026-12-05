package syralp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func wideBad(name, addr string) Pool {
	p := goodPool()
	p.PoolName, p.PoolAddress = name, addr
	p.Fee24hUsd = 10 // gagal gerbang Syra fee24j/TVL
	return p
}

func hotJSON(t *testing.T, pools ...Pool) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"success": true, "data": map[string]any{"pools": pools}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// server: limit 10 → A,B (ditolak); limit 20 → A,B + C (lolos), C hanya di pencarian luas.
func wideServer(t *testing.T, calls *int32, failWide bool) *Client {
	t.Helper()
	a, b := wideBad("A-SOL", "A111111111111111111111111111111111111111"), wideBad("B-SOL", "B111111111111111111111111111111111111111")
	c := goodPool()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(calls, 1)
		raw, _ := io.ReadAll(r.Body)
		var req struct {
			Params struct {
				Limit float64 `json:"limit"`
			} `json:"params"`
		}
		json.Unmarshal(raw, &req)
		if req.Params.Limit == 20 {
			if failWide {
				w.WriteHeader(500)
				return
			}
			w.Write(hotJSON(t, a, b, c))
			return
		}
		w.Write(hotJSON(t, a, b))
	}))
	t.Cleanup(srv.Close)
	return NewWithBase(srv.URL, tokenFile(t, 0o600), "", nil)
}

func TestWideProfileLabelsAndReport(t *testing.T) {
	var calls int32
	vs, notes, err := ScanWith(context.Background(), wideServer(t, &calls, false), nil, DefaultConfig())
	if err != nil || len(vs) != 3 {
		t.Fatalf("ScanWith: %v (%d kolam) notes=%v", err, len(vs), notes)
	}
	if calls != 5 {
		t.Errorf("harus 5 panggilan (2 dasar + 3 luas), dapat %d", calls)
	}
	prof := map[string]string{}
	for _, v := range vs {
		prof[v.Pool.PoolName] = v.Profile
	}
	if prof["A-SOL"] != "dasar" || prof["B-SOL"] != "dasar" || prof["GOOD-SOL"] != "luas" {
		t.Errorf("label profil salah: %v", prof)
	}
	rep := Report(vs, notes, 8)
	for _, want := range []string{"3 kolam unik, 1 lolos filter (dasar 0, luas 1; bersih", "GOOD-SOL (luas)"} {
		if !strings.Contains(rep, want) {
			t.Errorf("laporan tanpa %q:\n%s", want, rep)
		}
	}
	if strings.Contains(rep, "A-SOL (luas)") {
		t.Errorf("kolam profil dasar tidak boleh berlabel luas:\n%s", rep)
	}
}

func TestWideFailureIsNoteOnly(t *testing.T) {
	var calls int32
	vs, notes, err := ScanWith(context.Background(), wideServer(t, &calls, true), nil, DefaultConfig())
	if err != nil || len(vs) != 2 {
		t.Fatalf("kegagalan pindai luas tidak boleh menggagalkan: %v (%d)", err, len(vs))
	}
	joined := strings.Join(notes, ";")
	if !strings.Contains(joined, "pindai luas (sort=volume, 20 teratas) gagal") || !strings.Contains(joined, "sort=bawaan") {
		t.Errorf("catatan kegagalan pindai luas tidak ada: %v", notes)
	}
}

func TestWideDisabledMakesTwoCalls(t *testing.T) {
	var calls int32
	cfg := DefaultConfig()
	cfg.Wide = false
	vs, _, err := ScanWith(context.Background(), wideServer(t, &calls, false), nil, cfg)
	if err != nil || len(vs) != 2 || calls != 2 {
		t.Fatalf("Wide=false: err=%v kolam=%d panggilan=%d", err, len(vs), calls)
	}
}

func TestDailySeparatesBaseAndWide(t *testing.T) {
	var calls int32
	vs, notes, _ := ScanWith(context.Background(), wideServer(t, &calls, false), nil, DefaultConfig())
	rep := Report(vs, notes, 8)
	// tambahkan kolam luas yang ditolak untuk memastikan kategorinya tidak dihitung
	rep = strings.Replace(rep, "DITOLAK:\n", "DITOLAK:\n- Z-SOL (luas): fee24j/TVL 0.10% < 1% (gerbang Syra)\n", 1)
	now := testNow()
	out := Summarize([]Run{{At: now, Output: rep}}, nil, now, 24)
	for _, want := range []string{
		"Pindai dengan kandidat lolos filter: 0 dari 1 (profil dasar)",
		"Tambahan dari pencarian luas (kolam di luar 10 teratas): ada kandidat di 1 pindai",
		"gerbang Syra): 2 (2.0 per pindai)", // hanya A dan B (dasar); Z (luas) tidak dihitung
	} {
		if !strings.Contains(out, want) {
			t.Errorf("ringkasan tanpa %q:\n%s", want, out)
		}
	}
}

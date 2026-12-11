package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocalOnly(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h := LocalOnly(ok)
	cases := []struct {
		name, method, remote, host string
		hdr                        map[string]string
		want                       int
	}{
		{"localhost biasa", "GET", "127.0.0.1:5000", "localhost:47200", nil, 204},
		{"127.0.0.1", "POST", "127.0.0.1:5000", "127.0.0.1:47200", nil, 204},
		{"ipv6 loopback", "POST", "[::1]:5000", "[::1]:47200", nil, 204},
		{"dns rebinding", "GET", "127.0.0.1:5000", "jahat.example:47200", nil, 421},
		{"dns rebinding POST", "POST", "127.0.0.1:5000", "jahat.example", nil, 421},
		{"origin sendiri", "POST", "127.0.0.1:5000", "localhost:47200", map[string]string{"Origin": "http://localhost:47200", "Sec-Fetch-Site": "same-origin"}, 204},
		{"csrf origin lain", "POST", "127.0.0.1:5000", "127.0.0.1:47200", map[string]string{"Origin": "https://jahat.example"}, 403},
		{"csrf sec-fetch-site", "POST", "127.0.0.1:5000", "127.0.0.1:47200", map[string]string{"Sec-Fetch-Site": "cross-site"}, 403},
		{"csrf origin null", "POST", "127.0.0.1:5000", "127.0.0.1:47200", map[string]string{"Origin": "null"}, 403},
		{"GET lintas situs boleh (tanpa efek)", "GET", "127.0.0.1:5000", "localhost", map[string]string{"Sec-Fetch-Site": "cross-site"}, 204},
		{"lewat proxy: diserahkan ke token", "POST", "127.0.0.1:5000", "idnbot.tailnet.ts.net", map[string]string{"X-Forwarded-For": "100.64.0.2", "Origin": "https://idnbot.tailnet.ts.net"}, 204},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, "/api/v1/setup/save", nil)
		r.RemoteAddr, r.Host = c.remote, c.host
		for k, v := range c.hdr {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s: status %d, mau %d", c.name, w.Code, c.want)
		}
	}
}

func TestClientIPRightmostForwardedFor(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 203.0.113.9")
	if got := ClientIP(r); got != "203.0.113.9" {
		t.Fatalf("ClientIP = %q, mau alamat yang ditambahkan proxy (203.0.113.9)", got)
	}
}

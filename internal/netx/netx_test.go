package netx

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestForceIPv4(t *testing.T) {
	saved := http.DefaultTransport.(*http.Transport).DialContext
	t.Cleanup(func() { http.DefaultTransport.(*http.Transport).DialContext = saved })
	ForceIPv4()
	// Server IPv4 tetap terjangkau.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))
	defer srv.Close()
	if _, err := http.Get(srv.URL); err != nil {
		t.Fatalf("IPv4 harus tetap jalan: %v", err)
	}
	// Server IPv6 tidak boleh dicoba (dial dipaksa tcp4).
	ln, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skip("IPv6 loopback tidak tersedia")
	}
	defer ln.Close()
	go http.Serve(ln, http.NotFoundHandler())
	_, err = http.Get("http://" + ln.Addr().String() + "/")
	if err == nil || !strings.Contains(err.Error(), "address") {
		t.Fatalf("koneksi IPv6 seharusnya ditolak dalam mode IPv4: %v", err)
	}
}

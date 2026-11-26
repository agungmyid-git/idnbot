package netx

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"strings"
	"time"
)

// TraceTelegramVerify memanggil getMe persis seperti verifikasi token di
// halaman Setup (POST JSON ke /bot<token>/getMe lewat transport bawaan) dan
// mencetak waktu tiap tahap — DNS, koneksi, TLS, kirim, balasan pertama —
// agar terlihat di tahap mana koneksi macet. Token tidak pernah dicetak.
func TraceTelegramVerify(w io.Writer, baseURL, token string, client *http.Client, label string) {
	redact := func(s string) string { return strings.ReplaceAll(s, token, "<token>") }
	fmt.Fprintf(w, "\n--- Uji verifikasi token — %s ---\n", label)
	start := time.Now()
	mark := func(stage string, extra ...any) {
		msg := fmt.Sprintf("%6.2f dtk  %s", time.Since(start).Seconds(), stage)
		if len(extra) > 0 {
			msg += " " + redact(fmt.Sprint(extra...))
		}
		fmt.Fprintln(w, msg)
	}
	trace := &httptrace.ClientTrace{
		GetConn:      func(hostPort string) { mark("mulai koneksi ke", hostPort) },
		DNSStart:     func(httptrace.DNSStartInfo) { mark("DNS mulai") },
		DNSDone:      func(i httptrace.DNSDoneInfo) { mark("DNS selesai", i.Addrs, " ", errStr(i.Err)) },
		ConnectStart: func(network, addr string) { mark("TCP mulai", network, " ", addr) },
		ConnectDone: func(network, addr string, err error) {
			mark("TCP selesai", network, " ", addr, " ", errStr(err))
		},
		TLSHandshakeStart: func() { mark("TLS mulai") },
		TLSHandshakeDone: func(cs tls.ConnectionState, err error) {
			issuer := ""
			if len(cs.PeerCertificates) > 0 {
				issuer = "issuer=" + cs.PeerCertificates[0].Issuer.CommonName
			}
			mark("TLS selesai", "proto=", cs.NegotiatedProtocol, " ", issuer, " ", errStr(err))
		},
		GotConn:              func(i httptrace.GotConnInfo) { mark("koneksi siap", "dipakai-ulang=", i.Reused) },
		WroteRequest:         func(i httptrace.WroteRequestInfo) { mark("permintaan terkirim", errStr(i.Err)) },
		GotFirstResponseByte: func() { mark("balasan pertama diterima") },
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodPost,
		baseURL+"/bot"+token+"/getMe", bytes.NewReader([]byte("{}")))
	if err != nil {
		mark("GAGAL membuat permintaan:", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		mark("GAGAL:", err)
		return
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	mark("SELESAI", resp.Proto, " ", resp.Status, " ", strings.TrimSpace(string(body)))
}

func errStr(err error) string {
	if err == nil {
		return ""
	}
	return "error=" + err.Error()
}

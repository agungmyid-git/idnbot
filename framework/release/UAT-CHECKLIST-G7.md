# Checklist UAT G7 — IDNBot v0.1
Tanggal: 23 November 2026. Penguji: pemilik (Agung) + Muse.

## Sudah teruji (oleh Muse, 23 Nov 2026)
- [x] Instalasi bersih: clone + build + run + chat (6,8 dtk, cache hangat).
- [x] Chat end-to-end + tool time_now (mock + smoke test).
- [x] Memori: simpan (`ingat:`), cari, koreksi, hapus (terverifikasi hilang).
- [x] Approval: tool berisiko ditahan, disetujui/ditolak via dashboard.
- [x] Scheduler: tugas terjadwal berjalan + laporan (mock channel).
- [x] Backup + restore end-to-end (data pulih utuh).
- [x] Rollback: biner G5 + backup G7 berjalan, data utuh.
- [x] Autentikasi: 401 tanpa/salah token, 200 token benar.
- [x] Metrik Prometheus: nilai nyata (task, biaya, memori, uptime).
- [x] Alert plafon 80%: dipanggil sekali per bulan (test).
- [x] Benchmark injeksi FR-022: 3/3 lulus.
- [x] govulncheck: no vulnerabilities found.
- [x] Panggilan live pertama (Ollama lokal, gratis): lihat
      `research-thread01/notes/baseline-ollama-live-2026-11-23.md`.
- [x] Repo GitHub terisi + CI hijau: snapshot push (3x, terakhir `601a94a`)
      + workflow CI (`f3db0b1`); run CI #1 HIJAU 2 mnt 3 dtk (COND-G3-001
      DITUTUP 23 Nov 2026 19:47 WIB).
- [x] Rate limit API live: 130 request cepat → 121× 200 + 9× 429 (sesuai
      desain burst 120 + isi ulang).
- [x] Biner strip: 28,5 MB → 19,5 MB (DEF-007 membaik; tetap dicatat low).
- [x] Uji E2E O-04 via API live (provider palsu, 24 Nov 2026): approval
      budget:continue → setujui → resume → selesai, total Rp2.002.
- [x] Keputusan retensi final (24 Nov 2026 06:15 WIB): memori tanpa
      auto-hapus, pesan 30 hari, task/audit/approval 90 hari, biaya 365
      hari — diimplementasikan + dites (COND-G6-001(a) DITUTUP).

## Menunggu pemilik
- [ ] Kanal Telegram live (kanal utama — keputusan pemilik 24 Nov 2026,
      menggantikan WhatsApp): buat bot di @BotFather, isi token + allowlist,
      kirim/terima pesan, approval via "setuju"/"tolak", terima laporan
      tugas terjadwal (COND-G5-001 dipenuhi lewat Telegram).
      WhatsApp tetap tersedia sebagai opsi, tidak diuji untuk rilis.
- [ ] Pesan VPS Pro + deployment nyata mengikuti `docs/DEPLOYMENT.md`.
- [ ] Pilihan plafon tugas kompleks O-04 (usulan di
      `prd/O-04-two-target-cost-proposal.md`).
- [ ] Uji instalasi oleh penguji non-teknis (FR-021, ≥80% ≤15 menit).

## Menunggu waktu (observasi awal)
- [ ] Pengukuran laporan terjadwal 99% selama 30 hari (FR-015).
- [ ] Uji jaringan 7 hari tanpa telemetri (FR-023).
- [ ] Baseline kualitas tier murah + biaya per task dengan provider nyata
      (O-05/O-06; butuh API key Vikey).

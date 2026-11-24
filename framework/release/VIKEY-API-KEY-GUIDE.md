# Panduan API Key Vikey (untuk baseline live tier berbayar)

**Tanggal:** 23 November 2026
**Kebutuhan:** COND-G6-001(b) — API key Vikey untuk panggilan live pertama
tier berbayar (tier 1–4) dan baseline biaya/kualitas (O-05/O-06).
Tanpa key ini, hanya tier 0 lokal (Ollama, gratis) yang pernah teruji live.

## Fakta Vikey (terverifikasi dari vikey.ai, 22 Nov 2026)

- Reseller/aggregator API model: satu key untuk 39 model; endpoint kompatibel
  OpenAI di `api.vikey.ai/v1`.
- **Pay as you go** (tanpa biaya bulanan): isi saldo via QRIS mulai Rp10.000.
- Token Plan Rp100.000/30 hari TIDAK dipilih sebagai utama (keputusan D-014:
  hybrid PAYG + direct).
- Contoh tarif PAYG: Luna input Rp1.080/1 jt token; Terra Rp5.400/Rp36.000.

## Langkah-langkah

1. Buka **vikey.ai**, login/daftar.
2. Isi saldo PAYG via QRIS — **Rp50.000 cukup untuk baseline** (baseline hanya
   butuh belasan–puluhan ribu rupiah; sisa saldo dipakai pemakaian biasa).
   Jangan beli Token Plan — yang dipakai jalur PAYG.
3. Buat **API key** baru di dashboard Vikey (beri nama mis. `idnbot`).
4. Serahkan key ke Muse lewat **formulir aman** (Secure Vault) — Muse akan
   mengirimkan tautan formnya saat Anda siap. **Jangan kirim API key lewat chat.**
5. Muse akan: simpan key sebagai `IDNBOT_VIKEY_API_KEY` → jalankan baseline
   live tier 1–4 (biaya tercatat per request) → laporkan biaya/kualitas aktual
   per tier → COND-G6-001(b) ditutup, O-05/O-06 terjawab.

## Keamanan

- Key hanya dipakai untuk panggilan API model dari Core IDNBot; tidak pernah
  ditulis di repo, log, atau memori.
- Bila key bocor/bermasalah, revoke dari dashboard Vikey dan buat yang baru —
  beri tahu Muse agar key lama diganti.
- Saldo PAYG tidak auto-renew; pengisian ulang manual kapan saja.

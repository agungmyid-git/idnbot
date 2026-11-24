# Peta Jalan v0.2: Dari Harness Pribadi ke Harness yang Berevolusi — DRAF

**Tanggal:** 23 November 2026
**Status:** DRAF — bukan scope yang disetujui. Diputuskan pemilik setelah v0.1
lulus G7 dan berjalan di VPS. Dokumen ini menjawab pertanyaan pemilik
("Mimpinya membangun harness. Apa ini ke arah sana?"): ya — v0.1 adalah
harness minimal yang bekerja; v0.2 adalah harness yang belajar dan bertambah
kemampuan sendiri.

## Di mana posisi v0.1 (harness minimal, sudah bekerja)

Loop agen + tool + memori + izin tak-terlewati + scheduler + gateway
multi-provider + audit + dashboard + WhatsApp + benchmark + metrik.
Terbukti end-to-end dengan model live (Ollama) dan CI hijau.

## Tonggak v0.2 (usulan urutan)

### M1 — Retrieval vektor (FR-014) + tutup DEF-001
- Tambah sqlite-vec untuk embedding memori/dokumen; retrieval gabungan
  FTS5 + vektor (hybrid) sehingga "apa pekerjaan saya?" menemukan fakta
  "pengembang perangkat lunak".
- Ukur ambang skala sqlite-vec (sisa O-08): pada berapa ribu memori FTS5
  saja tidak lagi cukup.
- Kriteria: benchmark memori 10 kasus ≥90% dengan model live.

### M2 — Skills Markdown (FR-011)
- Skill = berkas Markdown (nama, pemicu, langkah, tool yang diizinkan) yang
  dimuat Core; agen memilih skill yang relevan sebelum menjawab.
- Contoh awal: skill "ringkasan pagi" (berita + jadwal + pengingat),
  skill "cek tagihan".
- Kriteria: 3 skill bawaan bekerja end-to-end; skill baru cukup tambah berkas.

### M3 — REA v1: evaluasi + evolusi terkendali (Thread 07)
- REA (Research, Evaluation, Adaptation): tugas terjadwal yang menjalankan
  suite evaluasi (kualitas jawaban, biaya, latensi) tiap minggu, mencatat
  skor, dan mengusulkan perubahan (mis. pindah tier default) — **usulan
  tetap butuh persetujuan pemilik** sebelum diterapkan (evolusi terkendali,
  sesuai mandat).
- Kriteria: laporan evaluasi mingguan pertama terkirim; satu usulan adaptasi
  diproses lewat approval.

### M4 — Kanal Telegram (FR-025)
- Adopsi pola kanal WhatsApp (router + allowlist + approval via balasan).
- Kriteria: kirim/terima + approval dari Telegram terverifikasi live.

### M5 — Sandbox eksekusi kode (pelonggaran ADR-004)
- ADR-004 saat ini: tanpa eksekusi kode arbitrer di v0.1. v0.2 mengevaluasi
  sandbox (proses terisolasi + batas resource + tanpa jaringan + allowlist
  path) untuk tool "jalankan skrip" — prasyarat harness coding agent.
- Keputusan masuk/tidaknya sandbox di v0.2 diambil terpisah dengan tinjauan
  keamanan; default tetap TOLAK bila ragu.
- Kriteria (bila disetujui): skrip berbahaya tertahan; skrip aman berjalan
  dalam batas.

### M6 — Pengerasan lanjutan
- DEF-005: token auth jamak/rotasi (ganti token tanpa restart).
- DEF-007: perkecil biner (evaluasi dependensi whatsmeow/protobuf).
- CI: naikkan actions/checkout v4→v5, setup-go v5→v6 (hapus peringatan
  Node.js 20 deprecated) — butuh browser pemilik karena file workflow
  tidak bisa ditulis via API.

## Yang TIDAK berubah di v0.2

- Satu proses Go, satu SQLite; tanpa telemetri; approval tak-terlewati;
  tanpa eksekusi finansial live tanpa persetujuan per aksi; plafon biaya
  tetap mengikat; data sensitif tidak ke provider tanpa ZDR.

## Ketergantungan ke v0.1

M1–M6 menunggu: G7 lulus (deployment + observasi), baseline live tier
berbayar (API key Vikey), dan keputusan pemilik atas scope v0.2 ini.

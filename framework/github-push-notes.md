> **Arsip.** Catatan saat repositori pertama kali diunggah (23 Nov 2026).

# Catatan push GitHub IDNBot

**Repo:** `github.com/agungmyid-git/idnbot` (privat, dibuat pemilik 23 Nov 2026 19:15 WIB)
**Pengaturan (keputusan pemilik 23 Nov 2026 19:38 WIB):** Muse yang mengurus semua
push ke GitHub — pemilik tidak perlu menjalankan git. Setiap selesai satu tonggak
(gate / versi framework), Muse push snapshot terbaru. Jangan minta pemilik push manual
kecuali jalur Muse benar-benar buntu.

## Cara push (snapshot push via konektor GitHub)

- Perintah: `/opt/hatch/bin/github push-files` dengan manifest dari
  `git ls-files --cached --others --exclude-standard -z` (lihat
  `/opt/hatch/connectors/github/references/snapshot-push.md`).
- Satu snapshot = SATU commit squash di GitHub; riwayat commit lokal TIDAK ikut
  naik (disampaikan ke pemilik 23 Nov 2026). Pesan commit menyebut commit lokal
  yang menjadi dasar snapshot (mis. "snapshot dari commit lokal 192ea0b").
- Catatan sinkronisasi: `~/workspace/idnbot.muse-github-snapshot-sync.json`
  (di samping direktori sumber, JANGAN di dalam repo).
- Batas: ≤2.000 berkas, ≤16 MiB UTF-8.

## Pengecualian penting: file workflow CI

**GitHub App Muse TIDAK punya izin `workflows`.** Manifest yang memuat
`.github/workflows/ci.yml` ditolak 403 "Resource not accessible by integration"
pada pembuatan tree (terbukti 23 Nov 2026: gagal dengan workflow, berhasil
tanpa workflow). Maka:

- **Selalu kecualikan `.github/workflows/ci.yml` dari manifest snapshot.**
- File workflow ditambahkan/diubah lewat browser (Chrome pemilik, login sebagai
  agungmyid-git) di halaman web GitHub, atau oleh pemilik sendiri.
- Bila `ci.yml` berubah di repo lokal, sinkronkan manual lewat browser — JANGAN
  diam-diam menganggap workflow di GitHub sudah sama dengan yang lokal.

## Riwayat push

| Tanggal | Commit GitHub | Dasar lokal | Isi |
|---------|---------------|-------------|-----|
| 23 Nov 2026 19:42 WIB | `e51824f` | `192ea0b` | v0.1-rc1 + persiapan G7, 50 berkas (tanpa ci.yml) |
| 23 Nov 2026 19:44 WIB | `f3db0b1` | — (via browser Chrome pemilik) | `.github/workflows/ci.yml` lewat web UI — isi terverifikasi sama dengan lokal |
| 23 Nov 2026 19:47 WIB | — | — | **Run CI #1 SUKSES (hijau)**, 2 mnt 3 dtk (job build 1 mnt 57 dtk); Format, Vet, Build, Test semua lolos. **COND-G3-001 DITUTUP.** Satu peringatan non-gagal: Node.js 20 deprecated (actions dipaksa ke Node.js 24). |
| 23 Nov 2026 ~20:12 WIB | `2d8e3ae` | `89f2178` | Snapshot ke-2: tambah `internal/store/throughput_test.go` (benchmark O-08), 51 berkas (tanpa ci.yml). Push ini memicu run CI baru — hasilnya belum diverifikasi (butuh browser; laptop pemilik tutup). |
| 23 Nov 2026 ~21:15 WIB | `601a94a` | `76a6d5d` | Snapshot ke-3: tutup DEF-004 (rate limit API) + DEF-006 (izin berkas sesi WA), 53 berkas (tanpa ci.yml). Run CI dari push ini juga belum diverifikasi (butuh browser). |
| 23 Nov 2026 ~21:35 WIB | `0611805` | `f2aacf7` | Snapshot ke-4: strip biner rilis (28,5 MB → 19,5 MB), 53 berkas (tanpa ci.yml). Run CI dari push ini juga belum diverifikasi (butuh browser). |
| 23 Nov 2026 ~21:50 WIB | `0da2de7` | `d721584` | Snapshot ke-5: O-04 dua target biaya (plafon kompleks Rp1.500, opsi A) + approval budget:continue, 53 berkas (tanpa ci.yml). Run CI dari push ini juga belum diverifikasi (butuh browser). |
| 24 Nov 2026 ~06:20 WIB | `79b0853` | `77605ea` | Snapshot ke-6: retensi final (tutup COND-G6-001a), 53 berkas (tanpa ci.yml). Run CI dari push ini juga belum diverifikasi (butuh browser). |

Catatan: riwayat GitHub juga memuat commit `877b6a7` "Initial commit" di bawah
snapshot — kemungkinan pemilik menambahkan README lewat web UI antara pengecekan
repo kosong (19:17 WIB) dan push snapshot (19:42 WIB). Tidak berpengaruh: snapshot
menimpa README dengan versi repo, dan isi repo terverifikasi benar.

## Verifikasi Actions

Tidak ada tool MCP untuk workflow runs. Status CI dicek lewat browser di
`https://github.com/agungmyid-git/idnbot/actions`.

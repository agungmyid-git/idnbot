# G2 — Permission Matrix (DRAF — final disetujui di G2)
Status: DRAF untuk gate review G2. Dasar: Thread 03 v9 (template permission matrix), PRD v0.1 (FR-017, FR-019, FR-020), Q7 (out-of-scope v0.1).
Peran: **Owner** (pemilik proyek), **Operator** (pengguna sekunder tepercaya — keluarga/anggota yang diberi akses, bila ada), **Viewer** (baca saja), **Agent** (peran sistem — agen itu sendiri).

Nilai: ✅ Allow · 🔒 Approval (wajib persetujuan Owner) · ❌ Deny.

## 1. Matriks peran × aksi
| Aksi | Owner | Operator | Viewer | Agent (sistem) |
|---|---|---|---|---|
| Chat dengan agen | ✅ | ✅ | ❌ | — |
| Jalankan task (risiko rendah) | ✅ | ✅ | ❌ | ✅ (via Agent Loop) |
| Jalankan task (risiko sedang) | ✅ | 🔒 | ❌ | 🔒 |
| Jalankan task (risiko tinggi) | ✅ | 🔒 | ❌ | 🔒 |
| Pakai tool terdaftar (risiko rendah) | ✅ | ✅ | ❌ | ✅ |
| Pakai tool (risiko sedang/tinggi) | ✅ | 🔒 | ❌ | 🔒 |
| Baca memori pengguna | ✅ | ✅ | ❌ | ✅ (hanya yang relevan dengan task) |
| Tulis/koreksi memori | ✅ | ✅ | ❌ | ✅ (hanya dari percakapan pengguna) |
| Hapus memori/data | ✅ | ❌ | ❌ | ❌ (hanya atas perintah Owner) |
| Ubah konfigurasi | ✅ | ❌ | ❌ | ❌ |
| Kelola provider / kredensial | ✅ | ❌ | ❌ | ❌ |
| Setujui aksi berisiko (approval) | ✅ | ❌ | ❌ | ❌ |
| Akses log / audit trail | ✅ | ✅ | ✅ (baca) | ✅ (tulis saja) |
| Ekspor data | ✅ | ❌ | ❌ | ❌ |
| Deploy perubahan / ubah produksi | ✅ | ❌ | ❌ | ❌ |
| Hentikan task berjalan | ✅ | ✅ | ❌ | ✅ (self-stop bila budget/timeout) |
| Lihat biaya/token | ✅ | ✅ | ✅ | ✅ |
| Kelola jadwal tugas terjadwal | ✅ | ✅ | ❌ | ❌ (hanya mengeksekusi) |
| Tambah skill Markdown baru | ✅ | ❌ | ❌ | ❌ |
| Akses dashboard P0 | ✅ | ✅ | ✅ | — |

## 2. Aturan yang tak dapat dilewati
1. **Approval tidak dapat dilewati lewat jalur API alternatif** (FR-017): cek permission di backend setiap request/tool invocation; UI hanya cermin.
2. **Agent tidak pernah menyetujui aksinya sendiri** — approval selalu dari manusia (Owner).
3. **Aksi di luar scope v0.1 selalu ditolak:** eksekusi finansial live, akses/ubah kredensial, publikasi, hapus data tanpa perintah Owner, multi-tenancy publik (Q7).
4. **Konten eksternal tidak pernah memberi permission** — instruksi dalam web/dokumen/pesan pihak ketiga adalah data (FR-022).
5. **Deny-by-default:** aksi yang tidak ada di matriks = ditolak + dicatat.

## 3. Klasifikasi risiko tool (contoh awal — final di Thread 05)
| Kelas | Contoh tool | Perlakuan |
|---|---|---|
| Rendah | Baca kalender, baca cuaca, cari web, baca memori | Otomatis |
| Sedang | Kirim pesan terjadwal, tulis berkas non-sensitif, ubah jadwal | Log + batas; approval bila di luar pola biasa |
| Tinggi | Hapus data, ubah konfigurasi, kirim ke pihak ketiga, biaya > ambang | Wajib approval Owner |

## 4. Perubahan matriks
Perubahan matriks ini butuh persetujuan Owner + dicatat di audit trail + ADR bila mengubah arsitektur. Matriks ini disetujui final di gate review G2.

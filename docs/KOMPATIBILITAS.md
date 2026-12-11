## Kebijakan kompatibilitas IDNBot

> English version: [en/COMPATIBILITY.md](en/COMPATIBILITY.md)

Tujuannya sederhana: **memperbarui IDNBot tidak boleh merusak data atau
pengaturan yang sudah ada.** Mulai v1.0, aturan di bawah ini menjadi janji
untuk seluruh seri 1.x.

### Nomor versi

`MAYOR.MINOR.PATCH` (lihat [CHANGELOG](../CHANGELOG.md)):

- **PATCH** — perbaikan; tidak ada perubahan format.
- **MINOR** — fitur baru; format lama tetap terbaca dan dimigrasikan otomatis.
- **MAYOR** — boleh ada perubahan yang tidak kompatibel, selalu dengan
  migrasi otomatis dan catatan di CHANGELOG.

### Yang dijaga

| Bagian | Versi format | Aturan |
|---|---|---|
| Database `idnbot.db` | `schema_version` (sekarang **21**) | Migrasi otomatis maju saat start. Database dari IDNBot yang **lebih baru** ditolak (tidak dibuka) agar tidak rusak. |
| Pengaturan `idnbot.config.json` | `config_version` (sekarang **2**) | Berkas lama dimigrasikan otomatis (v2: token & API key dienkripsi dengan kunci di `idnbot.key`; salinan `.bak` tanpa enkripsi sengaja tidak dibuat — untuk kembali ke versi lama pakai cadangan `.zip`). Berkas dari versi lebih baru ditolak dan **tidak pernah ditimpa**. Kolom baru yang opsional tidak menaikkan versi. |
| Cadangan `.zip` | `manifest.json` + skema database | Cadangan dari versi lama selalu bisa dipulihkan. Cadangan dari versi lebih baru ditolak saat diperiksa — sebelum ada data yang diganti. |
| Environment variable `IDNBOT_*` | — | Nama dan arti tidak diubah dalam satu versi MAYOR; yang usang tetap dibaca minimal satu versi MINOR dengan peringatan di log. |
| API `/api/v1` | — | Endpoint dan kolom JSON yang ada tidak dihapus atau diubah artinya dalam 1.x; kolom baru boleh ditambahkan. |
| Skill `SKILL.md` | — | Front matter `name`, `description`, `triggers`, `tools` tetap didukung; kunci yang tidak dikenal diabaikan. |

### Turun versi (downgrade)

Kembali ke versi lama dengan data dari versi yang lebih baru **tidak
didukung** — IDNBot lama akan menolak menyala dengan pesan yang jelas.
Caranya: pulihkan cadangan yang dibuat oleh versi lama itu (setiap pemulihan
dan pembaruan didahului cadangan pengaman).

### Untuk pengembang

- Mengubah tabel database: tambahkan langkah `migrateVN` di
  `internal/store/store.go` dan naikkan `LatestSchema`.
- Mengubah arti/bentuk kolom pengaturan: naikkan `ConfigVersion` dan tambahkan
  langkah di `migrateFile` (`internal/config/file.go`).
- Menambah pesan galat untuk dashboard: tambahkan terjemahannya di
  `internal/i18n/catalog.go` — `TestCoverage` gagal bila lupa.

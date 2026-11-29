# CHANGELOG-v7.md — Perubahan Framework v7.0
Tanggal: 22 November 2026. Dasar: v6.0 + hasil riset Thread 01 (22 Nov 2026) + keputusan pemilik proyek 22 Nov 2026 (23.38–23.41 WIB).

## Ringkasan
v7 mengintegrasikan hasil riset Thread 01 ke dalam framework — bukan sebagai lampiran, melainkan ke batang tubuh thread terkait — beserta koreksi atas laporan riset, audit ekosistem agen Go yang menutup kesenjangan riset, dan tiga keputusan baru (D-011, D-012, D-013). Pemicu utama: pemilik proyek menolak dua asumsi draf riset — platform Contabo dan angka plafon Rp150.000/bln yang dikarang tim riset — dan memilih VPSHosting.id.

## Perubahan per thread
- **Thread 00:** keputusan baru D-011 (platform VPSHosting.id VPS Pro), D-012 (larangan mengarang angka anggaran), D-013 (ADR-001 diusulkan); risiko baru R-11 (IPv4 VPSHosting.id belum terverifikasi), R-12 (ekosistem agen Go masih muda); seksi "Status proyek (22 November 2026)"; roadmap G0→G1 diperbarui (riset Thread 01 selesai; baseline menyusul); catatan penarikan angka Rp150.000/bln di bagian anggaran.
- **Thread 01:** hasil riset dicatat selesai (4 trek, 200 sumber, artefak di `research-thread01/`); koreksi K-01–K-05 atas laporan riset; audit ekosistem agen Go (Referensi F, Eino, Google ADK Go, Genkit Go, GoAI SDK, dll.) yang menyelesaikan ketegangan Python/TS vs Go; deliverables ditaut ke artefak riset.
- **Thread 02:** tabel status jawaban discovery Q1–Q8 (Q5 answered via D-011; Q6 open via D-012; sisanya draf provisional); catatan hasil riset pada target biaya Rp500/task + usulan dua target (belum diputuskan).
- **Thread 03:** ADR-001 diusulkan (D-013); ADR-005 diisi platform deployment v0.1 (VPSHosting.id VPS Pro) beserta catatan bandwidth yang jujur (hemat bandwidth berlaku untuk trafik user-facing, bukan trafik API model) dan verifikasi IPv4 yang terbuka.
- **Thread 04:** environment support policy diisi (VPS Pro utama, STB best effort); toolchain mencatat Go (ADR-001 diusulkan).
- **Thread 05:** seksi bahasa/runtime Core (Go tanpa framework orkestrasi berat; fallback GoAI SDK → Eino; Referensi F ditolak).
- **Thread 06:** hanya header versi (isi tidak berubah).
- **Thread 07:** daftar pantau awal REA (repo agen Go, rilis Referensi D, harga provider, harga VPSHosting.id, lisensi Referensi A); paket handover Thread 01 dicatat.
- **Thread 08:** target deployment v0.1 (VPS Pro) + verifikasi pra-deploy (IPv4, distro/snapshot, smoke test).
- **TEMPLATES.md:** baris VPS di T11 memakai harga nyata terverifikasi (VPSHosting.id VPS Pro Rp32.000/bln) menggantikan angka contoh Rp150.000; total Rp1.632.000; catatan bahwa baris lain tetap contoh dan plafon Q6 ditetapkan pemilik (D-012).
- **IMPLEMENTATION-CHECKLIST-v7.md:** item riset Thread 01 APPROVED dengan bukti; Q5 APPROVED (D-011); Q6 OPEN (D-012); item baru (verifikasi IPv4, order VPS Pro, pengukuran baseline); status board diperbarui (EX-001/EX-002 IN PROGRESS; EX-010/EX-011 baru).
- **README-INDEX-v7.md:** indeks 24 berkas; urutan penggunaan diperbarui (riset selesai, discovery menyusul).

## Koreksi atas laporan riset (K-01–K-05, detail di Thread 01)
- **K-01:** Referensi A 64 MB adalah lantai startup (cold start 9–68 detik; vendor: "Do not deploy at the floor"), bukan RAM kerja.
- **K-02:** Asumsi platform Contabo dihapus; diganti D-011 (VPSHosting.id).
- **K-03:** Angka plafon Rp150.000/bln ditarik; Q6 kembali OPEN (D-012).
- **K-04:** Versi Referensi D yang benar v0.4.2 (21 Nov 2026), bukan v0.4.1.
- **K-05:** Harga flagship GPT-6 Astra bertentangan antar-sumber ($8/$40 vs $10/$50) — verifikasi ulang di baseline.

## Konflik yang diselesaikan
- **Python/TS vs Go (ketegangan riset):** diselesaikan ke arah Go tanpa framework berat (D-013). Library orkestrasi Python/TS tidak dapat dipakai in-process di Core Go; audit Go menunjukkan framework Go yang ada berat (Referensi F 170+ dependensi) atau muda — sehingga agent loop ditulis langsung di atas klien HTTP, dengan tangga fallback GoAI SDK → Eino. ADR-001 berstatus DIUSULKAN dan dikunci setelah baseline footprint.
- **Platform target:** Contabo (asumsi draf) vs VPSHosting.id (keputusan pemilik) — dimenangkan VPSHosting.id (D-011). Perbandingan jujur: VPS Pro Rp32.000/bln jauh lebih murah sebagai pengeluaran bulanan daripada Contabo ±$5,49 (~Rp100.000), dibayar rupiah via QRIS, server Jakarta; klaim "lebih murah" berlaku untuk pengeluaran bulanan, bukan per-unit-resource (Contabo dikenal murah per-resource) — dan tidak diklaim sebaliknya di dokumen ini.
- **Angka anggaran karangan vs kekosongan:** draf riset mengarang Rp150.000/bln; v7 memilih kekosongan yang jujur (OPEN + worksheet T11) lewat D-012.

## Audit konsistensi v7
- Semua header versi thread (00–08) + TEMPLATES menyebut 7.0 dan menggambarkan perubahan v7 sendiri.
- Referensi silang diperiksa: D-011 disebut di Thread 00, 01 (K-02), 02 (Q5), 03 (ADR-005), 04 (support policy), 07 (daftar pantau), 08 (target deployment), TEMPLATES (T11), checklist v7, README v7. D-012 disebut di Thread 00, 01 (K-03), 02 (Q6), TEMPLATES (T11), checklist v7, README v7. D-013/ADR-001 disebut di Thread 00, 01 (audit Go), 03 (ADR), 04 (toolchain), 05 (runtime), 07 (daftar pantau), checklist v7.
- Angka VPSHosting.id konsisten di semua dokumen: Pro 2 vCPU / 4 GB / 60 GB NVMe, Rp32.000/bln (Rp27.200/bln 12 bulan); Bisnis 4/8/100, Rp61.000/bln; IP dedicated +Rp20.000/bln (add-on); QRIS +0,7%. Sumber: vpshosting.id, diakses 22 Nov 2026.
- T11: total dihitung ulang (Rp500.000 + Rp1.000.000 + Rp32.000 + Rp100.000 = Rp1.632.000).
- Tidak ada referensi "Contabo" sebagai platform target di framework v7 (Contabo hanya disebut sebagai pembanding di D-011, sebagai asumsi yang ditarik di Thread 01 K-02, dan di changelog ini).
- Paket: 24 berkas; `SHA256SUMS.txt` dibuat ulang dan mencakup semua berkas kecuali dirinya sendiri.

## Isu yang masih terbuka
- Jawaban discovery Q1–Q4, Q7–Q8 (draf provisional menunggu konfirmasi pemilik); Q6 OPEN — pemilik menetapkan plafon sebelum G1.
- Verifikasi IPv4 publik VPSHosting.id (R-11) sebelum order.
- ADR-001 berstatus DIUSULKAN — dikunci setelah baseline footprint.
- Pengukuran baseline langsung (footprint Referensi D dkk., kualitas tier murah, biaya per task) — menunggu Q4 + VPS target.
- Lisensi/distribusi IDNBot belum diputuskan (wajib sebelum G1).
- Sinyal pemeliharaan Referensi F bertentangan antar-sumber (DZone vs Model Moot) — tidak memengaruhi keputusan karena Referensi F ditolak atas dasar bobot dependensi; verifikasi ulang hanya bila dipertimbangkan kembali.
- Harga model berubah cepat — tarif di laporan riset berlaku per tanggal akses (22 Nov 2026) dan wajib diverifikasi ulang di baseline.

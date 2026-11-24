# CHANGELOG — IDNBot Framework v5.0
Tanggal: 22 November 2026
Basis: IDNBot Framework v4.0 (14 berkas; ZIP sumber diverifikasi dapat dibuka dan CRC-valid).
Jenis perubahan: penyempurnaan substansi dan konsistensi; bukan perubahan keputusan produk yang belum dijawab.

## Perubahan utama
1. **Governance/gate:** menambahkan status gate PASS / PASS WITH CONDITIONS / FAIL, persyaratan owner+tenggat untuk kondisi, larangan meluluskan blocker/critical, dan definisi bukti yang dapat diperiksa.
2. **Budget discovery:** menyelesaikan ambiguitas Q6. Q6 boleh provisional, tetapi angka plafon API bulanan wajib tersedia sebelum G1; perilaku saat limit tercapai harus ditentukan.
3. **Research/benchmark:** menambahkan fairness rules, pemisahan bukti vendor vs eksperimen internal, raw evidence, tanggal harga, dan larangan rekomendasi tanpa hard-gate evidence.
4. **PRD/measurement:** memperjelas definisi task success dan pemisahan biaya variabel task dari biaya tetap infrastruktur.
5. **Security architecture:** menambahkan security baseline minimum v0.1 untuk authentication, authorization, secrets, network, execution, data, updates, abuse controls, audit, dan recovery.
6. **Platform support:** mewajibkan platform utama yang diuji dan membedakan supported dari best-effort; ARM64/x86_64 diuji terpisah bila masuk scope.
7. **Core safety:** memperjelas task state transitions, approval binding, approval invalidation bila payload berubah, idempotency, dan pemeriksaan permission tepat sebelum side effect.
8. **Budget race safety:** menambahkan atomic/reserved budget accounting untuk mencegah task paralel melewati limit.
9. **UX privacy:** memperjelas larangan menampilkan secrets, chain-of-thought, dan data personal yang tidak relevan.
10. **REA integrity:** menambahkan source integrity, benchmark contamination/drift controls, serta metadata lifecycle model/provider.
11. **Release QA:** membatasi pengujian fitur multi-agent/REA berdasarkan scope rilis dan menetapkan kondisi yang memblokir release.
12. **Execution:** menambahkan `IMPLEMENTATION-CHECKLIST-v5.md` sebagai checklist G0–G7, engineering DoD, dan status board.

## Keputusan yang sengaja TIDAK dibuat
- Persona, distribusi pribadi/publik, tiga use case, platform target, bahasa UI, dan anggaran aktual tidak diisi atas nama pemilik proyek.
- Bahasa/runtime, database, sandbox, deployment topology, observability, lisensi produk, dan angka acceptance final tetap menunggu riset/ADR/approval.
- Tidak ada klaim bahwa IDNBot sudah diimplementasikan, aman secara teruji, patuh hukum, atau memenuhi target performa.

## Validasi paket
- ZIP sumber v4 berhasil diekstrak dan `testzip()` tidak menemukan kerusakan.
- Seluruh 9 thread kerja memiliki penanda versi framework v5.0.
- README v5 mencantumkan seluruh file kerja dan arsip.
- Referensi lintas dokumen diperiksa secara otomatis; temuan akhir dicatat pada proses pembuatan paket.

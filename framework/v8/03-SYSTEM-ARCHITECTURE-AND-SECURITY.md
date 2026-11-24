# Thread 03 — System Architecture & Security
Versi 8.0 — 23 November 2026. Perubahan v8: ADR-001 berstatus DITERIMA (dikunci dari baseline 23 Nov 2026, D-013 Berlaku); ADR-003 diamendemen (Vikey.ai PAYG sebagai provider utama tier menengah, D-014); R-11 ditutup (IPv4 terverifikasi: port forwarding, add-on +Rp20.000/bln, mulai tanpa add-on); risiko reseller R-13 dicatat.

## Mandat
Mengubah PRD menjadi arsitektur modular, kontrak antarkomponen, aliran data, deployment topology, dan kontrol keamanan.

## Prinsip
Modular, ringan, provider-agnostic, core tidak bergantung dashboard, least privilege, observable, testable, upgradeable, reversible. Hindari komponen tanpa kebutuhan.

## Komponen untuk dirancang
Core runtime/agent loop; session/task manager; model gateway/adapters/router; tool dan skill registry; controlled tool execution; memory/context/retrieval; Token Efficiency Engine interface; scheduler/event; multi-agent orchestration; policy/permission/approval/audit; REA interface; API; storage/config/secrets; logs/metrics/tracing.

### Kepemilikan interface
- **Token Efficiency Engine interface:** dimiliki Thread 05 (implementasi), disempurnakan Thread 07 (strategi). Perubahan interface butuh persetujuan kedua thread.
- **REA interface:** dimiliki Thread 07; Thread 05 hanya mengonsumsi kontraknya.
- **Kontrak API/event:** berversi (SemVer untuk API publik; perubahan breaking menaikkan major dan dicatat di changelog + ADR).

### Kontrak antarmodul
Untuk setiap interface dokumentasikan: pemilik, consumer, schema request/response/event, error codes, timeout, retry semantics, idempotency, auth/permission context, versioning, compatibility policy, dan contract tests. Dilarang mengandalkan struktur internal modul lain secara langsung.

## Desain alur
Sequence diagram untuk chat, routing/fallback, retrieval, tool execution, delegation, scheduled jobs, approval, provider failure, REA proposal, dan rollback.

## Trust boundaries
Gambarkan batas kepercayaan minimal antara: pengguna dan API; Core dan provider eksternal; Core dan tool/skill; proses utama dan sandbox; dashboard dan API; data pengguna dan telemetry; REA research sources dan environment eksperimen. Semua konten dari web, file, email, tool, atau skill eksternal dianggap data tidak tepercaya sampai divalidasi.

## Data architecture
Entity/relasi; schema versioning; migrations; isolation; retention; export/delete; encryption; backup/restore.

### Klasifikasi data
Klasifikasikan data: public, internal, confidential, personal data, secret/credential. Untuk setiap kategori tetapkan lokasi, enkripsi, akses, logging/redaction, retensi, ekspor, penghapusan, dan backup. Jangan menulis secret atau konten pribadi lengkap ke log. Template tabel klasifikasi beserta baris contoh: `TEMPLATES.md` (T9).

### Retensi per kategori
Jangan menerapkan angka retensi generik ke semua data. Buat tabel per jenis data (audit/security log, operational log, task history, attachment, memory, credentials, backup) dan tentukan tujuan, dasar, periode, penghapusan, serta pengecualian. Retensi backup harus selaras dengan proses penghapusan data dan pemulihan. Angka retensi v2 (30/90 hari) kini berstatus **contoh ilustratif** di TEMPLATES.md (T9), bukan kebijakan.

### Privasi
Patuhi UU PDP — data pribadi hanya dikumpulkan seperlunya, dapat diekspor dan dihapus penuh oleh pemiliknya, dan tidak dipakai untuk tujuan lain tanpa persetujuan. Catatan UU PDP adalah checklist kepatuhan yang perlu ditinjau sesuai konteks pemrosesan; dokumen ini bukan pernyataan bahwa sistem otomatis telah patuh hukum.

## Security/threat model
Ancaman: prompt injection, privilege escalation, secret leakage, unauthorized access, exfiltration, malicious skill/dependency, unsafe code execution, resource exhaustion, runaway loop, autonomous production change.
Mitigasi: authentication, RBAC, allowlist, sandbox, egress controls, secret manager, rate/budget limits, audit, approval gate, dependency scanning, incident response.

### Opsi teknologi sandbox — untuk dievaluasi di Thread 01/03
Kandidat (pilih satu sebagai default v0.1, catat di ADR): proses OS terisolasi dengan batas resource; container (Docker/Podman); runtime khusus (mis. Deno/VM sandbox untuk kode); tanpa eksekusi kode di v0.1 (hanya tool allowlist). Kriteria pilih: keamanan, overhead resource, kompleksitas, dan portabilitas ke platform target (Q5). **Aturan keputusan:** pilih sandbox berdasarkan threat model dan platform target. Bila isolasi memadai tidak dapat dicapai pada platform minimum, nonaktifkan eksekusi kode arbitrer pada v0.1 dan gunakan tool allowlist dengan input/output schema.

### Template permission matrix
Matriks peran × aksi dengan nilai Allow/Deny/Approval. Peran awal (usulan): Owner, Operator, Viewer, Agent (peran sistem). Aksi mencakup: jalankan task, pakai tool X, baca memori, ubah konfigurasi, kelola provider/kredensial, setujui aksi, akses log/audit, ekspor/hapus data, deploy perubahan. Matriks final disetujui di G2.

### Security baseline minimum v0.1
Kontrol berikut menjadi baseline desain, kecuali ada ADR dan risk acceptance yang sah:
1. **Authentication:** tidak ada endpoint administrasi/API sensitif yang terbuka tanpa autentikasi; kredensial default dilarang; sesi/token memiliki masa berlaku dan mekanisme pencabutan.
2. **Authorization:** deny-by-default; cek permission dilakukan di backend pada setiap request/tool invocation, bukan hanya menyembunyikan tombol di UI.
3. **Secrets:** simpan di secret store/OS-protected store; redaksi dari log, error, telemetry, dan export; dukung rotasi dan pencabutan.
4. **Network:** TLS untuk akses jaringan; bind ke localhost/private interface secara default; egress dibatasi untuk tool/sandbox sesuai kebutuhan.
5. **Execution:** kode arbitrer nonaktif secara default sampai isolasi teruji; tool allowlist dengan schema, timeout, output cap, dan permission.
6. **Data:** enkripsi in-transit; enkripsi at-rest untuk data sensitif sesuai kemampuan platform; pisahkan data pengguna/tenant; audit akses dan perubahan.
7. **Updates:** dependency dipin dan dipindai; artefak rilis memiliki checksum; perubahan keamanan dan migration memiliki prosedur rollback.
8. **Abuse controls:** rate limit, concurrency limit, task timeout, token/cost budget, serta batas ukuran input/output.
9. **Audit:** catat actor, aksi, target, waktu, hasil, dan correlation ID; jangan menyimpan secret atau chain-of-thought privat.
10. **Recovery:** backup terenkripsi, akses terbatas, restore diuji, dan prosedur respons insiden tersedia.

Kontrol ini adalah baseline desain dan test requirement, bukan klaim bahwa implementasi sudah aman. Pengecualian harus dicatat di ADR/risk register dengan alasan, dampak, kompensasi, pemilik, dan tanggal kedaluwarsa.

### Pemetaan ancaman → kontrol baseline
Setiap ancaman di threat model harus tertaut ke sedikitnya satu kontrol baseline. Bila sebuah ancaman tidak memiliki kontrol, itu adalah celah desain yang harus ditutup sebelum G2.

| Ancaman | Kontrol baseline utama | Kontrol pendukung |
|---|---|---|
| Prompt injection | 5. Execution (allowlist + schema) | 2. Authorization (approval aksi konsekuensial), 9. Audit |
| Privilege escalation | 2. Authorization (deny-by-default, cek backend) | 9. Audit |
| Secret leakage | 3. Secrets (store, redaction, rotasi) | 9. Audit (tanpa secret di log), 6. Data |
| Unauthorized access | 1. Authentication | 2. Authorization |
| Exfiltration | 4. Network (egress dibatasi) | 6. Data (isolasi, audit akses), 3. Secrets |
| Malicious skill/dependency | 7. Updates (pin + scan) | 5. Execution (sandbox/allowlist) |
| Unsafe code execution | 5. Execution (kode arbitrer nonaktif default) | 8. Abuse controls |
| Resource exhaustion | 8. Abuse controls (rate/concurrency/timeout/budget) | 9. Audit |
| Runaway loop | 8. Abuse controls (timeout, budget) | 9. Audit |
| Autonomous production change | 2. Authorization (approval gate) | 9. Audit, 7. Updates (prosedur rollback) |

## Otonomi
Risiko rendah boleh otomatis sesuai policy; risiko menengah memakai batas/log; risiko tinggi wajib approval. Perubahan produksi, penghapusan data, biaya, publikasi, dan kredensial dikendalikan. Tidak ada self-rewrite produksi tanpa review, test, approval, versioning, rollback.

## ADR — Architecture Decision Records
Setiap keputusan arsitektur penting dicatat sebagai ADR dengan format: `ADR-NNN | tanggal | judul | konteks | keputusan | konsekuensi | status (diusulkan/diterima/ditolak/digantikan)`. Contoh terisi: `TEMPLATES.md` (T2). Indeks awal (diisi selama Thread 03):
- ADR-001: Bahasa/runtime utama — DITERIMA (D-013 Berlaku): Go; tanpa framework orkestrasi berat; agent loop langsung di atas klien HTTP OpenAI-compatible; fallback GoAI SDK → Eino; Referensi F ditolak. Dikunci dari baseline 23 Nov 2026 (Go 8 ms / 5,7 MB; Referensi D 4,2 dtk melanggar target startup). Detail: Thread 01 (audit ekosistem agen Go + baseline lanjutan); `adr/ADR-001.md`.
- ADR-002: Database & storage
- ADR-003: Model gateway & strategi routing — diamendemen D-014 (23 Nov 2026): Vikey.ai PAYG provider utama tier menengah (OpenAI-compatible, QRIS); API langsung sebagai fallback; Token Plan tidak dipilih sebagai jalur utama. Detail: `adr/ADR-003.md`.
- ADR-004: Teknologi sandbox eksekusi tool/kode
- ADR-005: Deployment topology & packaging — VPSHosting.id VPS Pro (D-011); lihat "Platform deployment v0.1" di bawah.
- ADR-006: Observability stack (logging/metrics/tracing)

### Platform deployment v0.1 (D-011)
| Aspek | VPSHosting.id VPS Pro (terverifikasi 22 Nov 2026, vpshosting.id) |
|---|---|
| vCPU / RAM / NVMe | 2 core / 4 GB / 60 GB |
| Harga | Rp32.000/bln (Rp27.200/bln bila bayar 12 bulan); QRIS +0,7%; tanpa biaya setup |
| Lokasi | Jakarta; latensi ±8 ms di Jawa (klaim vendor) |
| Bandwidth | Unlimited (klaim vendor) |
| Eskalasi | VPS Bisnis: 4 core / 8 GB / 100 GB, Rp61.000/bln — bila model lokal butuh RAM lebih |
| Sekunder | STB/server rumah — best effort |

Catatan bandwidth (jujur): server Jakarta membuat trafik pengguna Indonesia (chat/WhatsApp/dashboard) tetap domestik via peering lokal dan latensinya rendah; trafik API model ke provider luar negeri tetap internasional — klaim "hemat bandwidth" berlaku untuk trafik user-facing, bukan trafik model.

Terbuka: — (R-11 TERTUTUP 23 Nov 2026: akses publik via port forwarding — SSH + 40 port bebas; IP dedicated add-on +Rp20.000/bln; diputuskan mulai tanpa add-on, ADR-005).

## Artefak dan deliverables
C4 diagrams; sequence/deployment diagrams; ERD; API/event contracts; threat model; permission matrix; ADR; sizing resource/biaya; implementation backlog.

## Kriteria selesai
Requirement terpetakan; interface dan failure path jelas; risiko memiliki mitigasi; keputusan stack dan arsitektur tercatat dan disetujui.

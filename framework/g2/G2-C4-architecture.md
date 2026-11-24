# G2 — Arsitektur C4 + Deployment (DRAF)
Status: DRAF untuk gate review G2. Dasar: PRD v0.1, ADR-001–ADR-006, Thread 03 v9.

## 1. C4 — Level 1: System Context

```mermaid
C4Context
    title IDNBot v0.1 — System Context
    Person(owner, "Pemilik (Agung)", "Satu pengguna; chat, approval, dashboard")
    Person(family, "Keluarga", "Pengguna sekunder non-teknis, lewat chat/WhatsApp")
    System(idnbot, "IDNBot Core", "Asisten/agen AI mandiri: chat, tugas terjadwal, memori")
    System_Ext(whatsapp, "WhatsApp", "Kanal utama v0.1 (FR-025)")
    System_Ext(vikey, "Vikey.ai PAYG", "Provider utama tier menengah, OpenAI-compatible")
    System_Ext(direct, "Provider langsung", "OpenAI/Anthropic/Gemini/dll — fallback")
    System_Ext(local, "Ollama lokal", "Tier 0, model lokal Qwen3 4B")
    System_Ext(tools, "Tool eksternal", "Web, file, kalender — data tak tepercaya")
    Rel(owner, idnbot, "Chat, approval, dashboard")
    Rel(family, idnbot, "Chat via WhatsApp")
    Rel(idnbot, whatsapp, "Kirim laporan, terima balasan (polling-first)")
    Rel(idnbot, vikey, "Chat completions, api.vikey.ai/v1")
    Rel(idnbot, direct, "Failover, OpenAI-compatible + adapter")
    Rel(idnbot, local, "Tier 0, tanpa biaya token")
    Rel(idnbot, tools, "Panggil tool allowlist; output = data")
```

Batas sistem: satu pengguna (Q2: pribadi dulu, arsitektur siap publik). Tidak ada multi-tenancy publik/SaaS di v0.1 (Q7).

## 2. C4 — Level 2: Container (satu proses Core + klien tipis)

```mermaid
C4Container
    title IDNBot v0.1 — Container
    Person(owner, "Pemilik", "Chat, approval, dashboard")
    Container(core, "Core (Go 1.27+, biner statis)", "Agent loop, gateway, scheduler, memori, approval, audit — SQLite WAL in-process")
    ContainerDb(db, "SQLite (WAL) + FTS5 + sqlite-vec", "Satu berkas; memori, antrean, audit, konfigurasi, riwayat")
    Container(dash, "Dashboard P0 (web)", "Overview, chat, status task, biaya, approval, pengaturan — klien tipis, tanpa state sendiri")
    Container(wa, "Konektor WhatsApp", "Polling-first; kirim laporan, terima balasan")
    Container(gw, "Model Gateway", "OpenAI-compatible + adapter Anthropic/Gemini; routing 5 tier; failover; budget accounting")
    Rel(owner, dash, "HTTPS via SSH tunnel / port forwarding")
    Rel(dash, core, "REST /api/v1, auth token")
    Rel(core, db, "SQL, satu penulis")
    Rel(core, wa, "Antrean pesan keluar/masuk")
    Rel(core, gw, "Chat completions + tool calls")
    Rel(gw, wa, "—", "tidak ada hubungan langsung")
```

Keputusan kunci (D-G2-01): **satu proses**. Dashboard tidak menyimpan state dan tidak memanggil provider langsung; semua keputusan (routing, approval, budget) hidup di Core. Ini yang membuat NFR-001 (RAM idle ≤256 MB) dan NFR-003 (startup ≤3 dtk) dapat dicapai — baseline Go terukur 5,7 MB / 8 ms.

## 3. C4 — Level 3: Component (dalam Core)

```mermaid
C4Component
    title IDNBot Core — Component
    Container(core, "Core (Go)", "Satu proses")
    Component(api, "API Server", "REST /api/v1, auth, rate limit")
    Component(agent, "Agent Loop", "Chat multi-langkah, tool calling, state kanonis task")
    Component(gw, "Model Gateway", "Routing 5 tier, failover, budget accounting atomik, redaksi PII, prompt cache")
    Component(tools, "Tool Registry + Executor", "Allowlist, schema, timeout, output cap, idempotency key")
    Component(mem, "Memory & Retrieval", "Memori persisten, FTS5 + sqlite-vec")
    Component(sched, "Scheduler + Queue", "Tugas terjadwal, antrean persisten SQLite")
    Component(policy, "Policy / Approval / Audit", "Permission check backend, antrean approval, audit trail append-only")
    Component(tee, "Token Efficiency Engine", "Klasifikasi kompleksitas, pilih tier, catat alasan eskalasi")
    Component(obs, "Observability", "Log JSON, /metrics, OTel SDK tanpa backend")
    Component(wa, "Channel Adapter (WhatsApp)", "Polling-first")
    Rel(api, agent, "Kirim pesan, hentikan task")
    Rel(agent, gw, "Minta completions")
    Rel(agent, tools, "Eksekusi tool terdaftar")
    Rel(agent, mem, "Baca/tulis memori")
    Rel(agent, policy, "Cek permission sebelum aksi konsekuensial")
    Rel(gw, tee, "Pilih tier per request")
    Rel(sched, agent, "Picu task terjadwal")
    Rel(sched, wa, "Laporan sukses/gagal")
    Rel(wa, agent, "Balasan pengguna")
    Rel(policy, obs, "Audit → log")
```

Interface yang dimiliki bersama (Thread 03): Token Efficiency Engine dimiliki Thread 05, disempurnakan Thread 07; REA interface dimiliki Thread 07 (kontrak delegasi dirancang sebagai interface di v0.1, implementasi multi-agent ditunda).

## 4. Deployment (ADR-005)

```mermaid
C4Deployment
    title IDNBot v0.1 — Deployment (VPSHosting.id VPS Pro)
    Deployment_Node(vps, "VPS Pro — Jakarta", "Ubuntu 24.04 LTS, 2 vCPU / 4 GB / 60 GB NVMe, Rp32.000/bln") {
        Deployment_Node(svc, "systemd: idnbot.service", "Biner statis Go, restart=always") {
            Container(core, "Core", "Go 1.27+, :8080 bind localhost")
            ContainerDb(db, "idnbot.db", "SQLite WAL, /var/lib/idnbot/")
        }
        Deployment_Node(dash, "Dashboard P0", "Disajikan Core, :8080") {
        }
    }
    Deployment_Node(user, "Pengguna", "Laptop/HP") {
        Container(browser, "Browser / WhatsApp", "")
    }
    Deployment_Node(cloud, "Internet", "") {
        Container(vikey, "Vikey.ai", "api.vikey.ai/v1")
        Container(waapi, "WhatsApp", "")
    }
    Rel(browser, core, "SSH tunnel / port forwarding (tanpa IPv4 dedicated)")
    Rel(core, vikey, "HTTPS, egress terbatas")
    Rel(core, waapi, "Polling, HTTPS")
```

Catatan deployment (jujur, dari ADR-005): tanpa IPv4 dedicated di awal (add-on +Rp20.000/bln bila webhook inbound dibutuhkan). Dashboard diakses via SSH tunnel/VPN atau port forwarding. Backup = salin `idnbot.db` + konfigurasi (FR-020); restore diuji sebelum G4.

## 5. Sizing resource & biaya (perkiraan, bukan janji)
| Beban | Perkiraan | Dasar |
|---|---|---|
| RAM idle Core | ~6–20 MB | Baseline Go 5,7 MB + SQLite; plafon NFR-001 256 MB |
| RAM peak task aktif | < 200 MB | Estimasi; belum diukur (NFR-002 hipotesis) |
| Disk | < 1 GB (DB + log, 30 hari) | Retensi log 30 hari; DB tumbuh seiring memori/riwayat |
| Biaya platform | Rp32.000/bln | VPS Pro (D-011) |
| Biaya API | ≤ Rp100.000/bln (plafon Q6) | Hybrid Vikey + direct; alert 80% = Rp80.000 |
| Total berjalan v0.1 | ~Rp132.000/bln | Platform + plafon API; aktual tergantung pemakaian |

## 6. Failure paths (ringkas — detail di sequence diagrams)
- Provider utama gagal → failover ke provider cadangan ≤1 retry tambahan (FR-005); kegagalan total dilaporkan, bukan diulang tanpa batas.
- WhatsApp gagal kirim → laporan ditahan di antrean keluar, dicoba ulang dengan backoff, kegagalan dicatat + dilaporkan di dashboard (FR-015).
- Restart paksa → antrean terjadwal + riwayat utuh dari SQLite WAL (FR-016, FR-004).
- Budget habis → task berhenti / minta approval (FR-007); tidak pernah melampaui plafon tanpa approval.

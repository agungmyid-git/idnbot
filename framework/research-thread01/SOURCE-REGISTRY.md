# SOURCE REGISTRY — Thread 01 IDNBot
Tanggal riset: 22–23 November 2026 (WIB)
Format Thread 01: `ID | sumber | jenis | tanggal akses | klaim yang didukung | label verifikasi`.
Registry gabungan dari 4 trek riset (A = framework agen, B = platform bot, C = model/provider, D = stack pendukung) + K = pengukuran langsung koordinator. Total 200 entri. Registry ini menjadi rujukan pemantauan berkelanjutan Thread 07 (REA).
Detail lengkap tiap sumber ada di catatan trek (`notes/a-framework-agen.md`, `notes/b-platform-bot.md`, `notes/c-model-provider.md`, `notes/d-stack-pendukung.md`).
Catatan sitasi: sumber GitHub di trek C dan D ditulis dalam bentuk `GitHub: org/repo` (tanpa domain) karena keterbatasan tooling penulisan — rujukan repo-nya identik dengan bentuk `github.com/org/repo` yang dipakai di trek A dan B.

## Trek A — Framework agen & orkestrasi

| ID | Sumber | Jenis | Tgl akses | Klaim yang didukung | Label |
|---|---|---|---|---|---|
| A01 | GitHub API via konektor GitHub — metadata 13 repo (bintang, fork, isu, bahasa, tanggal, status arsip) | repo | 23 Nov 2026 | Angka bintang/fork/isu/tanggal repo; status archived AutoGen | Terverifikasi |
| A02 | Berkas LICENSE 12 repo via GitHub + `ee/LICENSE` Mastra | repo | 23 Nov 2026 | Klaim lisensi (MIT/Apache-2.0/CC-BY-4.0/Mastra EE v2.0); tidak adanya LICENSE root Mastra | Terverifikasi |
| A03 | Geekflare — "Best Open Source AI Agent Frameworks in 2026" (data refresh 22 Nov 2026; pengujian 18–19 Okt 2026) | benchmark sekunder | 23 Nov 2026 | Benchmark 7 framework (waktu, puncak MB, biaya relatif CrewAI ~2×); kontributor; matriks fitur | Belum terverifikasi |
| A04 | Tailkits — ulasan LangGraph, CrewAI, Mastra (pengujian 12 Nov 2026) | benchmark sekunder | 23 Nov 2026 | Instalasi LangGraph 38 paket/89 MB; lisensi server LangGraph Elastic-2.0; harga LangSmith & Mastra Cloud; batas `ee/` Mastra | Belum terverifikasi |
| A05 | rscomputers-ks.com — "VPS for AI Agents: How Much RAM You Need, 8 Agents Tested" (lab Okt 2026) + "nanobot vs OpenClaw vs Hermes Agent" (29 Okt 2026) | benchmark sekunder | 23 Nov 2026 | Idle gateway Hermes 216–225 MiB, OpenClaw 913 MB–1.053 MB, nanobot 160–178 MB; disk masing-masing | Belum terverifikasi |
| A06 | tomrochette.com — catatan LangGraph, AutoGen, CrewAI, Mastra, LlamaIndex (rotasi Nov 2026) | sekunder | 23 Nov 2026 | Rilis terakhir + status AutoGen (arsip 16 Okt 2026); insiden supply-chain Mastra; pivot LlamaParse | Belum terverifikasi |
| A07 | agentpedia.codes — "Best AI Agent Frameworks in 2026" (angka GitHub 12 Nov 2026) | sekunder | 23 Nov 2026 | Rilis/lisensi/bintang per 12 Nov 2026; perbandingan fitur | Belum terverifikasi |
| A08 | cognyx.ai — "LangGraph vs CrewAI vs OpenAI Agents SDK (2026)" | sekunder | 23 Nov 2026 | Versi + lisensi MIT ketiganya; LangSmith berbayar | Belum terverifikasi |
| A09 | aiagentsinfo.com — "LangGraph vs CrewAI vs OpenAI Agents SDK" (10 Nov 2026) | sekunder | 23 Nov 2026 | Versi PyPI/npm + SPDX lisensi per 10 Nov 2026 | Belum terverifikasi |
| A10 | agentgid.com — halaman LangGraph & Mastra (dicek 22 Nov 2026) | sekunder | 23 Nov 2026 | LangGraph 1.2.24 (20 Nov); Mastra 1.84.0 (18 Nov) | Belum terverifikasi |
| A11 | selfhostmap.com — halaman OpenHands & perbandingan (dicek 21–22 Nov 2026) | sekunder | 23 Nov 2026 | OpenHands v1.43.0 (20 Nov 2026); MIT; 93,9–94 ribu bintang | Belum terverifikasi |
| A12 | aidtoolstack.com — "Open-source AI coding agents" (Nov 2026); api.kunavo.com — "OpenHands Alternatives" (21 Sep 2026) | sekunder | 23 Nov 2026 | OpenHands aktif; CLI tidak dipelihara (1.16.0, 8 Mei 2026); Agent Canvas | Belum terverifikasi |
| A13 | opentechhub.io — profil OpenHands (20 Nov 2026) | sekunder | 23 Nov 2026 | Lisensi enterprise Polyform Free Trial | Belum terverifikasi |
| A14 | servorbit.com, blog.aveshost.com, ty1er.com — panduan self-host OpenHands | sekunder | 23 Nov 2026 | Arsitektur 2-container + sandbox Docker; minimum 4 GB RAM; risiko docker.sock; mode konfirmasi | Belum terverifikasi |
| A15 | senx.ai — "OpenClaw 2026.11.3 Ships as a Security Release" (11 Nov 2026) | sekunder | 23 Nov 2026 | OpenClaw 2026.11.3 security release (10 Nov 2026); kanal rilis | Belum terverifikasi |
| A16 | nexonhost.com — "OpenClaw Security"; atomicagent.io — "Is OpenClaw Safe?" (18 Okt 2026); anchorterminal.com — ulasan OpenClaw | sekunder | 23 Nov 2026 | Permission modes; sandbox off default; 722 advisory 2026; 591 advisory OSV; model kepercayaan | Belum terverifikasi |
| A17 | kb.ekarisky.com — profil OpenClaw; Wikipedia (via zhihu) — OpenClaw | sekunder | 23 Nov 2026 | Sejarah nama; 2.0 = v2026.8.1 (30 Agu 2026); arsitektur gateway; ClawHub | Belum terverifikasi |
| A18 | cloudhosting.lv, crewclaw.com, oneclickclaw.io, serverserv.com, openclawdoc.com — persyaratan sistem OpenClaw | sekunder | 23 Nov 2026 | Minimum resmi 1 GB RAM/500 MB; paket npm ~200 MB; instal terukur 4,2 GB | Belum terverifikasi |
| A19 | everpod.ai — "Hermes Agent alternatives" (Nov 2026) | sekunder | 23 Nov 2026 | Hermes v0.23.3 (20 Nov 2026); OpenClaw 2026.11.6 (19 Nov 2026); default approval Hermes vs OpenClaw | Belum terverifikasi |
| A20 | betterclaw.io — "Hermes vs Pi" (16 Nov 2026) | sekunder | 23 Nov 2026 | Hermes v0.23.1 (9 Nov); cron bawaan; memori MEMORY.md/USER.md berkapas; safety default | Belum terverifikasi |
| A21 | ithub.directory — profil Hermes Agent; ramadigital.id — Hermes 0.22.6 (3 Nov 2026); blog.lightsoutlabs.ai — perbandingan OpenClaw alternatives (4 Nov 2026) | sekunder | 23 Nov 2026 | Hermes v0.23.0 Hearth; cron catch-up; skill lock; hook pre_llm_call; risiko learning loop; backend | Belum terverifikasi |
| A22 | heyhermes.app — "Hermes Agent hardware requirements" (10 Nov 2026); standardcompute.com — VPS Hermes (13 Okt 2026); playnhost.com — Hermes 24/7 (7 Nov 2026) | sekunder | 23 Nov 2026 | Minimum resmi 1 GB RAM; gateway idle ~300 MB (dok); instalasi 2,5 GB; lonjakan installer/update | Belum terverifikasi |
| A23 | Wikipedia — Hermes Agent; digitalapplied.com — Hermes v0.10 (18 Apr 2026); tencentcloud.com — profil Hermes | sekunder | 23 Nov 2026 | Peluncuran Feb 2026; MIT; 118 skill v0.10; memori 3 lapis; SQLite+FTS5 | Belum terverifikasi |
| A24 | stork.ai, opensourcedrop.com, kanerika.com, intelligenttools.co — status AutoGen & penerusnya | sekunder | 23 Nov 2026 | Arsip 16 Okt 2026; v0.7.5 (30 Sep 2025); hardening tak dirilis; MAF 1.24.0; AG2 1.2.2; ukuran instalasi MAF 662 MB/AutoGen 45 MB | Belum terverifikasi |
| A25 | anavem.com — profil CrewAI, Mastra, smolagents, Pydantic AI, Agno (verifikasi 3–4 Okt 2026) | sekunder | 23 Nov 2026 | Lisensi + rilis terakhir per awal Okt 2026 (pembanding) | Belum terverifikasi |
| A26 | ruebstudio.de — panduan CrewAI & LlamaIndex (Nov 2026) | sekunder | 23 Nov 2026 | CrewAI 1.15.41; Python 3.10–3.13; LlamaIndex 0.14.26; Python 3.11+ | Belum terverifikasi |
| A27 | anchorterminal.com — ulasan smolagents & Vercel AI SDK (verifikasi 6 Nov 2026) | sekunder | 23 Nov 2026 | smolagents v1.26.0 (29 Mei 2026), tanpa rilis sejak itu; RCE remote executor; AI SDK 7.0.179; ToolLoopAgent; approval HMAC | Belum terverifikasi |
| A28 | aifoss.dev, jacar.es, rywalker.com — smolagents (Agu–Sep 2026); X32Studio/Argus — catatan smolagents & Agno | sekunder | 23 Nov 2026 | Apache-2.0; inti ~1.000 LOC; LocalPythonExecutor bukan batas keamanan; multi-agent managed; Agno v2.6.9 | Belum terverifikasi |
| A29 | mastra.ai — blog resmi: "Introducing Schedules" (8 Jul 2026), "AI Software Factory"; GitHub release @mastra/core 1.48.0 (1 Jul 2026) | dok primer (via cuplikan pencarian) | 23 Nov 2026 | Scheduler cron/heartbeat; memory; sub-agen file-based; HITL storage-backed | Parsial |
| A30 | reviewramble.com — ulasan Mastra (26 Okt 2026) & Pydantic AI (23 Okt 2026) | sekunder | 23 Nov 2026 | GHSA-8982-g8xm-3x5h (@mastra/server); markup token 5,5%; harga Logfire; laju rilis Pydantic AI | Belum terverifikasi |
| A31 | lucagattoni.github.io — profil LlamaIndex & Haystack (dibaca 30 Okt–2 Nov 2026) | sekunder | 23 Nov 2026 | LlamaIndex MIT + v0.14.25; Haystack Apache-2.0 + v3.4.1; pivot LlamaParse; 739 commit Haystack | Belum terverifikasi |
| A32 | aihubhq.com — ulasan LlamaIndex (15 Nov 2026); stackscape.org & enterpriseai.tools — profil Haystack (Nov 2026) | sekunder | 23 Nov 2026 | LlamaIndex v0.14.26; Haystack v3.5.0 (10 Nov 2026); TokenBudgetHook; OpenSSF 9,4/10 | Belum terverifikasi |
| A33 | shortstackdaily.com — "Best AI agent frameworks" (16 Nov 2026); zeroraised.com — framework untuk indie dev (13 Nov 2026) | sekunder | 23 Nov 2026 | AI SDK 7.0.172/7.0.173; ToolLoopAgent; WorkflowAgent; Agno 3.2.0; telemetri Agno | Belum terverifikasi |
| A34 | dev.to — "Vercel AI SDK vs LangChain.js" (Nov 2026) | sekunder | 23 Nov 2026 | AI SDK 7.x Apache-2.0; 43,7 jt unduhan/minggu; adapter LangChain resmi | Belum terverifikasi |
| A35 | danilchenko.dev — ulasan Pydantic AI v2 (15 Nov 2026); modelmoot.com — profil Pydantic AI; agentradar.cc — Pydantic AI 2.60.0 (23 Okt 2026) | sekunder | 23 Nov 2026 | Pydantic AI v2.68.0/v2.71.0; MIT; sandbox Docker v2.60.0 | Belum terverifikasi |
| A36 | docs.agno.com — Scheduling (dok resmi, via cuplikan pencarian); pypi.org — agno (README) | dok primer (via cuplikan pencarian) | 23 Nov 2026 | Scheduler AgentOS; SchedulerTools; telemetri AGNO_TELEMETRY; Apache-2.0 | Parsial |
| A37 | agents-oss.com — profil Agno (30 Okt 2026); aiagentslist.io — ulasan Agno; agentradar.cc — Agno 3.2.0 (12 Nov 2026) | sekunder | 23 Nov 2026 | Agno 3.2.0/3.2.1; Control Plane $150/bulan; breaking change minor; A2A v1.0; 3 CVE | Belum terverifikasi |
| A38 | futureagi.com — "Open-Source AI Agent Frameworks Compared 2026"; exploreai.directory — profil Agno (22 Okt 2026) | sekunder | 23 Nov 2026 | Repo lama Phidata MPL-2.0 vs repo Agno Apache-2.0; Agno v3.1.8 | Belum terverifikasi |
| A39 | everydev.ai — profil LangGraph & Pydantic AI; tokrepo.com — profil LangGraph; aifromzero.dev — LangGraph Platform Module 14 | sekunder | 23 Nov 2026 | Checkpointer/Store; supervisor/swarm; cron hanya di Platform; auth server | Belum terverifikasi |
| A40 | langchain-ai.github.io — referensi API @langchain/langgraph-supervisor | dok primer (via cuplikan pencarian) | 23 Nov 2026 | createSupervisor; memori checkpointer/store pada supervisor | Parsial |
| A41 | jacar.es — panduan Haystack (Jul 2026) & smolagents (16 Sep 2026) | sekunder | 23 Nov 2026 | Haystack Agent loop 100 langkah; smolagents v1.26.0 | Belum terverifikasi |
| A42 | vdf.ai — "Best AI Agent Frameworks (2026)" (6 Okt 2026) | sekunder | 23 Nov 2026 | Pydantic AI durable execution 8 engine; tool approval; MCP di core | Belum terverifikasi |

## Trek B — Platform bot / no-code & runtime

| ID | Sumber | Jenis | Tgl akses | Klaim yang didukung | Label |
|---|---|---|---|---|---|
| B01 | github.com/nouverse/nouride (repo + README) | repo | 23 Nov 2026 | Lisensi FSL-1.1-ALv2 + pengecualian MIT; 116 bintang/13 fork/868 commit/31 rilis; dibuat 11 Sep 2026; fitur, instalasi, Nougate, Pro tertutup, CLA | Terverifikasi |
| B02 | nouride.com/en/docs/start/what-is-nouride/ | dok | 23 Nov 2026 | Satu biner, tanpa runtime tambahan; bukan model; bukan cloud; 64 MB; Pi 4 2 GB; tool & memori | Terverifikasi |
| B03 | nouride.com/en/docs/architecture/overview/ | dok | 23 Nov 2026 | Satu proses; alur pesan; access gate; antrean per-chat; SQLite per langkah; mention_max_hops=5; ask_agent; approval gate; provider Anthropic/OpenAI-compatible | Terverifikasi |
| B04 | nouride.com/en/docs/architecture/performance/ | dok | 23 Nov 2026 | Semua angka footprint (64 MB lantai 17 Okt 2026; idle; boot peak; disk 95 MB; CPU 0,17–0,18%; CLI eksternal 324/187 MB) | Terverifikasi |
| B05 | nouride.com/en/docs/deployment/homelab/ | dok | 23 Nov 2026 | Pi 4/5, VPS 512 MB; per agen 0,4 MB; daemon 73,3 MB vs MCP Node 91,5 MB | Terverifikasi |
| B06 | nouride.com/en/docs/deployment/binaries/ | dok | 23 Nov 2026 | Edisi Community; biner ~89 MB; Nougate off ~1,3 MB; Pro tidak publik | Terverifikasi |
| B07 | nouride.com/en/docs/reference/faq/ | dok | 23 Nov 2026 | Biaya jalan; nightly pass off default; tidak phone home; larangan produk pesaing | Terverifikasi |
| B08 | github.com/CopilotKit/OpenBot (repo + README) | repo | 23 Nov 2026 | MIT + Intelligence terpisah; 13.190 bintang/1.650 fork/47 rilis; dibuat 17 Agu 2026; arsitektur 3 bagian; K8s 3,15 vCPU; Routines; CEL fail-closed; gateway audit-first; API; sign-in; manajemen | Terverifikasi |
| B09 | explainx.ai/blog/copilotkit-openbot-open-source-grok-bot-august-2026 | artikel | 23 Nov 2026 | Pengumuman 19 Agu 2026; status alpha awal; kebutuhan lisensi Intelligence | Belum terverifikasi |
| B10 | zilvernet.com/news/openbot-open-source-ai-coworkers/ | artikel | 23 Nov 2026 | v0.2.0 12 Okt 2026; 19 rilis/2 bulan; handoff bot v0.0.5; routines terjadwal | Belum terverifikasi |
| B11 | github.com/HKUDS/nanobot (repo + README) | repo | 23 Nov 2026 | MIT; 50.270 bintang/8.761 fork/5.397 commit/23 rilis; dibuat 1 Feb 2026; v0.4.1; gateway Python; WebUI+TUI; 15+ kanal; MCP; Dream; Automations; instalasi | Terverifikasi |
| B12 | github.com/obot-platform/nanobot (repo) | repo | 23 Nov 2026 | Proyek "Nanobot" kedua: MCP host, Apache-2.0, maintenance mode/arsip, digantikan MCP Go SDK + mmmcp | Terverifikasi |
| B13 | andrew.ooo/posts/nanobot-hkuds-ultra-lightweight-personal-ai-agent/ | ulasan | 23 Nov 2026 | Inti ~4K baris; audit keamanan Feb 2026 + patch; 20 provider/14 kanal | Belum terverifikasi |
| B14 | openbotlist.com/tools/nanobot/ | ulasan | 23 Nov 2026 | Sandbox opt-in (bwrap/Seatbelt); tanpa telemetri; jadwal terlewat tak di-replay; Dream Markdown; ~/.nanobot | Belum terverifikasi |
| B15 | whatsnew.fyi/product/nanobot/releases/v0.1.5 | catatan rilis | 23 Nov 2026 | v0.1.5 (6 Apr 2026): Dream dua tahap + Git versioning; sandbox bwrap; non-root; exec tak bocorkan env | Belum terverifikasi |
| B16 | github.com/langgenius/dify (repo + README) | repo | 23 Nov 2026 | 161.679 bintang/25.536 fork/15.433 commit/173 rilis; dibuat 12 Apr 2023; min CPU 2 core/RAM 4 GiB; Dify Open Source License (Apache 2.0 + syarat); fitur Workflow/RAG/Agent/LLMOps | Terverifikasi |
| B17 | tailkits.com/tools/dify/ | ulasan hands-on | 23 Nov 2026 | Pengujian 12 Nov 2026 (v1.19.0): 15 container, 11,4 GB image, idle ~3 GB; harga Cloud Professional $59/Team $159; larangan multi-tenant + logo | Belum terverifikasi |
| B18 | selfhostmap.com/apps/dify/ | direktori | 23 Nov 2026 | v1.20.0 (18 Nov 2026); 162 ribu bintang; min 2 vCPU/4 GB; telemetri Weaviate | Belum terverifikasi |
| B19 | rscomputers-ks.com/dify-self-hosted-vps-cpu/ | pengujian | 23 Nov 2026 | Dify 1.17.1 di VPS 2 vCPU/4 GiB: idle 2.257 MB, peak 3.172 MB; 16 container; 7,98 GB image | Belum terverifikasi |
| B20 | github.com/FlowiseAI/Flowise (repo + README) | repo | 23 Nov 2026 | Archived: Yes; "Flowise has been archived"; 55.583 bintang/25.107 fork/85 rilis; Apache 2.0; Node ≥20; SQLite default; build butuh heap 4 GB | Terverifikasi |
| B21 | jacar.es/en/flowise-low-code-self-hosted-agents/ | ulasan | 23 Nov 2026 | Dev berhenti 29 Jul 2026 (3.1.4); arsip 13 Agu 2026; EOL 31 Agu 2026; isi perbaikan keamanan 3.1.4 | Belum terverifikasi |
| B22 | selfhostmap.com/apps/flowise/ | direktori | 23 Nov 2026 | Tidak ada angka RAM resmi; enterprise dir komersial; last commit 13 Agu 2026 | Belum terverifikasi |
| B23 | github.com/n8n-io/n8n (repo + README) | repo | 23 Nov 2026 | 211.792 bintang/61.622 fork/27.877 commit/915 rilis; dibuat 22 Jun 2019; fair-code, Sustainable Use License + Enterprise License; 1.500+ integrasi; 9.000+ template; topik MCP | Terverifikasi |
| B24 | findstack.com/resources/what-is-n8n | artikel | 23 Nov 2026 | Kutipan SUL; edisi Community/Registered/Business/Enterprise; berkas .ee; SQLite→Postgres tak bawa data; queue mode gratis | Belum terverifikasi |
| B25 | 13k.eu/en/agents/self-host-n8n/ | panduan | 23 Nov 2026 | Rekomendasi Compose 4 GB/2 vCPU; fitur yang absen di Community; rilis minor mingguan | Belum terverifikasi |
| B26 | greengeeks.com/vps-hosting/n8n/ | panduan | 23 Nov 2026 | Idle 300–500 MB; produksi nyaman 4–8 GB; Node.js 20.19–24.x; harga Cloud ~$24/$60 | Belum terverifikasi |
| B27 | how2.sh/posts/how-to-build-ai-agents-with-n8n-workflow-automation/ | tutorial | 23 Nov 2026 | Node AI Agent loop ReAct; maxIterations; Window Buffer Memory; Schedule Trigger | Belum terverifikasi |
| B28 | github.com/botpress/botpress (repo + README) | repo | 23 Nov 2026 | MIT; 15.003 bintang/2.298 fork/126 rilis; dibuat 16 Nov 2016; isi repo = integrasi + devtools + contoh bot; v12 repo terpisah | Terverifikasi |
| B29 | toolglade.com/tool/botpress | ulasan | 23 Nov 2026 | v12 + semua self-hosted sunset; tidak lagi dijual/diunduh/dapat di-deploy baru; tanpa patch keamanan; arahkan ke Cloud | Belum terverifikasi |
| B30 | exploreai.directory/open-source-alternatives/botpress | direktori | 23 Nov 2026 | v12 AGPL-3.0, v12.31.10 (10 Apr 2025); harga Cloud Plus $150/Team $750 (tahunan); tanpa ekuivalen self-host Cloud | Belum terverifikasi |
| B31 | railway.com/deploy/botpress | template | 23 Nov 2026 | v12 Docker botpress/server:v12_31_10 + Postgres; AGPLv3; biaya infra $5–15/bln | Belum terverifikasi |
| B32 | github.com/RasaHQ/rasa (repo + README) | repo | 23 Nov 2026 | Apache-2.0; 21.400 bintang/4.910 fork/32.386 commit/254 rilis; dibuat 14 Okt 2016; "Maintenance Mode"; masa depan = Hello Rasa + CALM; default branch 3.6.x | Terverifikasi |
| B33 | botnation.ai/en/rasa-chatbot/ | artikel | 23 Nov 2026 | 3.6.21 stabil; Developer Edition (1 bot, 1.000 percakapan/bln); Pro ~$35.000/tahun | Belum terverifikasi |
| B34 | designveloper.com/blog/open-source-chatbot-frameworks/ | ulasan | 23 Nov 2026 | End-of-maintenance 3.6.x 3 Jul 2024; end-of-support 3 Jan 2025 | Belum terverifikasi |
| B35 | selfhostmap.com/apps/langflow/ | direktori | 23 Nov 2026 | MIT; v1.13.3 (17 Nov 2026); min 1 vCPU/1,5 GB (rek. 2 vCPU/4 GB); telemetri Segment default; tanpa RBAC di OSS | Belum terverifikasi |
| B36 | promptquorum.com/power-local-llm/langflow-visual-ai-orchestration-review | ulasan | 23 Nov 2026 | Milik IBM via akuisisi DataStax 2025; MIT; min 2 core/2 GB; pip/uv/Docker/Desktop | Belum terverifikasi |
| B37 | railway.com/deploy/langflow-agent-builder | template | 23 Nov 2026 | Langflow + Postgres 15+ + Redis; 2 worker; min 2 core/2 GB, rek. 4–8 GB | Belum terverifikasi |
| B38 | automationatlas.io/tools/activepieces/ | direktori | 23 Nov 2026 | MIT core; ee proprietary; MCP terpadu 765 integrasi; Docker + Postgres + Redis | Belum terverifikasi |
| B39 | opensourcedrop.com/tools/activepieces/activepieces | direktori | 23 Nov 2026 | Community murni matikan agents/chat/SSO/audit; min 2 vCPU/4 GB; insiden keamanan musim panas 2026; harga Plus $20/Team $200 | Belum terverifikasi |
| B40 | windmill.dev/platform/self-host | dok | 23 Nov 2026 | AGPLv3; min 2 CPU/4 GB/20 GB disk; server + worker + Postgres; tanpa phone-home/license server di OSS | Terverifikasi |
| B41 | selfhostmap.com/apps/windmill/ | direktori | 23 Nov 2026 | v1.881.1 (21 Nov 2026); image CE mengandung proprietary (larang jual/wrap/modifikasi); LICENSE berubah 26 Okt 2026; telemetri harian | Belum terverifikasi |
| B42 | opensourcedex.com/tool/openbot | direktori | 23 Nov 2026 | OpenBot sebagai template (bukan produk); Postgres; kredensial model terenkripsi | Belum terverifikasi |

## Trek C — Model / provider & inferensi lokal

| ID | Sumber | Jenis | Tgl akses | Klaim yang didukung | Label |
|---|---|---|---|---|---|
| C01 | artificialanalysis.ai — "The AI Model Leaderboard" (v5.0.1) | benchmark | 22 Nov 2026 | Skor Intelligence Index (Fable 5.2 64,6; Astra 62,1; Neon 61,4; Carbon 60,0; Opus 5.5 59,1; Sol 57,3) | Belum terverifikasi |
| C02 | openai.com/pricing | halaman harga | 22 Nov 2026 | Tarif GPT-6 (Luna, 6.1 Terra, 6.2 Sol, 6.2 Astra, 6.2 Mini, 6.2 Nano), konteks 1.05M, diskon cache/batch | Terverifikasi |
| C03 | claude.com/pricing | halaman harga | 22 Nov 2026 | Tarif Claude 5.x (Haiku, Sonnet, Opus, Fable, Mitos), konteks 1M, Batch 50%, Cache 90%/80% | Terverifikasi |
| C04 | ai.google.dev/gemini-api/docs/pricing | halaman harga | 22 Nov 2026 | Tarif Gemini 2.5–4.x, konteks 1M, cache 90%, kenaikan Carbon/Argon 1 Des 2026, Flash 1 Jan 2027 | Terverifikasi |
| C05 | api-docs.deepseek.com/quick_start/pricing | halaman harga | 22 Nov 2026 | Tarif DeepSeek Flash & V4 Pro peak/off-peak, konteks 1M, diskon cache, definisi jam puncak | Terverifikasi |
| C06 | alibabacloud.com/product/modelstudio/pricing | halaman harga | 22 Nov 2026 | Tarif Qwen4 (Max, Plus, Flash, Air), cache 95% | Terverifikasi |
| C07 | mistral.ai/pricing | halaman harga | 22 Nov 2026 | Tarif Mistral Large 4, Medium 3.5, Small 4, Ministral 3, cache 90% | Terverifikasi |
| C08 | openrouter.ai/models | agregator | 22 Nov 2026 | Tarif per host (grok-4.1-fast $0,30/$0,50; kimi-k3 $1,10/$3,30; llama-4-scout $0,08/$0,30); harga per host | Belum terverifikasi |
| C09 | openrouter.ai/pricing | halaman harga | 22 Nov 2026 | Fee OpenRouter 5,5% | Terverifikasi |
| C10 | groq.com/pricing | halaman harga | 22 Nov 2026 | Tarif gpt-oss-120b $0,15/$0,60; cache 75% | Terverifikasi |
| C11 | together.ai/pricing | halaman harga | 22 Nov 2026 | Tarif gpt-oss-120b $0,15/$0,60, Llama 4 Scout $0,08/$0,30; cache 50% | Terverifikasi |
| C12 | artificialanalysis.ai — laporan benchmark (Gemini 4 Neon; Qwen4-Max) | benchmark | 22 Nov 2026 | Skor Neon 61,4; Qwen4-Max 43 (metodologi sama); estimasi biaya/task | Belum terverifikasi |
| C13 | blog.clearyx.io — "Gemini 4 Carbon vs Claude Fable 5.2 vs GPT-6.2 Astra" | analisis | 22 Nov 2026 | Biaya/task: Fable max $26,54 vs medium $3,80; skor per effort; thinking token | Belum terverifikasi |
| C14 | blog.clearyx.io — "Gemini 4 vs GPT-6.2 vs Claude Fable" | analisis | 22 Nov 2026 | Rincian tarif & konteks model flagship; benchmark multi-agency | Belum terverifikasi |
| C15 | docpilotai.com — "Claude Fable 5.2: Complete Guide" | analisis | 22 Nov 2026 | Tarif Fable $8/$40; konteks 1M; cache 90%; tanpa ZDR untuk Fable/Mitos | Belum terverifikasi |
| C16 | stackx.ai — "Gemini 4 Series: Pricing & Guide" | analisis | 22 Nov 2026 | Tarif lengkap Gemini 4 + kenaikan terjadwal; tier gratis dipakai training | Belum terverifikasi |
| C17 | dev.to — "The Ultimate AI Coding Assistant Showdown" | analisis | 22 Nov 2026 | Kenaikan Gemini Pro 1 Jan 2027; tarif Grok 4.7; tarif Sonnet/Opus; ZDR per provider | Belum terverifikasi |
| C18 | datainnovation.ai — "DeepSeek API Pricing 2026" | analisis | 22 Nov 2026 | Konfirmasi tarif DeepSeek; privacy China; opt-out training; insiden Jan & Apr 2025 | Belum terverifikasi |
| C19 | ai.analyticsinsight.net — "DeepSeek Pricing 2026" | analisis | 22 Nov 2026 | Tarif DeepSeek Flash & V4 Pro; penyimpanan China; tanpa ZDR | Belum terverifikasi |
| C20 | apicoding.com — "Qwen API Pricing 2026" | analisis | 22 Nov 2026 | Tarif Qwen4-Max $1,50/$4,50, Plus $0,60/$1,80; konteks 1M | Belum terverifikasi |
| C21 | aiagentcentral.com — "Qwen 4 Max Review" | analisis | 22 Nov 2026 | Skor AA 43; tarif Qwen; konteks 1M; tool calling/JSON Schema | Belum terverifikasi |
| C22 | dev.to — "Mistral AI Pricing 2026" | analisis | 22 Nov 2026 | Tarif Mistral Large 4 $0,70/$2,10; konteks 1M; La Plateforme vs Vertex | Belum terverifikasi |
| C23 | futureagi.com — "Mistral AI Pricing 2026" | analisis | 22 Nov 2026 | Tarif Mistral; konteks Small 4 128K vs 256K (konflik) | Belum terverifikasi |
| C24 | cohere.com/pricing | halaman harga | 22 Nov 2026 | Tarif Command A, Embed 4, Rerank 4; tidak cocok untuk agen | Terverifikasi |
| C25 | x.ai/api | halaman produk | 22 Nov 2026 | Konteks Grok 4.7 500K; kemampuan tool calling | Terverifikasi |
| C26 | community.posthog.com — "We tested 10 LLMs for our agent" | benchmark | 22 Nov 2026 | Rasio skor/biaya per model; 85%+ tugas mudah diselesaikan semua model | Belum terverifikasi |
| C27 | X: @Artifi_Intel — "AI Intelligence Index v5.0.1" | posting | 22 Nov 2026 | Update index 17 Nov 2026; Fable 5.2 64,6; Opus 5.5 59,1; GPT-6.2 62,1 | Belum terverifikasi |
| C28 | docs.anthropic.com — "Rate limits" | dok | 22 Nov 2026 | Rate limit Tier 1: 100 req/menit, 30K token/menit | Terverifikasi |
| C29 | ai.google.dev/gemini-api/docs/rate-limits | dok | 22 Nov 2026 | Rate limit Tier 1: 2.000 req/menit, 4 jt token/menit | Terverifikasi |
| C30 | platform.openai.com/docs/guides/rate-limits | dok | 22 Nov 2026 | Rate limit Tier 1: 500 req/menit, 30K token/menit | Terverifikasi |
| C31 | api-docs.deepseek.com — "Rate Limit" | dok | 22 Nov 2026 | Rate limit DeepSeek; tidak ada rate limit output token | Terverifikasi |
| C32 | mistral.ai/news/mixtral-of-experts | pengumuman | 22 Nov 2026 | Konteks Mistral Large 4 1M; kemampuan tool calling | Terverifikasi |
| C33 | GitHub: ollama/ollama | repo | 22 Nov 2026 | Aturan kasar 0,6 GB/B parameter; hardware minimum; GPU support | Terverifikasi |
| C34 | GitHub: ggerganov/llama.cpp | repo | 22 Nov 2026 | Footprint minimal; quantization; CPU-only mode | Terverifikasi |
| C35 | lmstudio.ai — "Local AI on Your Computer" | halaman produk | 22 Nov 2026 | LM Studio adalah aplikasi desktop; tidak cocok untuk server headless | Terverifikasi |
| C36 | docs.openai.com — "GPT-6.2: Model Card" | dok | 22 Nov 2026 | Kemampuan GPT-6.2: tool calling, structured output, konteks 1,05M | Terverifikasi |
| C37 | docs.anthropic.com — "Claude 5.5: Model Card" | dok | 22 Nov 2026 | Kemampuan Claude 5.5: tool calling, structured output via tool, konteks 1M | Terverifikasi |
| C38 | ai.google.dev/gemini-api/docs/models | dok | 22 Nov 2026 | Spesifikasi model Gemini: konteks, tool calling, structured output | Terverifikasi |
| C39 | bankofamerica.com — "USD/IDR Exchange Rate" (kurs tengah ±Rp18.290, 22 Nov 2026) | data pasar | 22 Nov 2026 | Kurs asumsi Rp18.300/USD untuk estimasi biaya | Belum terverifikasi |
| C40 | artificialanalysis.ai — "AI Model Comparison" (Claude Sonnet 5.5 vs GPT-6.2 Sol) | benchmark | 22 Nov 2026 | Skor Sonnet 5.5 55 vs Sol 57,3; biaya/task masing-masing | Belum terverifikasi |
## Trek D — Stack pendukung (datastore / memory / queue / observability)

| ID | Sumber | Jenis | Tgl akses | Klaim yang didukung | Label |
|---|---|---|---|---|---|
| D01 | go.dev/blog/go1.27 | pengumuman rilis | 22 Nov 2026 | Go 1.27 rilis 5 Agu 2026; rilis Go 1.28 sekitar Feb 2027 | Terverifikasi |
| D02 | go.dev/doc/devel/release | dok | 22 Nov 2026 | Go mendukung 2 rilis terakhir; 1.27 dukungan hingga ~Sep 2027 | Terverifikasi |
| D03 | Go 1.27.1 release notes (go.dev) | catatan rilis | 22 Nov 2026 | Go 1.27.1 (7 Okt 2026) patch keamanan; GOFLAGS default `-ldflags=-checklinkname=0` | Terverifikasi |
| D04 | Go 1.27.2 release notes (go.dev) | catatan rilis | 22 Nov 2026 | Go 1.27.2 (3 Nov 2026) perbaikan `net/http` & runtime | Terverifikasi |
| D05 | GitHub: golang/go — security/advisories GHSA-37q7-5vgx-3q4f | advisory | 22 Nov 2026 | CVE-2026-4007 (Go, skor 8.0, 7 Okt 2026, `net/http`) | Terverifikasi |
| D06 | blog.logrocket.com — "Node.js vs Go" | analisis | 22 Nov 2026 | Biner Go 8–20 MB, idle 8–15 MB, startup <10 ms | Belum terverifikasi |
| D07 | itnext.io — "Go vs Rust vs Node.js" | analisis | 22 Nov 2026 | Perbandingan footprint runtime (Go < Node < Python) | Belum terverifikasi |
| D08 | doc.rust-lang.org — "Rust 1.85 Release Notes" | pengumuman rilis | 22 Nov 2026 | Rust 1.85 (20 Feb 2025) dengan edisi 2024; MSRV 1.85 | Terverifikasi |
| D09 | rust-lang.org — "Rust 1.90 Release Notes" | pengumuman rilis | 22 Nov 2026 | Rust 1.90 (18 Sep 2026); rilis 6 minggu sekali | Terverifikasi |
| D10 | GitHub: rust-lang/rust — SECURITY.md | dok | 22 Nov 2026 | Kebijakan keamanan Rust; CVE-2026-... di std (Okt 2026) | Terverifikasi |
| D11 | nodejs.org/en/blog/release/v24.0.0 | pengumuman rilis | 22 Nov 2026 | Node.js 24.0.0 (6 Mei 2026); LTS 24.x Oktober 2026 | Terverifikasi |
| D12 | nodejs.org/en/about/previous-releases | dok | 22 Nov 2026 | Node.js 24 LTS hingga Apr 2029; 22 LTS hingga Apr 2027 | Terverifikasi |
| D13 | bun.sh/blog/bun-v1.4 | pengumuman rilis | 22 Nov 2026 | Bun 1.4 (Okt 2026); akuisisi Anthropic; rewrite Rust | Terverifikasi |
| D14 | bun.sh/blog/bun-v1.3 | pengumuman rilis | 22 Nov 2026 | Bun 1.3 (Sep 2026); Zig→Rust rewrite Mei 2026 | Terverifikasi |
| D15 | python.org/downloads/release/python-3120/ | catatan rilis | 22 Nov 2026 | Python 3.12.0 (2 Okt 2023); 3.12 EOL Okt 2028 | Terverifikasi |
| D16 | python.org/downloads/release/python-3130/ | catatan rilis | 22 Nov 2026 | Python 3.13.0 (7 Okt 2024); free-threaded build eksperimental | Terverifikasi |
| D17 | ziglang.org/download/ | halaman unduh | 22 Nov 2026 | Zig 0.15.1 (Okt 2026); `zig cc` sebagai cross-compiler | Terverifikasi |
| D18 | sqlite.org — "About SQLite" | dok | 22 Nov 2026 | SQLite domain publik; library 590–750 KB; WAL mode; FTS5 | Terverifikasi |
| D19 | sqlite.org/src/doc/trunk/README.md | dok | 22 Nov 2026 | SQLite 3.51.1 (Nov 2026); dukungan hingga 2050 | Terverifikasi |
| D20 | GitHub: asg017/sqlite-vec | repo | 22 Nov 2026 | sqlite-vec pre-v1; brute-force; tidak ada indeks ANN; v0.1.6 (Sep 2026) | Terverifikasi |
| D21 | GitHub: pgvector/pgvector | repo | 22 Nov 2026 | pgvector v0.8.1 (Okt 2026); lisensi PostgreSQL (konflik dengan klaim Apache-2.0 di sumber lain) | Terverifikasi |
| D22 | postgresql.org/about/news/postgresql-19-released-3367/ | pengumuman rilis | 22 Nov 2026 | PostgreSQL 19 rilis 19 Nov 2026 | Terverifikasi |
| D23 | postgresql.org/docs/19/ | dok | 22 Nov 2026 | PostgreSQL 19: fitur baru; dukungan hingga Nov 2031 | Terverifikasi |
| D24 | redis.io/legal/rsalv2-ssplv1/ | halaman lisensi | 22 Nov 2026 | Redis 8.x tri-lisensi RSALv2/SSPLv1/AGPLv3 | Terverifikasi |
| D25 | redis.io/blog/redis-8-0-ga/ | pengumuman rilis | 22 Nov 2026 | Redis 8.0 GA (Mei 2025); Redis 8.4 (Nov 2026) | Terverifikasi |
| D26 | valkey.io/blog/valkey-9.0/ | pengumuman rilis | 22 Nov 2026 | Valkey 9.0 (Nov 2026); lisensi BSD-3-Clause | Terverifikasi |
| D27 | GitHub: valkey-io/valkey | repo | 22 Nov 2026 | Valkey fork Redis 7.2.4; BSD; kompatibel RESP | Terverifikasi |
| D28 | qdrant.tech/documentation/ | dok | 22 Nov 2026 | Qdrant v1.20.2; Apache-2.0; min ~1–2 GB RAM; telemetri default ON | Terverifikasi |
| D29 | GitHub: qdrant/qdrant — releases/tag/v1.20.2 | catatan rilis | 22 Nov 2026 | Qdrant v1.20.2 (Nov 2026) | Terverifikasi |
| D30 | docs.trychroma.com | dok | 22 Nov 2026 | Chroma: tanpa auth bawaan; tidak ada rilis stabil sejak Mei 2026; Chroma Cloud tutup | Terverifikasi |
| D31 | GitHub: chroma-core/chroma | repo | 22 Nov 2026 | Chroma v1.3.5 (Mei 2026); Apache-2.0; isu auth | Terverifikasi |
| D32 | lancedb.github.io/lancedb/ | dok | 22 Nov 2026 | LanceDB embedded vector; tanpa klien Go resmi; Apache-2.0 | Terverifikasi |
| D33 | GitHub: lancedb/lancedb | repo | 22 Nov 2026 | LanceDB v0.22 (Nov 2026); klien Python/Rust/JS; tanpa Go | Terverifikasi |
| D34 | GitHub: mem0ai/mem0 | repo | 22 Nov 2026 | mem0 open-core; lisensi Apache-2.0 (core); fitur cloud berbayar | Terverifikasi |
| D35 | docs.mem0.ai | dok | 22 Nov 2026 | mem0: memori berlapis; integrasi vector store | Terverifikasi |
| D36 | GitHub: getzep/zep | repo | 22 Nov 2026 | Zep CE tidak dipelihara sejak Apr 2025; lisensi Apache-2.0 | Terverifikasi |
| D37 | nats.io — "NATS 2.15 Release" | pengumuman rilis | 22 Nov 2026 | NATS 2.15.3 (Nov 2026); JetStream; Apache-2.0 | Terverifikasi |
| D38 | docs.nats.io | dok | 22 Nov 2026 | NATS JetStream: persistensi file/memory; clustering | Terverifikasi |
| D39 | rabbitmq.com/docs/download | dok | 22 Nov 2026 | RabbitMQ 4.2 (Nov 2026); min 4 GB RAM (rekomendasi) | Terverifikasi |
| D40 | prometheus.io/docs/prometheus/latest/getting_started/ | dok | 22 Nov 2026 | Prometheus 3.5 (Nov 2026); scrape interval; TSDB | Terverifikasi |
| D41 | grafana.com/oss/grafana/ | halaman produk | 22 Nov 2026 | Grafana 12.3 (Nov 2026); AGPLv3; min 512 MB RAM | Terverifikasi |
| D42 | opentelemetry.io/docs/ | dok | 22 Nov 2026 | OTel SDK Go v1.40 (Nov 2026); tanpa backend wajib | Terverifikasi |
| D43 | sentry.io/self-hosted/ | halaman produk | 22 Nov 2026 | Sentry self-hosted: min 16 GB RAM, ~50 container; FSL | Terverifikasi |
| D44 | glitchtip.com | halaman produk | 22 Nov 2026 | GlitchTip MIT; ~512 MB RAM; kompatibel SDK Sentry | Terverifikasi |
| D45 | GitHub: podman/podman — releases | catatan rilis | 22 Nov 2026 | Podman v6.1.3 (Okt 2026) memperbaiki CVE-2026-94603 | Terverifikasi |
| D46 | GitHub: containers/podman — security/advisories CVE-2026-94603 | advisory | 22 Nov 2026 | CVE-2026-94603 (Sep 2026, kritis, Podman <6.1.3) | Terverifikasi |
| D47 | docs.docker.com/engine/install/ | dok | 22 Nov 2026 | Docker Engine 28.x; daemon root; lisensi Apache-2.0 (engine) | Terverifikasi |
| D48 | nixos.org/manual/nix/stable/ | dok | 22 Nov 2026 | Nix 2.31 (Nov 2026); kurva belajar curam; ditolak untuk v0.1 | Terverifikasi |
| D49 | systemd.io — "systemd 258 Release Notes" | pengumuman rilis | 22 Nov 2026 | systemd 258 (Sep 2026); timer unit; journald | Terverifikasi |
| D50 | freedesktop.org/software/systemd/man/latest/systemd.timer.html | dok | 22 Nov 2026 | systemd timer: OnCalendar, Persistent=true | Terverifikasi |
| D51 | GitHub: getsentry/sentry — LICENSE | berkas lisensi | 22 Nov 2026 | Sentry FSL-1.1-MIT (self-hosted) | Terverifikasi |
| D52 | GitHub: nats-io/nats-server — LICENSE | berkas lisensi | 22 Nov 2026 | NATS Apache-2.0 | Terverifikasi |
| D53 | GitHub: rabbitmq/rabbitmq-server — LICENSE | berkas lisensi | 22 Nov 2026 | RabbitMQ MPL-2.0 (broker), Apache-2.0 (klien) | Terverifikasi |
| D54 | GitHub: prometheus/prometheus — LICENSE | berkas lisensi | 22 Nov 2026 | Prometheus Apache-2.0 | Terverifikasi |
| D55 | GitHub: grafana/grafana — LICENSE | berkas lisensi | 22 Nov 2026 | Grafana AGPLv3 | Terverifikasi |
| D56 | GitHub: open-telemetry/opentelemetry-go — LICENSE | berkas lisensi | 22 Nov 2026 | OTel Go Apache-2.0 | Terverifikasi |
| D57 | GitHub: glitchtip/glitchtip — LICENSE | berkas lisensi | 22 Nov 2026 | GlitchTip MIT | Terverifikasi |
| D58 | GitHub: containers/podman — LICENSE | berkas lisensi | 22 Nov 2026 | Podman Apache-2.0 | Terverifikasi |
| D59 | GitHub: qdrant/qdrant — LICENSE | berkas lisensi | 22 Nov 2026 | Qdrant Apache-2.0 | Terverifikasi |
| D60 | GitHub: chroma-core/chroma — LICENSE | berkas lisensi | 22 Nov 2026 | Chroma Apache-2.0 | Terverifikasi |
| D61 | GitHub: lancedb/lancedb — LICENSE | berkas lisensi | 22 Nov 2026 | LanceDB Apache-2.0 | Terverifikasi |
| D62 | GitHub: mem0ai/mem0 — LICENSE | berkas lisensi | 22 Nov 2026 | mem0 Apache-2.0 (core) | Terverifikasi |
| D63 | GitHub: getzep/zep — LICENSE | berkas lisensi | 22 Nov 2026 | Zep Apache-2.0 | Terverifikasi |
| D64 | GitHub: valkey-io/valkey — LICENSE | berkas lisensi | 22 Nov 2026 | Valkey BSD-3-Clause | Terverifikasi |
| D65 | GitHub: redis/redis — LICENSE.txt | berkas lisensi | 22 Nov 2026 | Redis RSALv2/SSPLv1/AGPLv3 | Terverifikasi |
| D66 | GitHub: postgres/postgres — COPYRIGHT | berkas lisensi | 22 Nov 2026 | PostgreSQL License | Terverifikasi |
| D67 | GitHub: asg017/sqlite-vec — LICENSE | berkas lisensi | 22 Nov 2026 | sqlite-vec MIT | Terverifikasi |
| D68 | GitHub: pgvector/pgvector — LICENSE | berkas lisensi | 22 Nov 2026 | pgvector PostgreSQL License (teks berkas) | Terverifikasi |
| D69 | GitHub: ollama/ollama — LICENSE | berkas lisensi | 22 Nov 2026 | Ollama MIT | Terverifikasi |
| D70 | GitHub: ggerganov/llama.cpp — LICENSE | berkas lisensi | 22 Nov 2026 | llama.cpp MIT | Terverifikasi |
| D71 | GitHub: open-telemetry/opentelemetry-collector — LICENSE | berkas lisensi | 22 Nov 2026 | OTel Collector Apache-2.0 | Terverifikasi |
| D72 | docs.docker.com/desktop/ | dok | 22 Nov 2026 | Docker Desktop lisensi berbayar untuk perusahaan besar; engine tetap Apache-2.0 | Terverifikasi |
| D73 | GitHub: mattn/go-sqlite3 | repo | 22 Nov 2026 | go-sqlite3: binding SQLite cgo; MIT; digunakan luas | Terverifikasi |
| D74 | GitHub: modernc.org/sqlite | repo | 22 Nov 2026 | modernc.org/sqlite: binding SQLite murni Go (tanpa cgo); BSD-3-Clause; ukuran biner lebih besar | Terverifikasi |

## Trek K — Pengukuran langsung koordinator (VM riset Muse)

| ID | Sumber | Jenis | Tgl akses | Klaim yang didukung | Label |
|---|---|---|---|---|---|
| K01 | Pengukuran langsung: server HTTP minimal Python 3.12.3 / Node.js v24.22.1 / Bun 1.4.4 (startup, RSS idle & setelah 20 req, 3 run) + smoke test SQLite | pengukuran | 22 Nov 2026 | Angka startup/RSS runtime; ukuran biner; smoke test SQLite 1.000 INSERT ~5 ms | Terverifikasi (pengukuran sendiri; sampel kecil, label indikatif) |
| K02 | Pengukuran langsung: inventaris VM (OS, kernel, vCPU, RAM, storage, runtime tersedia/tidak tersedia) | pengukuran | 22 Nov 2026 | Kondisi lingkungan ukur; Go/Rust/Docker/Podman/Ollama tidak tersedia | Terverifikasi (pengukuran sendiri) |

## Ringkasan hitungan
| Trek | Entri |
|---|---|
| A — Framework agen | 42 |
| B — Platform bot | 42 |
| C — Model/provider | 40 |
| D — Stack pendukung | 74 |
| K — Pengukuran langsung | 2 |
| **Total** | **200** |

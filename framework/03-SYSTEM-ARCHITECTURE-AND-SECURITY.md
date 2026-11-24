# Thread 03 — System Architecture & Security
## Mandat
Mengubah PRD menjadi arsitektur modular, kontrak antarkomponen, aliran data, deployment topology, dan kontrol keamanan.
## Prinsip
Modular, ringan, provider-agnostic, core tidak bergantung dashboard, least privilege, observable, testable, upgradeable, reversible. Hindari komponen tanpa kebutuhan.
## Komponen untuk dirancang
Core runtime/agent loop; session/task manager; model gateway/adapters/router; tool dan skill registry; controlled tool execution; memory/context/retrieval; Token Efficiency Engine interface; scheduler/event; multi-agent orchestration; policy/permission/approval/audit; REA interface; API; storage/config/secrets; logs/metrics/tracing.
## Desain alur
Sequence diagram untuk chat, routing/fallback, retrieval, tool execution, delegation, scheduled jobs, approval, provider failure, REA proposal, dan rollback.
## Data architecture
Entity/relasi; schema versioning; migrations; isolation; retention; export/delete; encryption; backup/restore.
## Security/threat model
Ancaman: prompt injection, privilege escalation, secret leakage, unauthorized access, exfiltration, malicious skill/dependency, unsafe code execution, resource exhaustion, runaway loop, autonomous production change.
Mitigasi: authentication, RBAC, allowlist, sandbox, egress controls, secret manager, rate/budget limits, audit, approval gate, dependency scanning, incident response.
## Otonomi
Risiko rendah boleh otomatis sesuai policy; risiko menengah memakai batas/log; risiko tinggi wajib approval. Perubahan produksi, penghapusan data, biaya, publikasi, dan kredensial dikendalikan. Tidak ada self-rewrite produksi tanpa review, test, approval, versioning, rollback.
## Artefak dan deliverables
C4 diagrams; sequence/deployment diagrams; ERD; API/event contracts; threat model; permission matrix; ADR; sizing resource/biaya; implementation backlog.
## Kriteria selesai
Requirement terpetakan; interface dan failure path jelas; risiko memiliki mitigasi; keputusan stack dan arsitektur tercatat dan disetujui.

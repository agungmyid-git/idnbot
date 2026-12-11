// Package store mengelola penyimpanan SQLite IDNBot (WAL, satu penulis, ADR-002).
package store

import (
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

// Store membungkus koneksi SQLite.
type Store struct {
	DB *sql.DB
}

// Open membuka database SQLite di path yang diberikan dan menjalankan migrasi.
// Path ":memory:" memakai database in-memory (untuk test).
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite: satu penulis.
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{DB: db}, nil
}

// Close menutup koneksi database.
func (s *Store) Close() error { return s.DB.Close() }

// migrate menjalankan migrasi skema secara berurutan (idempotent).
// Versi saat ini: 3 (v1: sesi/pesan/biaya; v2: task/tool/approval/scheduler/audit;
// v3: memori + FTS5 + konteks task).
// ErrNewerSchema berarti database dibuat oleh IDNBot yang lebih baru; program
// ini menolak membukanya agar data tidak rusak.
var ErrNewerSchema = errors.New("database dibuat oleh IDNBot yang lebih baru")

// LatestSchema adalah versi skema database terbaru yang dikenal program ini.
const LatestSchema = 20

func migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_version (version INTEGER PRIMARY KEY)`); err != nil {
		return err
	}
	var version int
	err := db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_version`).Scan(&version)
	if err != nil {
		return err
	}
	if version > LatestSchema {
		return fmt.Errorf("%w (skema %d, program ini mengenal sampai %d) — perbarui IDNBot, atau pulihkan cadangan yang lebih lama", ErrNewerSchema, version, LatestSchema)
	}
	if version < 1 {
		if err := migrateV1(db); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (1)`); err != nil {
			return err
		}
	}
	if version < 2 {
		if err := migrateV2(db); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (2)`); err != nil {
			return err
		}
	}
	if version < 3 {
		if err := migrateV3(db); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (3)`); err != nil {
			return err
		}
	}
	if version < 4 {
		if err := migrateV4(db); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (4)`); err != nil {
			return err
		}
	}
	if version < 5 {
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS eval_runs (
			id TEXT PRIMARY KEY,
			status TEXT NOT NULL DEFAULT 'running',
			report TEXT NOT NULL DEFAULT '',
			proposal TEXT NOT NULL DEFAULT '',
			proposal_status TEXT NOT NULL DEFAULT 'none',
			decided_by TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (5)`); err != nil {
			return err
		}
	}
	if version < 6 {
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS skill_proposals (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			content TEXT NOT NULL,
			rationale TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			decided_by TEXT NOT NULL DEFAULT '',
			path TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (6)`); err != nil {
			return err
		}
	}
	if version < 7 {
		if err := migrateV7(db); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (7)`); err != nil {
			return err
		}
	}
	if version < 8 {
		if err := migrateV8(db); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (8)`); err != nil {
			return err
		}
	}
	if version < 9 {
		if err := migrateV9(db); err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (9)`); err != nil {
			return err
		}
	}
	if version < 10 {
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS system_samples (
			ts INTEGER PRIMARY KEY,
			cpu REAL NOT NULL,
			mem_used INTEGER NOT NULL,
			mem_total INTEGER NOT NULL,
			proc_rss INTEGER NOT NULL,
			disk_free INTEGER NOT NULL,
			disk_total INTEGER NOT NULL,
			temp REAL NOT NULL
		)`); err != nil {
			return fmt.Errorf("migrasi v10: %w", err)
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (10)`); err != nil {
			return err
		}
	}
	if version < 11 {
		for _, stmt := range []string{
			// Indeks pencarian semua obrolan (isi tabel messages).
			`CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(content, content='messages', content_rowid='rowid', tokenize='unicode61 remove_diacritics 2')`,
			`CREATE TRIGGER IF NOT EXISTS messages_fts_ai AFTER INSERT ON messages BEGIN
				INSERT INTO messages_fts(rowid, content) VALUES (new.rowid, new.content); END`,
			`CREATE TRIGGER IF NOT EXISTS messages_fts_ad AFTER DELETE ON messages BEGIN
				INSERT INTO messages_fts(messages_fts, rowid, content) VALUES ('delete', old.rowid, old.content); END`,
			`CREATE TRIGGER IF NOT EXISTS messages_fts_au AFTER UPDATE OF content ON messages BEGIN
				INSERT INTO messages_fts(messages_fts, rowid, content) VALUES ('delete', old.rowid, old.content);
				INSERT INTO messages_fts(rowid, content) VALUES (new.rowid, new.content); END`,
			`INSERT INTO messages_fts(rowid, content) SELECT rowid, content FROM messages`,
			// Ringkasan percakapan lama per sesi (hemat token).
			`CREATE TABLE IF NOT EXISTS session_summaries (
				session_id TEXT PRIMARY KEY,
				summary TEXT NOT NULL,
				upto_seq INTEGER NOT NULL,
				updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
			)`,
		} {
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("migrasi v11: %w", err)
			}
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (11)`); err != nil {
			return err
		}
	}
	if version < 12 {
		for _, stmt := range []string{
			// Misi: satu tujuan yang dikerjakan langkah demi langkah di latar.
			`CREATE TABLE IF NOT EXISTS missions (
				id TEXT PRIMARY KEY,
				title TEXT NOT NULL,
				goal TEXT NOT NULL,
				agent_id TEXT NOT NULL DEFAULT 'idnbot',
				state TEXT NOT NULL DEFAULT 'planning',
				plan TEXT NOT NULL DEFAULT '[]',
				step INTEGER NOT NULL DEFAULT 0,
				cap_idr INTEGER NOT NULL DEFAULT 0,
				result TEXT NOT NULL DEFAULT '',
				error TEXT NOT NULL DEFAULT '',
				created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
			)`,
			`CREATE INDEX IF NOT EXISTS idx_missions_created ON missions(created_at)`,
		} {
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("migrasi v12: %w", err)
			}
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (12)`); err != nil {
			return err
		}
	}
	if version < 13 {
		// Aturan persetujuan per tool yang dipilih pemilik (auto / off).
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS tool_rules (
			tool TEXT PRIMARY KEY,
			mode TEXT NOT NULL,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
			return fmt.Errorf("migrasi v13: %w", err)
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (13)`); err != nil {
			return err
		}
	}
	if version < 14 {
		// Webhook: URL rahasia yang memicu agent dari layanan lain.
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS webhooks (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			agent_id TEXT NOT NULL DEFAULT 'idnbot',
			prompt TEXT NOT NULL,
			token_hash TEXT NOT NULL,
			notify INTEGER NOT NULL DEFAULT 1,
			enabled INTEGER NOT NULL DEFAULT 1,
			calls INTEGER NOT NULL DEFAULT 0,
			last_called_at DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
			return fmt.Errorf("migrasi v14: %w", err)
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (14)`); err != nil {
			return err
		}
	}
	if version < 15 {
		// Pengguna lain (tamu): tugas ditandai pemiliknya ("" = pemilik IDNBot).
		for _, stmt := range []string{
			`ALTER TABLE tasks ADD COLUMN user_id TEXT NOT NULL DEFAULT ''`,
			`CREATE INDEX IF NOT EXISTS idx_tasks_user ON tasks(user_id)`,
		} {
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("migrasi v15: %w", err)
			}
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (15)`); err != nil {
			return err
		}
	}
	if version < 16 {
		// Belajar dari pengalaman: usulan skill bisa berupa perbaikan skill
		// yang ada (kind update/override, isi lama disimpan untuk dibatalkan)
		// dan mencatat tugas asalnya.
		for _, stmt := range []string{
			`ALTER TABLE skill_proposals ADD COLUMN kind TEXT NOT NULL DEFAULT 'new'`,
			`ALTER TABLE skill_proposals ADD COLUMN previous TEXT NOT NULL DEFAULT ''`,
			`ALTER TABLE skill_proposals ADD COLUMN source_task TEXT NOT NULL DEFAULT ''`,
		} {
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("migrasi v16: %w", err)
			}
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (16)`); err != nil {
			return err
		}
	}
	if version < 17 {
		// Riwayat pindai Syra LP (riset mode bayangan): satu baris per pindai
		// oleh pekerja tanpa LLM. Dibaca oleh syra_lp_daily.
		for _, stmt := range []string{
			`CREATE TABLE IF NOT EXISTS syra_lp_scans (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				ok INTEGER NOT NULL DEFAULT 1,
				pools INTEGER NOT NULL DEFAULT 0,
				passed_base INTEGER NOT NULL DEFAULT 0,
				passed_wide INTEGER NOT NULL DEFAULT 0,
				report TEXT NOT NULL DEFAULT ''
			)`,
			`CREATE INDEX IF NOT EXISTS idx_syra_lp_scans_at ON syra_lp_scans(at)`,
		} {
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("migrasi v17: %w", err)
			}
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (17)`); err != nil {
			return err
		}
	}
	if version < 18 {
		// Pelacak kandidat Syra LP: tiap kandidat baru dicatat (harga masuk),
		// lalu diikuti +1/+6/+24 jam untuk hasil hipotetis (bukan PnL LP).
		for _, stmt := range []string{
			`CREATE TABLE IF NOT EXISTS syra_lp_candidates (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				pool_address TEXT NOT NULL,
				pool_name TEXT NOT NULL,
				base_mint TEXT NOT NULL DEFAULT '',
				profile TEXT NOT NULL DEFAULT 'dasar',
				flags TEXT NOT NULL DEFAULT '',
				first_seen DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				entry_price REAL NOT NULL DEFAULT 0,
				entry_liquid REAL NOT NULL DEFAULT 0,
				bins INTEGER NOT NULL DEFAULT 0
			)`,
			`CREATE INDEX IF NOT EXISTS idx_syra_lp_cand_pool ON syra_lp_candidates(pool_address, first_seen)`,
			`CREATE TABLE IF NOT EXISTS syra_lp_candidate_snaps (
				candidate_id INTEGER NOT NULL,
				horizon_min INTEGER NOT NULL,
				at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				price REAL NOT NULL DEFAULT 0,
				liquid REAL NOT NULL DEFAULT 0,
				PRIMARY KEY (candidate_id, horizon_min)
			)`,
		} {
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("migrasi v18: %w", err)
			}
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (18)`); err != nil {
			return err
		}
	}
	if version < 19 {
		// Kolaborasi tim: serah-terima percakapan antar agent (tugas lanjutan
		// menunjuk tugas asalnya) dan pemimpin grup.
		if err := addColumn(db, "tasks", "handoff_from", `TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("migrasi v19: %w", err)
		}
		if err := addColumn(db, "sessions", "lead", `TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("migrasi v19: %w", err)
		}
		if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_tasks_handoff ON tasks(handoff_from) WHERE handoff_from <> ''`); err != nil {
			return fmt.Errorf("migrasi v19: %w", err)
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (19)`); err != nil {
			return err
		}
	}
	if version < 20 {
		// Kotak pesan antar agent: pesan yang dikerjakan di latar; balasannya
		// dikirim ke percakapan asal. delivered=0 = balasan belum terkirim
		// (dilanjutkan saat IDNBot dijalankan ulang).
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS agent_mail (
			task_id TEXT PRIMARY KEY,
			from_task TEXT NOT NULL,
			from_agent TEXT NOT NULL,
			to_agent TEXT NOT NULL,
			session_id TEXT NOT NULL,
			delivered INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
			return fmt.Errorf("migrasi v20: %w", err)
		}
		if _, err := db.Exec(`INSERT INTO schema_version (version) VALUES (20)`); err != nil {
			return err
		}
	}
	return nil
}

// addColumn menambah kolom bila belum ada (aman diulang, mis. database
// yang skemanya diturunkan lalu dimigrasikan lagi).
func addColumn(db *sql.DB, table, column, def string) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, column).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err := db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + def)
	return err
}

// migrateV9 menambah indeks vault Obsidian: catatan (judul, alias, tag,
// waktu ubah), tautan antarcatatan, dan pencarian teks penuh.
func migrateV9(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS vault_notes (
			path TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			title_lc TEXT NOT NULL,
			aliases TEXT NOT NULL DEFAULT '',
			tags TEXT NOT NULL DEFAULT '',
			mtime INTEGER NOT NULL DEFAULT 0,
			size INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_vault_title ON vault_notes(title_lc)`,
		`CREATE TABLE IF NOT EXISTS vault_links (src TEXT NOT NULL, dst TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_vault_links_src ON vault_links(src)`,
		`CREATE INDEX IF NOT EXISTS idx_vault_links_dst ON vault_links(dst)`,
		`CREATE VIRTUAL TABLE IF NOT EXISTS vault_fts USING fts5(path UNINDEXED, title, body, tokenize='unicode61 remove_diacritics 2')`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("migrasi v9: %w", err)
		}
	}
	return nil
}

// migrateV8 menambah indeks untuk pencarian yang sering dipakai, agar
// IDNBot tetap cepat saat pesan, tugas, dan biaya bertambah banyak (uji
// 50.000 pesan: daftar percakapan 25 detik → milidetik).
func migrateV8(db *sql.DB) error {
	stmts := []string{
		`CREATE INDEX IF NOT EXISTS idx_messages_session ON messages(session_id, created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_created ON messages(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_session ON tasks(session_id, created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_created ON tasks(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_steps_task ON task_steps(task_id)`,
		`CREATE INDEX IF NOT EXISTS idx_costs_task ON cost_records(task_id)`,
		`CREATE INDEX IF NOT EXISTS idx_costs_created ON cost_records(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_approvals_task ON approvals(task_id)`,
		`CREATE INDEX IF NOT EXISTS idx_approvals_status ON approvals(status)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_action ON audit_entries(action, created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_memories_created ON memories(created_at)`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("migrasi v8: %w", err)
		}
	}
	return nil
}

// migrateV7 menambah tim agent: tabel agent, penanda agent pada task, pesan,
// dan sesi, serta sesi grup (beberapa agent dalam satu percakapan).
func migrateV7(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS agents (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			emoji TEXT NOT NULL DEFAULT '',
			role TEXT NOT NULL DEFAULT '',
			instructions TEXT NOT NULL DEFAULT '',
			model TEXT NOT NULL DEFAULT '',
			skills TEXT NOT NULL DEFAULT '',
			tools TEXT NOT NULL DEFAULT '',
			memory_mode TEXT NOT NULL DEFAULT 'shared',
			monthly_cap_idr INTEGER NOT NULL DEFAULT 0,
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`INSERT OR IGNORE INTO agents (id, name, emoji, role) VALUES ('idnbot', 'IDNBot', '', 'Asisten utama serba bisa')`,
		`ALTER TABLE tasks ADD COLUMN agent_id TEXT NOT NULL DEFAULT 'idnbot'`,
		`ALTER TABLE messages ADD COLUMN agent_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN agent_id TEXT NOT NULL DEFAULT 'idnbot'`,
		`ALTER TABLE sessions ADD COLUMN kind TEXT NOT NULL DEFAULT 'direct'`,
		`ALTER TABLE sessions ADD COLUMN members TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sessions ADD COLUMN title TEXT NOT NULL DEFAULT ''`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_agent ON tasks(agent_id)`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("migrasi v7: %w", err)
		}
	}
	return nil
}

// migrateV4 menambah tabel embedding memori (M1 v0.2, FR-014): vektor
// float32 little-endian per memori + model pembuatnya. Hapus memori ikut
// menghapus vektornya; ubah isi memori membuang vektor lama (dihitung
// ulang oleh layanan memori / backfill).
func migrateV4(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS memory_embeddings (
			memory_id TEXT PRIMARY KEY,
			model TEXT NOT NULL,
			dims INTEGER NOT NULL,
			vec BLOB NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TRIGGER IF NOT EXISTS memories_embed_ad AFTER DELETE ON memories BEGIN
			DELETE FROM memory_embeddings WHERE memory_id = old.id;
		END`,
		`CREATE TRIGGER IF NOT EXISTS memories_embed_au AFTER UPDATE OF content ON memories BEGIN
			DELETE FROM memory_embeddings WHERE memory_id = old.id;
		END`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func migrateV1(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL DEFAULT 'owner',
			channel TEXT NOT NULL DEFAULT 'dashboard',
			started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			last_active_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL REFERENCES sessions(id),
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS cost_records (
			id TEXT PRIMARY KEY,
			task_id TEXT,
			provider TEXT NOT NULL,
			tier INTEGER NOT NULL,
			model TEXT NOT NULL,
			input_tokens INTEGER NOT NULL,
			output_tokens INTEGER NOT NULL,
			cost_idr INTEGER NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func migrateV3(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS memories (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL DEFAULT 'owner',
			kind TEXT NOT NULL DEFAULT 'fact',
			content TEXT NOT NULL,
			retention_days INTEGER NOT NULL DEFAULT 90,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE VIRTUAL TABLE IF NOT EXISTS memories_fts USING fts5(content, content='memories', content_rowid='rowid')`,
		`CREATE TRIGGER IF NOT EXISTS memories_ai AFTER INSERT ON memories BEGIN
			INSERT INTO memories_fts(rowid, content) VALUES (new.rowid, new.content);
		END`,
		`CREATE TRIGGER IF NOT EXISTS memories_ad AFTER DELETE ON memories BEGIN
			INSERT INTO memories_fts(memories_fts, rowid, content) VALUES('delete', old.rowid, old.content);
		END`,
		`CREATE TRIGGER IF NOT EXISTS memories_au AFTER UPDATE ON memories BEGIN
			INSERT INTO memories_fts(memories_fts, rowid, content) VALUES('delete', old.rowid, old.content);
			INSERT INTO memories_fts(rowid, content) VALUES (new.rowid, new.content);
		END`,
		`ALTER TABLE tasks ADD COLUMN context TEXT NOT NULL DEFAULT ''`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func migrateV2(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS tasks (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL,
			prompt TEXT NOT NULL,
			state TEXT NOT NULL DEFAULT 'queued',
			tier INTEGER NOT NULL DEFAULT 1,
			result TEXT NOT NULL DEFAULT '',
			error TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS task_steps (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id TEXT NOT NULL REFERENCES tasks(id),
			step_no INTEGER NOT NULL,
			kind TEXT NOT NULL,
			detail TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS tool_calls (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL REFERENCES tasks(id),
			tool TEXT NOT NULL,
			idempotency_key TEXT NOT NULL UNIQUE,
			input TEXT NOT NULL DEFAULT '',
			output TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'completed',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS scheduled_tasks (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			cron_expr TEXT NOT NULL,
			prompt TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			next_run_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS task_runs (
			id TEXT PRIMARY KEY,
			scheduled_task_id TEXT NOT NULL REFERENCES scheduled_tasks(id),
			task_id TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'running',
			started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			finished_at DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS approvals (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL REFERENCES tasks(id),
			action TEXT NOT NULL,
			target TEXT NOT NULL DEFAULT '',
			params TEXT NOT NULL DEFAULT '',
			cost_estimate_idr INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			expires_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			decided_at DATETIME,
			decided_by TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS audit_entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			actor TEXT NOT NULL,
			action TEXT NOT NULL,
			target TEXT NOT NULL DEFAULT '',
			result TEXT NOT NULL,
			correlation_id TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// EnsureSession membuat sesi bila belum ada (idempotent).
func (s *Store) EnsureSession(id, channel string) error {
	_, err := s.DB.Exec(`INSERT OR IGNORE INTO sessions (id, channel) VALUES (?, ?)`, id, channel)
	return err
}

// AddMessage menyimpan satu pesan ke sesi.
func (s *Store) AddMessage(id, sessionID, role, content string) error {
	_, err := s.DB.Exec(
		`INSERT INTO messages (id, session_id, role, content) VALUES (?, ?, ?, ?)`,
		id, sessionID, role, content,
	)
	return err
}

// AddCostRecord menyimpan satu catatan biaya (FR-008).
func (s *Store) AddCostRecord(id, taskID, provider string, tier int, model string, inTok, outTok, costIDR int) error {
	_, err := s.DB.Exec(
		`INSERT INTO cost_records (id, task_id, provider, tier, model, input_tokens, output_tokens, cost_idr)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, taskID, provider, tier, model, inTok, outTok, costIDR,
	)
	return err
}

// Message adalah satu pesan dalam sesi.
type Message struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	// AgentID: agent yang menulis balasan ("" = agent utama / pesan lama).
	AgentID string `json:"agent_id"`
	// Seq adalah urutan penyimpanan (rowid), dipakai untuk ringkasan.
	Seq int64 `json:"-"`
}

// Messages mengembalikan pesan-pesan sesi terurut waktu.
func (s *Store) Messages(sessionID string) ([]Message, error) {
	rows, err := s.DB.Query(
		`SELECT rowid, id, session_id, role, content, created_at, agent_id FROM messages WHERE session_id = ? ORDER BY created_at, rowid`,
		sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.Seq, &m.ID, &m.SessionID, &m.Role, &m.Content, &m.CreatedAt, &m.AgentID); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

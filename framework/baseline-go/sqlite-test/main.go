package main

// Uji beban SQLite: 1000 INSERT + COUNT(*) + RSS proses sendiri.
// Metode: cerminan smoke test SQLite di notes/baseline-2026-11-23.md.

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

func rssKB() string {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return "?"
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "VmRSS:"))
		}
	}
	return "?"
}

func main() {
	db, err := sql.Open("sqlite", "file:test.db?cache=shared")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	defer os.Remove("test.db")

	fmt.Println("rss_start:", rssKB())
	t0 := time.Now()
	_, err = db.Exec(`CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT)`)
	if err != nil {
		panic(err)
	}
	tx, _ := db.Begin()
	stmt, _ := tx.Prepare(`INSERT INTO t (v) VALUES (?)`)
	for i := 0; i < 1000; i++ {
		if _, err := stmt.Exec(fmt.Sprintf("nilai-%d", i)); err != nil {
			panic(err)
		}
	}
	stmt.Close()
	if err := tx.Commit(); err != nil {
		panic(err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM t`).Scan(&n); err != nil {
		panic(err)
	}
	elapsed := time.Since(t0)
	fmt.Println("rows:", n)
	fmt.Println("waktu_1000_insert_count:", elapsed)
	fmt.Println("rss_setelah:", rssKB())
	st, _ := os.Stat("test.db")
	fmt.Println("ukuran_db_byte:", st.Size())
}

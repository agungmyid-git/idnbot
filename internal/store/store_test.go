package store

import "testing"

func TestOpenAndMigrate(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	// Migrasi idempotent: store kedua juga terbuka tanpa error.
	st2, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
}

func TestSessionAndMessage(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.EnsureSession("sess_1", "dashboard"); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureSession("sess_1", "dashboard"); err != nil {
		t.Fatal("EnsureSession kedua harus idempotent:", err)
	}
	if err := st.AddMessage("msg_1", "sess_1", "user", "halo"); err != nil {
		t.Fatal(err)
	}
	msgs, err := st.Messages("sess_1")
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].Content != "halo" || msgs[0].Role != "user" {
		t.Fatalf("pesan tidak sesuai: %+v", msgs)
	}
}

func TestCostRecord(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.AddCostRecord("cost_1", "task_1", "mock-local", 0, "mock", 10, 24, 0); err != nil {
		t.Fatal(err)
	}
}

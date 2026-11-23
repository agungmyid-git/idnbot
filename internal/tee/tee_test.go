package tee

import (
	"testing"

	"github.com/agungmyid-git/idnbot/internal/store"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		prompt string
		tier   int
	}{
		{"halo", TierLocal},
		{"apa kabar hari ini?", TierCheap},
		{"tolong analisis laporan keuangan ini", TierMid},
		{"perbaiki bug di fungsi login ini", TierStrong},
	}
	for _, c := range cases {
		tier, reason := Classify(c.prompt)
		if tier != c.tier {
			t.Errorf("Classify(%q) = tier %d (%s), mau %d", c.prompt, tier, reason, c.tier)
		}
	}
	// Tier 4 tidak pernah dipilih otomatis.
	if tier, _ := Classify("tugas paling sulit yang pernah ada, kode kompleks"); tier == TierFlagship {
		t.Error("tier 4 tidak boleh dipilih otomatis")
	}
}

func TestCheckMonthlyBudget(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	remaining, err := CheckMonthlyBudget(st, 100000)
	if err != nil || remaining != 100000 {
		t.Fatalf("budget kosong: sisa=%d err=%v", remaining, err)
	}
	if err := st.AddCostRecord("c1", "t1", "vikey", 1, "gpt-5.6-luna", 1000, 500, 99999); err != nil {
		t.Fatal(err)
	}
	remaining, err = CheckMonthlyBudget(st, 100000)
	if err != nil || remaining != 1 {
		t.Fatalf("hampir habis: sisa=%d err=%v", remaining, err)
	}
	if err := st.AddCostRecord("c2", "t1", "vikey", 1, "gpt-5.6-luna", 1000, 500, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckMonthlyBudget(st, 100000); err == nil {
		t.Fatal("plafon habis seharusnya error")
	}
}

func TestCheckTaskBudget(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.AddCostRecord("c1", "t1", "vikey", 1, "gpt-5.6-luna", 1000, 500, 400); err != nil {
		t.Fatal(err)
	}
	if err := CheckTaskBudget(st, "t1", 500); err != nil {
		t.Fatal("di bawah plafon task seharusnya lolos:", err)
	}
	if err := st.AddCostRecord("c2", "t1", "vikey", 1, "gpt-5.6-luna", 1000, 500, 100); err != nil {
		t.Fatal(err)
	}
	if err := CheckTaskBudget(st, "t1", 500); err == nil {
		t.Fatal("plafon task terlampaui seharusnya error")
	}
}

// TestTaskBudgetLevel: tiga tingkat O-04 (standar / kompleks / terlampaui).
func TestTaskBudgetLevel(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	// 400 → standar.
	if err := st.AddCostRecord("c1", "t1", "vikey", 1, "gpt-5.6-luna", 1000, 500, 400); err != nil {
		t.Fatal(err)
	}
	level, spent, err := TaskBudgetLevel(st, "t1", 500, 1500)
	if err != nil || level != BudgetStandard || spent != 400 {
		t.Fatalf("400: level=%d spent=%d err=%v", level, spent, err)
	}
	// 600 → kompleks.
	if err := st.AddCostRecord("c2", "t1", "vikey", 1, "gpt-5.6-luna", 1000, 500, 200); err != nil {
		t.Fatal(err)
	}
	level, spent, _ = TaskBudgetLevel(st, "t1", 500, 1500)
	if level != BudgetComplex || spent != 600 {
		t.Fatalf("600: level=%d spent=%d", level, spent)
	}
	// 1500 → terlampaui (batas inklusif).
	if err := st.AddCostRecord("c3", "t1", "vikey", 1, "gpt-5.6-luna", 1000, 500, 900); err != nil {
		t.Fatal(err)
	}
	level, spent, _ = TaskBudgetLevel(st, "t1", 500, 1500)
	if level != BudgetExceeded || spent != 1500 {
		t.Fatalf("1500: level=%d spent=%d", level, spent)
	}
}

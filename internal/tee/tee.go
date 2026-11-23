// Package tee adalah Token Efficiency Engine (ADR-003): memilih tier model
// termurah yang memadai untuk sebuah tugas dan menegakkan plafon biaya.
// Klasifikasi v0.1 adalah heuristik sederhana (panjang + kata kunci) yang
// akan diukur dan disempurnakan setelah baseline kualitas tier murah (O-05).
package tee

import (
	"fmt"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// Tier model (0 termurah — lokal; 4 flagship, terbatas).
const (
	TierLocal    = 0
	TierCheap    = 1
	TierMid      = 2
	TierStrong   = 3
	TierFlagship = 4
)

// Classify memilih tier untuk sebuah prompt.
// Tier 4 tidak pernah dipilih otomatis (flagship terbatas — hanya atas
// permintaan eksplisit).
func Classify(prompt string) (tier int, reason string) {
	p := strings.ToLower(prompt)
	n := len(prompt)
	switch {
	case containsAny(p, "kode", "code", "debug", "arsitektur", "refactor", "sql", "bug"):
		return TierStrong, "tugas teknis/kompleks (kata kunci kode)"
	case n > 2000:
		return TierStrong, "prompt panjang (>2000 karakter)"
	case containsAny(p, "analisis", "analisa", "ringkas", "bandingkan", "rencana", "strategi"):
		return TierMid, "tugas analitis menengah"
	case n > 500:
		return TierMid, "prompt menengah (>500 karakter)"
	case n < 80 && !containsAny(p, "?", "mengapa", "bagaimana", "jelaskan"):
		return TierLocal, "prompt pendek dan sederhana"
	default:
		return TierCheap, "obrolan standar"
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// CheckMonthlyBudget memeriksa total biaya bulan berjalan terhadap plafon.
// Mengembalikan sisa plafon (Rp) atau error bila plafon sudah habis.
func CheckMonthlyBudget(st *store.Store, monthlyCapIDR int) (remainingIDR int, err error) {
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	spent, err := st.SumCostSince(monthStart)
	if err != nil {
		return 0, err
	}
	if spent >= monthlyCapIDR {
		return 0, fmt.Errorf("plafon bulanan habis: terpakai Rp%d dari Rp%d", spent, monthlyCapIDR)
	}
	return monthlyCapIDR - spent, nil
}

// CheckTaskBudget memeriksa total biaya satu task terhadap plafon per-task.
// Mengembalikan error bila plafon per-task sudah terlampaui.
func CheckTaskBudget(st *store.Store, taskID string, taskCapIDR int) error {
	spent, err := st.SumCostForTask(taskID)
	if err != nil {
		return err
	}
	if spent >= taskCapIDR {
		return fmt.Errorf("plafon task terlampaui: terpakai Rp%d dari Rp%d", spent, taskCapIDR)
	}
	return nil
}

// Level biaya task (O-04, dua target biaya):
// BudgetStandard = ≤ plafon task (jalan senyap);
// BudgetComplex = di atas plafon task, ≤ plafon kompleks (jalan + catatan audit);
// BudgetExceeded = di atas plafon kompleks (berhenti, minta approval).
const (
	BudgetStandard = 0
	BudgetComplex  = 1
	BudgetExceeded = 2
)

// TaskBudgetLevel mengembalikan level biaya satu task beserta total terpakai
// (Rp), berdasarkan plafon task dan plafon kompleks yang berlaku.
func TaskBudgetLevel(st *store.Store, taskID string, taskCapIDR, complexCapIDR int) (level, spent int, err error) {
	spent, err = st.SumCostForTask(taskID)
	if err != nil {
		return 0, 0, err
	}
	switch {
	case spent >= complexCapIDR:
		return BudgetExceeded, spent, nil
	case spent >= taskCapIDR:
		return BudgetComplex, spent, nil
	default:
		return BudgetStandard, spent, nil
	}
}

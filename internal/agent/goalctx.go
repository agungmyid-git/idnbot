package agent

import (
	"strings"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// maxGoalDepth membatasi penelusuran rantai tugas (agent → agent → …).
const maxGoalDepth = 8

// goalContextMax membatasi panjang konteks tujuan yang disisipkan.
const goalContextMax = 700

// goalContext menelusuri tugas induk sampai ke akarnya dan mengembalikan
// tujuan besar di balik pekerjaan ini (diadaptasi dari "goal ancestry"
// Paperclip): tujuan misi, perintah jadwal, atau permintaan awal di
// percakapan. Agent yang menerima delegasi jadi tahu *untuk apa* bagiannya,
// bukan hanya potongan instruksinya. "" bila tidak ada konteks yang aman
// untuk disisipkan (mis. tugas dari webhook — isinya data layanan luar).
func (l *Loop) goalContext(parentID string) string {
	id := parentID
	for depth := 0; depth < maxGoalDepth; depth++ {
		task, err := l.store.GetTask(id)
		if err != nil {
			return ""
		}
		sid := task.SessionID
		switch {
		case strings.HasPrefix(sid, "ask:"):
			id = strings.TrimPrefix(sid, "ask:")
			continue
		case strings.HasPrefix(sid, "mission:"):
			m, err := l.store.GetMission(strings.TrimPrefix(sid, "mission:"))
			if err != nil {
				return ""
			}
			return "Tujuan misi: " + truncate(strings.TrimSpace(m.Goal), goalContextMax)
		case strings.HasPrefix(sid, "hook:"):
			return ""
		case sid == "scheduler":
			return "Tugas terjadwal: " + truncate(strings.TrimSpace(task.Prompt), goalContextMax)
		}
		p := strings.TrimSpace(task.Prompt)
		if p == "" {
			return ""
		}
		return "Permintaan awal di percakapan: " + truncate(p, goalContextMax)
	}
	return ""
}

// withGoal menambahkan konteks tujuan besar ke instruksi untuk agent lain.
func (l *Loop) withGoal(parentID, prompt string) string {
	g := l.goalContext(parentID)
	if g == "" {
		return prompt
	}
	return prompt + store.GoalContextMarker + " — kerjakan tetap hanya bagianmu):\n" + g
}

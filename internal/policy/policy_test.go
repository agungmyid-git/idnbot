package policy

import "testing"

func TestCheck(t *testing.T) {
	if Check(RoleAgent, "tool:time_now", RiskLow) != Allow {
		t.Error("agent + tool risiko rendah harus Allow")
	}
	if Check(RoleAgent, "tool:web_post", RiskHigh) != ApprovalRequired {
		t.Error("agent + tool risiko tinggi harus ApprovalRequired")
	}
	if Check(RoleAgent, "delete_data", RiskHigh) != Deny {
		t.Error("agent + aksi di luar scope harus Deny")
	}
	if Check(RoleAgent, "approve", RiskLow) != Deny {
		t.Error("agent tidak boleh menyetujui (approve) — harus Deny")
	}
	if Check(RoleOwner, "delete_data", RiskHigh) != Allow {
		t.Error("owner boleh melakukan aksi apa pun")
	}
	if Check(RoleViewer, "tool:time_now", RiskLow) != Deny {
		t.Error("viewer tidak boleh mengeksekusi tool")
	}
}

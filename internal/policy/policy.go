// Package policy menegakkan matriks permission G2 (Owner/Operator/Viewer/Agent)
// untuk aksi agen. Aturan: aksi di luar scope v0.1 selalu ditolak; Agent tidak
// pernah menyetujui aksinya sendiri; aksi berisiko menengah/tinggi wajib
// approval manusia.
package policy

// Role adalah peran pelaku aksi.
type Role string

const (
	RoleOwner    Role = "owner"
	RoleOperator Role = "operator"
	RoleViewer   Role = "viewer"
	RoleAgent    Role = "agent"
)

// Risk adalah kelas risiko aksi/tool.
type Risk int

const (
	RiskLow Risk = iota
	RiskMedium
	RiskHigh
)

// Decision adalah hasil pemeriksaan permission.
type Decision int

const (
	Deny Decision = iota
	ApprovalRequired
	Allow
)

// OutOfScope adalah aksi yang tidak ada di scope v0.1 — selalu ditolak
// untuk Agent (matriks G2).
var OutOfScope = map[string]bool{
	"delete_data": true, "export_data": true, "deploy": true,
	"config_change": true, "credential_manage": true, "approve": true,
}

// Check memeriksa apakah role boleh melakukan aksi dengan kelas risiko
// tertentu. Action "tool:<nama>" adalah eksekusi tool.
func Check(role Role, action string, risk Risk) Decision {
	if OutOfScope[action] && role == RoleAgent {
		return Deny
	}
	switch role {
	case RoleOwner:
		return Allow
	case RoleViewer:
		return Deny
	case RoleOperator, RoleAgent:
		switch risk {
		case RiskLow:
			return Allow
		case RiskMedium, RiskHigh:
			return ApprovalRequired
		}
	}
	return Deny
}

// Package version menyimpan nomor versi IDNBot (Semantic Versioning):
//
//	MAYOR.MINOR.PATCH, mis. 0.10.0
//	- PATCH (0.9.0 → 0.9.1): perbaikan kecil / tampilan, tanpa fitur baru.
//	- MINOR (0.9.x → 0.10.0): fitur baru yang kompatibel dengan konfigurasi lama.
//	- MAYOR (0.x → 1.0.0): perubahan besar; 1.0.0 = rilis stabil pertama.
//
// Naikkan Number setiap perubahan, dan catat di CHANGELOG.md.
package version

import "runtime/debug"

// Number adalah versi IDNBot saat ini.
const Number = "0.38.0"

// String mengembalikan versi untuk ditampilkan, mis. "v0.10.0".
func String() string { return "v" + Number }

// Commit mengembalikan commit Git biner (7 karakter) bila tersedia — untuk
// diagnosis, tidak ditampilkan di dashboard.
func Commit() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range bi.Settings {
		if s.Key == "vcs.revision" && len(s.Value) >= 7 {
			return s.Value[:7]
		}
	}
	return ""
}

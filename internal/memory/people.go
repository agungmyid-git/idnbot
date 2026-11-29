package memory

import (
	"regexp"
	"strings"

	"github.com/agungmyid-git/idnbot/internal/store"
)

// KindPerson adalah memori profil orang: "Nama: siapa dia & hal penting".
const KindPerson = "person"

// maxPersonChars membatasi panjang satu profil agar konteks tetap hemat.
const maxPersonChars = 500

// PersonName mengambil nama dari profil berformat "Nama: …".
func PersonName(content string) string {
	name, _, ok := strings.Cut(content, ":")
	name = strings.TrimSpace(name)
	if !ok || name == "" || len([]rune(name)) > 60 {
		return ""
	}
	return name
}

// People mengembalikan profil orang di memori utama.
func (s *Service) People() []store.Memory {
	list, _ := s.store.ListMemoriesByKind(KindPerson, 300)
	return list
}

// findPerson mencari profil berdasarkan nama (tanpa membedakan huruf).
func (s *Service) findPerson(name string) *store.Memory {
	for _, m := range s.People() {
		if strings.EqualFold(PersonName(m.Content), strings.TrimSpace(name)) {
			return &m
		}
	}
	return nil
}

// UpsertPerson membuat atau memperbarui profil orang. replace=true mengganti
// ringkasan (dipakai perapian malam yang sudah menggabungkan info lama);
// false menambahkan info baru di belakang. created = profil baru; changed =
// profil lama berubah.
func (s *Service) UpsertPerson(name, info string, replace bool) (created, changed bool, err error) {
	name, info = strings.TrimSpace(name), strings.TrimSpace(info)
	if name == "" || info == "" {
		return false, false, nil
	}
	if old := s.findPerson(name); old != nil {
		_, oldInfo, _ := strings.Cut(old.Content, ":")
		next := info
		if !replace && !strings.Contains(strings.ToLower(oldInfo), strings.ToLower(info)) {
			next = strings.TrimSpace(oldInfo) + "; " + info
		} else if !replace {
			return false, false, nil
		}
		content := clipRunes(PersonName(old.Content)+": "+next, maxPersonChars)
		if content == old.Content {
			return false, false, nil
		}
		if _, err := s.store.UpdateMemory(old.ID, content); err != nil {
			return false, false, err
		}
		s.indexMemory(old.ID, content)
		return false, true, nil
	}
	_, err = s.Save(KindPerson, clipRunes(name+": "+info, maxPersonChars))
	return err == nil, false, err
}

// PeopleIn mengembalikan profil orang yang namanya disebut di teks.
func (s *Service) PeopleIn(text string, max int) []store.Memory {
	var out []store.Memory
	low := strings.ToLower(text)
	for _, m := range s.People() {
		name := PersonName(m.Content)
		if name == "" || len([]rune(name)) < 3 {
			continue
		}
		re, err := regexp.Compile(`(^|[^\p{L}\p{N}])` + regexp.QuoteMeta(strings.ToLower(name)) + `($|[^\p{L}\p{N}])`)
		if err == nil && re.MatchString(low) {
			out = append(out, m)
			if len(out) >= max {
				break
			}
		}
	}
	return out
}

func clipRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

package setup

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/config"
	"github.com/agungmyid-git/idnbot/internal/mcp"
	"github.com/agungmyid-git/idnbot/internal/version"
)

func (s *Service) registerMCPRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/mcp-config", s.guard(s.handleMCPGet))
	mux.HandleFunc("POST /api/v1/mcp-config/test", s.guard(s.handleMCPTest))
	mux.HandleFunc("POST /api/v1/mcp-config/save", s.guard(s.handleMCPSave))
}

type mcpView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Token    string `json:"token"` // tersamar
	HasToken bool   `json:"has_token"`
	Trusted  bool   `json:"trusted"`
	Enabled  bool   `json:"enabled"`
}

func (s *Service) handleMCPGet(w http.ResponseWriter, r *http.Request) {
	out := []mcpView{}
	for _, m := range s.cfg.MCPServers {
		addr := m.URL
		if m.Command != "" {
			addr = m.Command
		}
		out = append(out, mcpView{ID: m.ID, Name: m.Name, URL: addr, Token: Mask(m.Token), HasToken: m.Token != "", Trusted: m.Trusted, Enabled: m.Enabled})
	}
	writeJSON(w, http.StatusOK, map[string]any{"servers": out})
}

func (s *Service) storedMCPToken(id string) string {
	for _, m := range s.cfg.MCPServers {
		if m.ID == id {
			return m.Token
		}
	}
	return ""
}

// mcpAddress membedakan alamat HTTP dan perintah program lokal (stdio).
// Mengembalikan url atau command (salah satu terisi).
func mcpAddress(raw string) (u, command string, err error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		u, err = checkMCPURL(raw)
		return u, "", err
	}
	args, err := mcp.SplitCommand(raw)
	if err != nil || len(args) == 0 {
		return "", "", fmt.Errorf("isi alamat https://… atau perintah program, mis. npx -y @modelcontextprotocol/server-filesystem /home/saya/Dokumen")
	}
	return "", raw, nil
}

func checkMCPURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", fmt.Errorf("alamat server MCP harus diawali https:// (atau http:// untuk server lokal), mis. https://contoh.com/mcp")
	}
	return u.String(), nil
}

// handleMCPTest menghubungi server (tanpa menyimpan) dan menampilkan tool-nya.
func (s *Service) handleMCPTest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    string `json:"id"`
		URL   string `json:"url"`
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	u, command, err := mcpAddress(in.URL)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	tok := strings.TrimSpace(in.Token)
	if tok == "" {
		tok = s.storedMCPToken(in.ID)
	}
	// Program pertama kali bisa lama (mis. npx mengunduh paket).
	ctx, cancel := context.WithTimeout(r.Context(), 170*time.Second)
	defer cancel()
	c := mcp.New(u, tok, version.String())
	if command != "" {
		if c, err = mcp.NewStdio(ctx, command, s.MCPEnv, version.String()); err != nil {
			writeErr(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		defer c.Close()
	}
	tools, err := c.ListTools(ctx)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, "Tidak terhubung: "+err.Error())
		return
	}
	type tv struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	list := []tv{}
	for _, t := range tools {
		d := t.Description
		if len(d) > 160 {
			d = d[:160] + "…"
		}
		list = append(list, tv{t.Name, d})
	}
	writeJSON(w, http.StatusOK, map[string]any{"server": c.ServerName, "tools": list})
}

var mcpSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

// handleMCPSave menyimpan daftar server MCP lalu memuat ulang IDNBot.
func (s *Service) handleMCPSave(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Servers []struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			URL     string `json:"url"`
			Token   string `json:"token"` // kosong = tetap, "-" = hapus
			Trusted bool   `json:"trusted"`
			Enabled bool   `json:"enabled"`
		} `json:"servers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "Permintaan tidak valid.")
		return
	}
	if len(in.Servers) > 20 {
		writeErr(w, http.StatusUnprocessableEntity, "Maksimal 20 server MCP.")
		return
	}
	var out []config.MCPServerConf
	used := map[string]bool{}
	for i, sv := range in.Servers {
		name := strings.TrimSpace(sv.Name)
		if name == "" || len(name) > 60 {
			writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("Server #%d: beri nama (maks 60 karakter).", i+1))
			return
		}
		u, command, err := mcpAddress(sv.URL)
		if err != nil {
			writeErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("Server %s: %v", name, err))
			return
		}
		id := strings.TrimSpace(sv.ID)
		stored := s.storedMCPToken(id)
		if id == "" || used[id] {
			base := strings.Trim(mcpSlugRe.ReplaceAllString(strings.ToLower(name), "_"), "_")
			if base == "" {
				base = "server"
			}
			if len(base) > 20 {
				base = base[:20]
			}
			id = base
			for n := 2; used[id]; n++ {
				id = fmt.Sprintf("%s%d", base, n)
			}
		}
		used[id] = true
		tok := stored
		switch t := strings.TrimSpace(sv.Token); t {
		case "":
		case "-":
			tok = ""
		default:
			tok = t
		}
		out = append(out, config.MCPServerConf{ID: id, Name: name, URL: u, Command: command, Token: tok, Trusted: sv.Trusted, Enabled: sv.Enabled})
	}
	s.mu.Lock()
	if s.saved {
		s.mu.Unlock()
		writeErr(w, http.StatusConflict, "Konfigurasi sudah disimpan — IDNBot sedang memuat ulang.")
		return
	}
	s.mu.Unlock()
	f, _, err := config.ReadFile(s.cfg.ConfigPath)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	f.MCPServers = out
	if err := config.WriteFile(s.cfg.ConfigPath, f); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal menyimpan: "+err.Error())
		return
	}
	s.mu.Lock()
	s.saved = true
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	go func() {
		time.Sleep(700 * time.Millisecond)
		s.restart()
	}()
}

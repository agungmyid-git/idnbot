package skills

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// Candidate adalah satu SKILL.md yang ditemukan di repositori.
type Candidate struct {
	Path string `json:"path"`
	URL  string `json:"url"`
}

// Fetched adalah hasil mengambil skill dari tautan: isi berkas (bila satu
// skill ditemukan) atau daftar kandidat (bila repositori berisi banyak).
type Fetched struct {
	Content    string      `json:"-"`
	SourceURL  string      `json:"source_url"`
	Candidates []Candidate `json:"candidates,omitempty"`
}

// Fetcher mengambil SKILL.md dari tautan (GitHub atau URL https lain).
type Fetcher struct {
	Client *http.Client
	// Basis URL (dapat diganti untuk pengujian).
	RawBase, APIBase string
	guard            bool
}

// NewFetcher membuat Fetcher yang menolak tautan ke alamat lokal/privat
// (mencegah tautan dipakai untuk mengintip jaringan lokal).
func NewFetcher() *Fetcher {
	c := &http.Client{Timeout: 30 * time.Second}
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("terlalu banyak pengalihan")
		}
		return checkPublic(req.Context(), req.URL)
	}
	return &Fetcher{Client: c, RawBase: "https://raw.githubusercontent.com", APIBase: "https://api.github.com", guard: true}
}

func blockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() || ip.IsMulticast()
}

// checkPublic memastikan host tujuan bukan alamat lokal/privat. Bila DNS
// tidak dapat di-resolve langsung tetapi proxy dipakai, proxy yang
// me-resolve (host berupa nama tetap diizinkan).
func checkPublic(ctx context.Context, u *url.URL) error {
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".local") {
		return fmt.Errorf("alamat %s tidak diizinkan", host)
	}
	if ip := net.ParseIP(host); ip != nil {
		if blockedIP(ip) {
			return fmt.Errorf("alamat %s bukan alamat publik", host)
		}
		return nil
	}
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
	if err != nil {
		if p, _ := http.ProxyFromEnvironment(&http.Request{URL: u}); p != nil {
			return nil
		}
		return err
	}
	for _, ip := range ips {
		if blockedIP(ip) {
			return fmt.Errorf("alamat %s bukan alamat publik", host)
		}
	}
	return nil
}

const maxSkillFile = 512 << 10

// Fetch mengambil skill dari tautan:
//   - github.com/OWNER/REPO/blob/REF/…/SKILL.md → berkas itu;
//   - github.com/OWNER/REPO[/tree/REF/FOLDER] → mencari SKILL.md di
//     repositori/folder (satu ditemukan → diambil; banyak → kandidat);
//   - URL https lain (mis. raw.githubusercontent.com, gist) → diambil apa adanya.
func (f *Fetcher) Fetch(ctx context.Context, raw string) (*Fetched, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, errors.New("tautan harus diawali https:// (mis. https://github.com/pemilik/repo)")
	}
	if strings.EqualFold(u.Host, "github.com") || strings.EqualFold(u.Host, "www.github.com") {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) < 2 {
			return nil, errors.New("tautan GitHub harus berbentuk https://github.com/PEMILIK/REPO")
		}
		owner, repo := parts[0], strings.TrimSuffix(parts[1], ".git")
		switch {
		case len(parts) >= 5 && parts[2] == "blob":
			rawURL := f.RawBase + "/" + owner + "/" + repo + "/" + strings.Join(parts[3:], "/")
			return f.fetchFile(ctx, rawURL, u.String())
		case len(parts) >= 4 && parts[2] == "tree":
			return f.search(ctx, owner, repo, parts[3], strings.Join(parts[4:], "/"))
		case len(parts) == 2:
			return f.search(ctx, owner, repo, "HEAD", "")
		default:
			return nil, errors.New("bentuk tautan GitHub tidak dikenali — salin tautan repositori, folder, atau berkas SKILL.md")
		}
	}
	return f.fetchFile(ctx, u.String(), u.String())
}

// search mencari SKILL.md di repositori/folder lewat GitHub API (tanpa token:
// batas 60 permintaan per jam per alamat IP).
func (f *Fetcher) search(ctx context.Context, owner, repo, ref, folder string) (*Fetched, error) {
	api := fmt.Sprintf("%s/repos/%s/%s/git/trees/%s?recursive=1", f.APIBase, url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(ref))
	data, err := f.get(ctx, api)
	if err != nil {
		// Cadangan (API dibatasi/diblokir): coba SKILL.md langsung di folder.
		p := strings.Trim(strings.Trim(folder, "/")+"/SKILL.md", "/")
		if got, err2 := f.fetchFile(ctx, f.RawBase+"/"+owner+"/"+repo+"/"+ref+"/"+p,
			"https://github.com/"+owner+"/"+repo+"/blob/"+ref+"/"+p); err2 == nil {
			return got, nil
		}
		return nil, fmt.Errorf("gagal membaca isi repositori: %w", err)
	}
	var tree struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
	}
	if err := json.Unmarshal(data, &tree); err != nil {
		return nil, fmt.Errorf("jawaban GitHub tidak dikenali: %w", err)
	}
	prefix := strings.Trim(folder, "/")
	var cands []Candidate
	for _, e := range tree.Tree {
		if e.Type != "blob" || !strings.EqualFold(path.Base(e.Path), "SKILL.md") {
			continue
		}
		if prefix != "" && e.Path != prefix+"/"+path.Base(e.Path) && !strings.HasPrefix(e.Path, prefix+"/") {
			continue
		}
		cands = append(cands, Candidate{
			Path: e.Path,
			URL:  "https://github.com/" + owner + "/" + repo + "/blob/" + ref + "/" + e.Path,
		})
		if len(cands) >= 200 {
			break
		}
	}
	switch len(cands) {
	case 0:
		return nil, errors.New("tidak ada berkas SKILL.md di tautan ini")
	case 1:
		return f.fetchFile(ctx, f.RawBase+"/"+owner+"/"+repo+"/"+ref+"/"+cands[0].Path, cands[0].URL)
	}
	return &Fetched{Candidates: cands}, nil
}

func (f *Fetcher) fetchFile(ctx context.Context, rawURL, sourceURL string) (*Fetched, error) {
	data, err := f.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	if strings.Contains(strings.ToLower(string(data[:min(len(data), 512)])), "<html") {
		return nil, errors.New("tautan berisi halaman web, bukan berkas SKILL.md — pakai tautan berkas atau repositori GitHub")
	}
	return &Fetched{Content: string(data), SourceURL: sourceURL}, nil
}

func (f *Fetcher) get(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "IDNBot-skill-installer")
	if f.guard {
		if err := checkPublic(ctx, req.URL); err != nil {
			return nil, err
		}
	}
	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSkillFile+1))
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, errors.New("tidak ditemukan (404) — periksa tautan; repositori privat tidak bisa diambil")
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		return nil, fmt.Errorf("ditolak GitHub (HTTP %d) — mungkin batas permintaan tercapai; coba lagi nanti atau pakai tautan berkas SKILL.md langsung", resp.StatusCode)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	case len(data) > maxSkillFile:
		return nil, errors.New("berkas terlalu besar (maks 512 KB)")
	}
	return data, nil
}

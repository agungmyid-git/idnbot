package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Rahasia (token & API key) di berkas pengaturan disimpan terenkripsi
// AES-256-GCM. Kuncinya acak, disimpan di berkas terpisah (KeyName, izin
// 0600) di folder yang sama — berkas pengaturan yang tidak sengaja
// dibagikan, di-screenshot, atau tersinkron ke cloud tidak membocorkan
// rahasia tanpa berkas kunci.

// KeyName adalah nama berkas kunci rahasia.
const KeyName = "idnbot.key"

const encPrefix = "enc1:"

// ErrKeyMissing berarti berkas pengaturan berisi rahasia terenkripsi tetapi
// berkas kuncinya tidak ada.
var ErrKeyMissing = errors.New("berkas kunci rahasia (idnbot.key) tidak ditemukan di samping idnbot.config.json — kembalikan berkas itu, atau pulihkan cadangan yang menyertakan pengaturan")

// KeyPath mengembalikan lokasi berkas kunci untuk berkas pengaturan path.
func KeyPath(configPath string) string { return filepath.Join(filepath.Dir(configPath), KeyName) }

func loadKey(configPath string, create bool) ([]byte, error) {
	p := KeyPath(configPath)
	data, err := os.ReadFile(p)
	if err == nil {
		key, derr := hex.DecodeString(strings.TrimSpace(string(data)))
		if derr != nil || len(key) != 32 {
			return nil, fmt.Errorf("berkas kunci %s rusak", p)
		}
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if !create {
		return nil, ErrKeyMissing
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := os.WriteFile(p, []byte(hex.EncodeToString(key)+"\n"), 0o600); err != nil {
		return nil, err
	}
	return key, nil
}

func seal(key []byte, plain string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return encPrefix + base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(plain), nil)), nil
}

func open(key []byte, enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(enc, encPrefix))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("data terenkripsi terlalu pendek")
	}
	out, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", errors.New("rahasia tidak bisa dibuka — berkas kunci tidak cocok dengan berkas pengaturan")
	}
	return string(out), nil
}

// secretFields mengembalikan pointer ke semua kolom rahasia.
func (f *File) secretFields() []*string {
	out := []*string{&f.TelegramToken, &f.AnthropicAPIKey, &f.VikeyAPIKey, &f.AuthToken, &f.GitHubToken, &f.SearchKey, &f.WAToken, &f.WAVerifyToken, &f.WAAppSecret}
	for i := range f.Providers {
		out = append(out, &f.Providers[i].APIKey)
	}
	for i := range f.MCPServers {
		out = append(out, &f.MCPServers[i].Token)
	}
	return out
}

// encryptSecrets mengembalikan salinan f dengan rahasia terenkripsi.
func encryptSecrets(path string, f File) (File, error) {
	f.Providers = append([]ProviderConf(nil), f.Providers...)
	f.MCPServers = append([]MCPServerConf(nil), f.MCPServers...)
	var key []byte
	for _, p := range f.secretFields() {
		if *p == "" || strings.HasPrefix(*p, encPrefix) {
			continue
		}
		if key == nil {
			k, err := loadKey(path, true)
			if err != nil {
				return f, fmt.Errorf("kunci rahasia: %w", err)
			}
			key = k
		}
		enc, err := seal(key, *p)
		if err != nil {
			return f, err
		}
		*p = enc
	}
	return f, nil
}

// decryptSecrets membuka rahasia terenkripsi di f (di tempat).
func decryptSecrets(path string, f *File) error {
	var key []byte
	for _, p := range f.secretFields() {
		if !strings.HasPrefix(*p, encPrefix) {
			continue
		}
		if key == nil {
			k, err := loadKey(path, false)
			if err != nil {
				return err
			}
			key = k
		}
		plain, err := open(key, *p)
		if err != nil {
			return err
		}
		*p = plain
	}
	return nil
}

package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// Transcriber mengubah suara menjadi teks lewat endpoint OpenAI-compatible
// /audio/transcriptions (Groq Whisper, OpenAI). Tanpa model lokal.
type Transcriber struct {
	Name    string // nama penyedia untuk log/keterangan
	BaseURL string
	Key     string
	Model   string
	client  *http.Client
}

// NewTranscriber membuat transkriptor.
func NewTranscriber(name, baseURL, key, model string) *Transcriber {
	return &Transcriber{Name: name, BaseURL: strings.TrimRight(baseURL, "/"), Key: key, Model: model, client: &http.Client{Timeout: 120 * time.Second}}
}

// TranscribeFor memilih model transkripsi untuk penyedia OpenAI-compatible
// yang dikenal; "" bila penyedia tidak menyediakan transkripsi.
func TranscribeFor(baseURL string) string {
	switch {
	case strings.Contains(baseURL, "api.groq.com"):
		return "whisper-large-v3-turbo"
	case strings.Contains(baseURL, "api.openai.com"):
		return "gpt-4o-mini-transcribe"
	}
	return ""
}

// Transcribe mengirim audio (mis. OGG/Opus dari Telegram) dan mengembalikan teksnya.
func (t *Transcriber) Transcribe(ctx context.Context, audio []byte, filename string) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	fw.Write(audio)
	w.WriteField("model", t.Model)
	w.WriteField("response_format", "json")
	w.Close()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.BaseURL+"/audio/transcriptions", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+t.Key)
	resp, err := t.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		Text  string `json:"text"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	json.Unmarshal(raw, &out)
	if resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if out.Error != nil && out.Error.Message != "" {
			msg = out.Error.Message
		}
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return "", fmt.Errorf("transkripsi %s HTTP %d: %s", t.Name, resp.StatusCode, msg)
	}
	return strings.TrimSpace(out.Text), nil
}

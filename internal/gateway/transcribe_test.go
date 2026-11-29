package gateway

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTranscriber(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/audio/transcriptions" || r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(401)
			w.Write([]byte(`{"error":{"message":"kunci salah"}}`))
			return
		}
		r.ParseMultipartForm(1 << 20)
		f, h, err := r.FormFile("file")
		if err != nil || h.Filename != "suara.ogg" || r.FormValue("model") != "whisper-large-v3-turbo" {
			t.Errorf("multipart: %v %v %q", err, h, r.FormValue("model"))
		}
		b, _ := io.ReadAll(f)
		if string(b) != "OggS..." {
			t.Errorf("isi audio: %q", b)
		}
		w.Write([]byte(`{"text":" ingatkan saya rapat jam tiga "}`))
	}))
	defer srv.Close()
	tr := NewTranscriber("Groq", srv.URL, "k", TranscribeFor("https://api.groq.com/openai/v1"))
	got, err := tr.Transcribe(context.Background(), []byte("OggS..."), "suara.ogg")
	if err != nil || got != "ingatkan saya rapat jam tiga" {
		t.Fatalf("%q %v", got, err)
	}
	bad := NewTranscriber("Groq", srv.URL, "salah", "m")
	if _, err := bad.Transcribe(context.Background(), []byte("x"), "a.ogg"); err == nil {
		t.Fatal("kunci salah harus galat")
	}
	if TranscribeFor("https://openrouter.ai/api/v1") != "" || TranscribeFor("https://api.openai.com/v1") == "" {
		t.Fatal("pemilihan model transkripsi")
	}
}

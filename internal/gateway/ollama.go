package gateway

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// OllamaClient adalah klien HTTP untuk Ollama lokal (tier 0, biaya Rp0).
type OllamaClient struct {
	name       string
	baseURL    string
	httpClient *http.Client
}

// NewOllamaClient membuat klien Ollama (baseURL mis. "http://localhost:11434").
func NewOllamaClient(baseURL string) *OllamaClient {
	return NewOllamaClientNamed("ollama", baseURL)
}

// NewOllamaClientNamed membuat klien Ollama dengan nama (ID penyedia)
// tertentu, mis. Ollama di komputer lain di jaringan rumah.
func NewOllamaClientNamed(name, baseURL string) *OllamaClient {
	return &OllamaClient{
		name:       name,
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 300 * time.Second},
	}
}

// Name mengembalikan nama provider.
func (c *OllamaClient) Name() string { return c.name }

// ListModels mengembalikan model yang sudah di-pull di Ollama.
func (c *OllamaClient) ListModels(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/tags", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama: HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("ollama: respons tidak valid: %w", err)
	}
	var ids []string
	for _, m := range parsed.Models {
		ids = append(ids, m.Name)
	}
	return ids, nil
}

type ollamaChatRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Tools    []openAITool    `json:"tools,omitempty"`
	Stream   bool            `json:"stream"`
}

type ollamaMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
	// ToolName mengikat pesan tool ke tool yang dipanggil (Ollama tidak
	// memakai ID tool call).
	ToolName string `json:"tool_name,omitempty"`
	// Images: gambar base64 (model vision seperti llava, qwen2.5vl, gemma3).
	Images []string `json:"images,omitempty"`
}

type ollamaToolCall struct {
	Function struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	} `json:"function"`
}

type ollamaChatResponse struct {
	Message struct {
		Content   string           `json:"content"`
		ToolCalls []ollamaToolCall `json:"tool_calls"`
	} `json:"message"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
	Error           string `json:"error"`
}

// Complete mengirim satu chat ke Ollama lokal.
func (c *OllamaClient) Complete(ctx context.Context, req Request) (Completion, error) {
	body := ollamaChatRequest{Model: req.Model, Stream: false}
	body.Messages = append(body.Messages, ollamaMessage{Role: "system", Content: SystemPrompt})
	for _, m := range req.Conversation() {
		om := ollamaMessage{Role: m.Role, Content: m.Content}
		for _, img := range m.Images {
			if img.IsPDF() {
				om.Content += "\n\n[PDF hasil pindaian terlampir, tetapi model lokal tidak bisa membacanya — sarankan pemilik mengirim foto halamannya.]"
				continue
			}
			om.Images = append(om.Images, base64.StdEncoding.EncodeToString(img.Data))
		}
		if m.Role == RoleTool {
			om.ToolName = m.Name
		}
		for _, tc := range m.ToolCalls {
			var otc ollamaToolCall
			otc.Function.Name = tc.Name
			otc.Function.Arguments = map[string]any{}
			if tc.Arguments != "" {
				_ = json.Unmarshal([]byte(tc.Arguments), &otc.Function.Arguments)
			}
			om.ToolCalls = append(om.ToolCalls, otc)
		}
		body.Messages = append(body.Messages, om)
	}
	for _, t := range req.Tools {
		tool := openAITool{Type: "function"}
		tool.Function.Name = t.Name
		tool.Function.Description = t.Description
		tool.Function.Parameters = t.Parameters
		if tool.Function.Parameters == nil {
			tool.Function.Parameters = EmptyParams()
		}
		body.Tools = append(body.Tools, tool)
	}
	data, err := json.Marshal(body)
	if err != nil {
		return Completion{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(data))
	if err != nil {
		return Completion{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return Completion{}, err
	}
	defer resp.Body.Close()
	respData, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Completion{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Completion{}, fmt.Errorf("ollama: HTTP %d: %s", resp.StatusCode, truncate(string(respData), 300))
	}
	var parsed ollamaChatResponse
	if err := json.Unmarshal(respData, &parsed); err != nil {
		return Completion{}, fmt.Errorf("ollama: respons tidak valid: %w", err)
	}
	if parsed.Error != "" {
		return Completion{}, fmt.Errorf("ollama: %s", parsed.Error)
	}
	comp := Completion{
		Reply: parsed.Message.Content,
		Usage: Usage{
			Provider:     c.name,
			Model:        req.Model,
			InputTokens:  parsed.PromptEvalCount,
			OutputTokens: parsed.EvalCount,
			CostIDR:      0,
		},
	}
	for _, tc := range parsed.Message.ToolCalls {
		args, _ := json.Marshal(tc.Function.Arguments)
		if tc.Function.Arguments == nil {
			args = []byte("{}")
		}
		// Ollama tidak memberi ID tool call; buat ID unik agar idempotency
		// key per tool call tidak bertabrakan (sebelumnya selalu kosong).
		comp.ToolCalls = append(comp.ToolCalls, ToolCall{ID: "call_" + newID(), Name: tc.Function.Name, Arguments: string(args)})
	}
	return comp, nil
}

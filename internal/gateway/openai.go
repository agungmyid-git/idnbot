package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// OpenAICompatibleClient adalah klien HTTP untuk endpoint yang kompatibel
// dengan OpenAI Chat Completions — dipakai untuk Vikey (api.vikey.ai/v1)
// maupun API langsung (ADR-003).
type OpenAICompatibleClient struct {
	name       string
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewOpenAICompatibleClient membuat klien OpenAI-compatible.
// baseURL tanpa trailing slash, mis. "https://api.vikey.ai/v1".
func NewOpenAICompatibleClient(name, baseURL, apiKey string) *OpenAICompatibleClient {
	return &OpenAICompatibleClient{
		name:    name,
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// Name mengembalikan nama provider.
func (c *OpenAICompatibleClient) Name() string { return c.name }

type openAIChatRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
	Tools    []openAITool    `json:"tools,omitempty"`
}

type openAIMessage struct {
	Role       string              `json:"role"`
	Content    any                 `json:"content"` // string, atau bagian teks+gambar
	ToolCalls  []openAIToolCallReq `json:"tool_calls,omitempty"`
	ToolCallID string              `json:"tool_call_id,omitempty"`
	Name       string              `json:"name,omitempty"`
}

type openAIToolCallReq struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type openAITool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Parameters  map[string]any `json:"parameters,omitempty"`
	} `json:"function"`
}

type openAIChatResponse struct {
	Choices []struct {
		Message struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				ID       string `json:"id"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Complete mengirim satu chat completion ke endpoint OpenAI-compatible.
func (c *OpenAICompatibleClient) Complete(ctx context.Context, req Request) (Completion, error) {
	body := openAIChatRequest{
		Model:    req.Model,
		Messages: []openAIMessage{{Role: "system", Content: SystemPrompt}},
	}
	for _, m := range req.Conversation() {
		om := openAIMessage{Role: m.Role, Content: m.Content, ToolCallID: m.ToolCallID}
		if len(m.Images) > 0 && m.Role == RoleUser {
			parts := []map[string]any{{"type": "text", "text": m.Content}}
			for i, img := range m.Images {
				if img.IsPDF() { // OpenAI & OpenRouter: bagian "file"
					parts = append(parts, map[string]any{"type": "file", "file": map[string]any{"filename": fmt.Sprintf("dokumen-%d.pdf", i+1), "file_data": img.DataURL()}})
					continue
				}
				parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]any{"url": img.DataURL()}})
			}
			om.Content = parts
		}
		if m.Role == RoleTool {
			om.Name = m.Name
		}
		for _, tc := range m.ToolCalls {
			r := openAIToolCallReq{ID: tc.ID, Type: "function"}
			r.Function.Name = tc.Name
			r.Function.Arguments = tc.Arguments
			if r.Function.Arguments == "" {
				r.Function.Arguments = "{}"
			}
			om.ToolCalls = append(om.ToolCalls, r)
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
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(data))
	if err != nil {
		return Completion{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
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
		return Completion{}, fmt.Errorf("provider %s: HTTP %d: %s", c.name, resp.StatusCode, truncate(string(respData), 300))
	}
	var parsed openAIChatResponse
	if err := json.Unmarshal(respData, &parsed); err != nil {
		return Completion{}, fmt.Errorf("provider %s: respons tidak valid: %w", c.name, err)
	}
	if parsed.Error != nil {
		return Completion{}, fmt.Errorf("provider %s: %s", c.name, parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return Completion{}, fmt.Errorf("provider %s: respons tanpa choices", c.name)
	}
	msg := parsed.Choices[0].Message
	comp := Completion{
		Reply: msg.Content,
		Usage: Usage{
			Provider:     c.name,
			Model:        req.Model,
			InputTokens:  parsed.Usage.PromptTokens,
			OutputTokens: parsed.Usage.CompletionTokens,
		},
	}
	for _, tc := range msg.ToolCalls {
		comp.ToolCalls = append(comp.ToolCalls, ToolCall{ID: tc.ID, Name: tc.Function.Name, Arguments: tc.Function.Arguments})
	}
	return comp, nil
}

// ListModels mengembalikan ID model dari GET {base}/models (format OpenAI).
func (c *OpenAICompatibleClient) ListModels(ctx context.Context) ([]string, error) {
	ids, _, err := c.ListModelsPriced(ctx)
	return ids, err
}

// ListModelsPriced mengembalikan daftar model beserta harganya bila penyedia
// mencantumkannya (mis. OpenRouter: "pricing":{"prompt","completion"} dalam
// USD per token). Harga dikembalikan dalam USD per 1 juta token; model tanpa
// harga (atau harga variabel/negatif) tidak masuk peta harga.
func (c *OpenAICompatibleClient) ListModelsPriced(ctx context.Context) ([]string, map[string][2]float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/models", nil)
	if err != nil {
		return nil, nil, err
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("provider %s: HTTP %d: %s", c.name, resp.StatusCode, truncate(string(data), 200))
	}
	var parsed struct {
		Data []struct {
			ID      string `json:"id"`
			Pricing *struct {
				Prompt     json.RawMessage `json:"prompt"`
				Completion json.RawMessage `json:"completion"`
			} `json:"pricing"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, nil, fmt.Errorf("provider %s: daftar model tidak valid: %w", c.name, err)
	}
	var ids []string
	prices := map[string][2]float64{}
	for _, m := range parsed.Data {
		ids = append(ids, m.ID)
		if m.Pricing == nil {
			continue
		}
		in, okIn := perTokenToPer1M(m.Pricing.Prompt)
		out, okOut := perTokenToPer1M(m.Pricing.Completion)
		if okIn && okOut {
			prices[m.ID] = [2]float64{in, out}
		}
	}
	return ids, prices, nil
}

// perTokenToPer1M mengubah harga per token (angka atau string angka, USD)
// menjadi per 1 juta token, dibulatkan 4 desimal.
func perTokenToPer1M(raw json.RawMessage) (float64, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	txt := strings.Trim(string(raw), `"`)
	v, err := strconv.ParseFloat(txt, 64)
	if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return math.Round(v*1e6*10000) / 10000, true
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

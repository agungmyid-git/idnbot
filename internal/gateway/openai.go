package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
	Content    string              `json:"content"`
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
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/models", nil)
	if err != nil {
		return nil, err
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("provider %s: HTTP %d: %s", c.name, resp.StatusCode, truncate(string(data), 200))
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("provider %s: daftar model tidak valid: %w", c.name, err)
	}
	var ids []string
	for _, m := range parsed.Data {
		ids = append(ids, m.ID)
	}
	return ids, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

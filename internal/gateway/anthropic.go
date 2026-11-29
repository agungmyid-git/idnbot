package gateway

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
)

// AnthropicClient adalah provider Claude lewat SDK resmi Anthropic (Messages
// API). Butuh API key dari Claude Console (platform.claude.com) — tagihan
// API terpisah dari langganan Claude Pro/Max di claude.ai.
type AnthropicClient struct {
	name   string
	client anthropic.Client
}

// NewAnthropicClient membuat provider Anthropic bernama "anthropic". opts
// tambahan (mis. option.WithBaseURL untuk pengujian) diterapkan setelah
// API key.
func NewAnthropicClient(apiKey string, opts ...option.RequestOption) *AnthropicClient {
	return NewAnthropicClientNamed("anthropic", apiKey, opts...)
}

// NewAnthropicClientNamed membuat provider Anthropic dengan nama (ID
// penyedia) tertentu — untuk penyedia yang didaftarkan lewat menu Model.
func NewAnthropicClientNamed(name, apiKey string, opts ...option.RequestOption) *AnthropicClient {
	all := append([]option.RequestOption{
		// IDNBot menentukan kredensial sendiri (IDNBOT_ANTHROPIC_API_KEY):
		// jangan memuat ANTHROPIC_API_KEY/ANTHROPIC_BASE_URL/profil `ant` dari
		// lingkungan host — bot tidak boleh diam-diam memakai kredensial
		// atau endpoint lain.
		option.WithoutEnvironmentDefaults(),
		// Transport bawaan Go (http.DefaultTransport) — sama dengan klien
		// lain, sehingga IDNBOT_IPV4 dan HTTPS_PROXY berlaku seragam.
		option.WithHTTPClient(&http.Client{}),
		option.WithAPIKey(apiKey),
		option.WithRequestTimeout(3 * time.Minute),
		option.WithMaxRetries(2),
	}, opts...)
	return &AnthropicClient{name: name, client: anthropic.NewClient(all...)}
}

// Name mengembalikan nama provider.
func (c *AnthropicClient) Name() string { return c.name }

// ListModels mengembalikan ID model yang tersedia untuk API key ini.
func (c *AnthropicClient) ListModels(ctx context.Context) ([]string, error) {
	var ids []string
	iter := c.client.Models.ListAutoPaging(ctx, anthropic.ModelListParams{})
	for iter.Next() {
		ids = append(ids, iter.Current().ID)
		if len(ids) >= 500 {
			break
		}
	}
	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("anthropic: %w", err)
	}
	return ids, nil
}

// anthropicMaxTokens adalah batas keluaran per panggilan (non-streaming).
const anthropicMaxTokens = 16000

// effortFor memilih tingkat effort per model (tier): Haiku untuk obrolan
// ringan (low), Sonnet untuk tugas menengah multi-langkah (medium), Opus
// untuk tugas berat/kode (high). Fable memakai bawaan model.
func effortFor(model string) anthropic.BetaOutputConfigEffort {
	switch {
	case strings.HasPrefix(model, "claude-haiku"):
		return anthropic.BetaOutputConfigEffortLow
	case strings.HasPrefix(model, "claude-sonnet"):
		return anthropic.BetaOutputConfigEffortMedium
	case strings.HasPrefix(model, "claude-opus"):
		return anthropic.BetaOutputConfigEffortHigh
	}
	return ""
}

// fallbackEligible: model yang mendukung fallback sisi server saat
// classifier keamanan menolak permintaan (Haiku 5.5 tidak mendukungnya).
func fallbackEligible(model string) bool {
	switch model {
	case "claude-sonnet-5-5", "claude-opus-5-5", "claude-fable-5-2":
		return true
	}
	return false
}

// Complete mengirim satu percakapan ke Messages API.
func (c *AnthropicClient) Complete(ctx context.Context, req Request) (Completion, error) {
	conv := req.Conversation()
	system := SystemPrompt
	var rest []Message
	for _, m := range conv {
		if m.Role == RoleSystem {
			// Konteks system (memori, instruksi skill) digabung ke system
			// prompt tingkat atas.
			if strings.TrimSpace(m.Content) != "" {
				system += "\n\n" + m.Content
			}
			continue
		}
		rest = append(rest, m)
	}
	msgs, err := toAnthropicMessages(rest)
	if err != nil {
		return Completion{}, err
	}
	params := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(req.Model),
		MaxTokens: anthropicMaxTokens,
		System:    []anthropic.BetaTextBlockParam{{Text: system}},
		Messages:  msgs,
	}
	if eff := effortFor(req.Model); eff != "" {
		params.OutputConfig = anthropic.BetaOutputConfigParam{Effort: eff}
	}
	if fallbackEligible(req.Model) {
		// Bila classifier keamanan menolak, server mencoba ulang di model
		// pengganti yang direkomendasikan Anthropic (dipilih per kategori).
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		params.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
	}
	for _, t := range req.Tools {
		schema := t.Parameters
		if schema == nil {
			schema = EmptyParams()
		}
		in := anthropic.BetaToolInputSchemaParam{Properties: schema["properties"]}
		if req, ok := schema["required"].([]string); ok {
			in.Required = req
		}
		tool := anthropic.BetaToolParam{Name: t.Name, InputSchema: in}
		if t.Description != "" {
			tool.Description = anthropic.String(t.Description)
		}
		params.Tools = append(params.Tools, anthropic.BetaToolUnionParam{OfTool: &tool})
	}

	resp, err := c.client.Beta.Messages.New(ctx, params)
	if err != nil {
		return Completion{}, fmt.Errorf("anthropic: %w", err)
	}
	usage := Usage{
		Provider:     c.name,
		Model:        req.Model,
		InputTokens:  int(resp.Usage.InputTokens + resp.Usage.CacheCreationInputTokens + resp.Usage.CacheReadInputTokens),
		OutputTokens: int(resp.Usage.OutputTokens),
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		// Ditolak classifier keamanan (setelah fallback, bila ada). Jawaban
		// akhir yang jelas — bukan error, agar tidak memicu eskalasi tier.
		cat := string(resp.StopDetails.Category)
		if cat == "" {
			cat = "tidak disebutkan"
		}
		return Completion{
			Reply: "Maaf, permintaan ini ditolak oleh model Claude (kategori: " + cat + ").",
			Usage: usage,
		}, nil
	}
	comp := Completion{Usage: usage}
	var text strings.Builder
	for _, block := range resp.Content {
		switch b := block.AsAny().(type) {
		case anthropic.BetaTextBlock:
			text.WriteString(b.Text)
		case anthropic.BetaToolUseBlock:
			comp.ToolCalls = append(comp.ToolCalls, ToolCall{ID: b.ID, Name: b.Name, Arguments: b.JSON.Input.Raw()})
		}
	}
	comp.Reply = text.String()
	if len(comp.ToolCalls) > 0 {
		// Simpan isi asli (termasuk blok thinking bertanda tangan) untuk
		// diputar ulang tanpa diubah pada langkah berikutnya.
		if raw, err := json.Marshal(resp.ToParam()); err == nil {
			comp.Raw, comp.RawProvider = raw, "anthropic"
		}
	}
	return comp, nil
}

// toAnthropicMessages mengubah percakapan menjadi pesan Messages API:
// pesan assistant dengan Raw Anthropic diputar ulang apa adanya; hasil tool
// beruntun digabung ke SATU pesan user (syarat API); pesan user beruntun
// digabung; percakapan selalu diawali pesan user.
func toAnthropicMessages(conv []Message) ([]anthropic.BetaMessageParam, error) {
	var out []anthropic.BetaMessageParam
	appendUser := func(blocks ...anthropic.BetaContentBlockParamUnion) {
		if n := len(out); n > 0 && out[n-1].OfUser != nil {
			out[n-1].OfUser.Content = append(out[n-1].OfUser.Content, blocks...)
			return
		}
		out = append(out, anthropic.NewBetaUserMessage(blocks...))
	}
	for _, m := range conv {
		switch m.Role {
		case RoleUser:
			if strings.TrimSpace(m.Content) == "" && len(m.Images) == 0 {
				continue
			}
			var blocks []anthropic.BetaContentBlockParamUnion
			for _, img := range m.Images {
				if img.IsPDF() {
					blocks = append(blocks, anthropic.NewBetaDocumentBlock(anthropic.BetaBase64PDFSourceParam{Data: base64.StdEncoding.EncodeToString(img.Data)}))
					continue
				}
				blocks = append(blocks, anthropic.NewBetaImageBlock(anthropic.BetaBase64ImageSourceParam{
					Data: base64.StdEncoding.EncodeToString(img.Data), MediaType: anthropic.BetaBase64ImageSourceMediaType(img.MIME)}))
			}
			if strings.TrimSpace(m.Content) != "" {
				blocks = append(blocks, anthropic.NewBetaTextBlock(m.Content))
			}
			appendUser(blocks...)
		case RoleTool:
			content := m.Content
			if strings.TrimSpace(content) == "" {
				content = "(kosong)"
			}
			appendUser(anthropic.NewBetaToolResultBlock(m.ToolCallID, content, strings.HasPrefix(content, "error:")))
		case RoleAssistant:
			if len(out) == 0 {
				// API mewajibkan pesan pertama dari user.
				out = append(out, anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock("(lanjutan percakapan)")))
			}
			if m.RawProvider == "anthropic" && len(m.Raw) > 0 {
				p := param.Override[anthropic.BetaAssistantMessageParam](json.RawMessage(m.Raw))
				out = append(out, anthropic.BetaMessageParam{OfAssistant: &p})
				continue
			}
			var blocks []anthropic.BetaContentBlockParamUnion
			if strings.TrimSpace(m.Content) != "" {
				blocks = append(blocks, anthropic.NewBetaTextBlock(m.Content))
			}
			for _, tc := range m.ToolCalls {
				input := map[string]any{}
				if strings.TrimSpace(tc.Arguments) != "" {
					if err := json.Unmarshal([]byte(tc.Arguments), &input); err != nil {
						input = map[string]any{}
					}
				}
				blocks = append(blocks, anthropic.NewBetaToolUseBlock(tc.ID, input, tc.Name))
			}
			if len(blocks) == 0 {
				continue
			}
			out = append(out, anthropic.BetaMessageParam{OfAssistant: &anthropic.BetaAssistantMessageParam{Content: blocks}})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("anthropic: percakapan kosong")
	}
	return out, nil
}

// claudeUSDPer1M adalah harga resmi Claude per 1 juta token (USD; tabel
// harga Anthropic per 3 Nov 2026). Dikonversi ke rupiah dengan kurs yang
// diisi pemilik (IDNBOT_USD_IDR) — kurs tidak pernah dikarang.
var claudeUSDPer1M = map[string][2]float64{
	"claude-haiku-5-5":  {0.10, 0.50},
	"claude-sonnet-5-5": {2.00, 10.00},
	"claude-opus-5-5":   {4.00, 20.00},
	"claude-fable-5-2":  {8.00, 40.00},
}

// ClaudeUSDPrices mengembalikan salinan harga resmi Claude (USD per 1 juta
// token: [input, output]) — untuk mengisi harga otomatis di menu Model.
func ClaudeUSDPrices() map[string][2]float64 {
	out := map[string][2]float64{}
	for k, v := range claudeUSDPer1M {
		out[k] = v
	}
	return out
}

// ClaudeRates mengembalikan tarif rupiah model Claude dari harga USD resmi
// dan kurs usdToIDR (Rp per 1 USD). usdToIDR ≤ 0 → tabel kosong (fail-closed:
// panggilan Claude ditolak sampai kurs atau IDNBOT_RATES diisi).
func ClaudeRates(usdToIDR int) RateTable {
	out := RateTable{}
	if usdToIDR <= 0 {
		return out
	}
	for model, p := range claudeUSDPer1M {
		out[model] = Rate{
			InputPer1M:  int(math.Round(p[0] * float64(usdToIDR))),
			OutputPer1M: int(math.Round(p[1] * float64(usdToIDR))),
		}
	}
	return out
}

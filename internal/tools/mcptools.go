package tools

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/agungmyid-git/idnbot/internal/mcp"
	"github.com/agungmyid-git/idnbot/internal/policy"
)

// mcpTool membungkus satu tool server MCP sebagai tool IDNBot. Server yang
// tidak ditandai "dipercaya" → risiko menengah (minta persetujuan).
type mcpTool struct {
	c       *mcp.Client
	name    string // nama di IDNBot: mcp_<server>_<tool>
	remote  string // nama tool di server
	desc    string
	schema  map[string]any
	trusted bool
}

var nonIdent = regexp.MustCompile(`[^a-z0-9_]+`)

// MCPToolName membentuk nama tool IDNBot dari ID server dan nama tool.
func MCPToolName(server, tool string) string {
	n := "mcp_" + nonIdent.ReplaceAllString(strings.ToLower(server), "_") + "_" + nonIdent.ReplaceAllString(strings.ToLower(tool), "_")
	if len(n) > 64 {
		n = n[:64]
	}
	return strings.TrimRight(n, "_")
}

// RegisterMCPTools mendaftarkan tool dari satu server MCP; mengembalikan
// nama-nama tool yang terdaftar.
func RegisterMCPTools(reg *Registry, serverID, serverName string, c *mcp.Client, list []mcp.Tool, trusted bool) ([]string, error) {
	var names []string
	for _, t := range list {
		schema := t.InputSchema
		if schema == nil || schema["type"] == nil {
			schema = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		desc := strings.TrimSpace(t.Description)
		if len(desc) > 900 {
			desc = desc[:900] + "…"
		}
		mt := mcpTool{c: c, name: MCPToolName(serverID, t.Name), remote: t.Name,
			desc: "[MCP " + serverName + "] " + desc, schema: schema, trusted: trusted}
		if err := reg.Register(mt); err != nil {
			continue // nama bentrok: lewati
		}
		names = append(names, mt.name)
	}
	return names, nil
}

func (t mcpTool) Name() string        { return t.name }
func (t mcpTool) Description() string { return t.desc }
func (t mcpTool) Risk() policy.Risk {
	if t.trusted {
		return policy.RiskLow
	}
	return policy.RiskMedium
}
func (mcpTool) Timeout() time.Duration       { return 90 * time.Second }
func (mcpTool) MaxOutputBytes() int          { return 12000 }
func (t mcpTool) Parameters() map[string]any { return t.schema }
func (t mcpTool) Execute(ctx context.Context, args map[string]any) (string, error) {
	return t.c.CallTool(ctx, t.remote, args)
}

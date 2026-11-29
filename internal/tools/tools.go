// Package tools menyediakan registry tool dan executor dengan idempotency,
// timeout, batas output, dan pemeriksaan policy (FR-009, FR-010, FR-017).
package tools

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/agungmyid-git/idnbot/internal/policy"
	"github.com/agungmyid-git/idnbot/internal/store"
)

// Tool adalah satu tool yang dapat dipanggil agen. Setiap tool mendeklarasikan
// risiko, timeout, dan batas output (Thread 05).
type Tool interface {
	Name() string
	Description() string
	Risk() policy.Risk
	Timeout() time.Duration
	MaxOutputBytes() int
	Execute(ctx context.Context, args map[string]any) (string, error)
}

// Parameterized adalah antarmuka opsional: tool yang menerima argumen
// mendeklarasikan JSON schema argumennya agar model tahu cara memanggilnya.
type Parameterized interface {
	Parameters() map[string]any
}

// ParamsOf mengembalikan JSON schema argumen tool; tool tanpa deklarasi
// dianggap tidak menerima argumen.
func ParamsOf(t Tool) map[string]any {
	if p, ok := t.(Parameterized); ok {
		if s := p.Parameters(); s != nil {
			return s
		}
	}
	return map[string]any{"type": "object", "properties": map[string]any{}}
}

// ObjectSchema membantu membangun JSON schema objek sederhana: props berisi
// nama → {tipe, deskripsi}; required berisi nama argumen wajib.
func ObjectSchema(props map[string][2]string, required ...string) map[string]any {
	p := map[string]any{}
	for name, td := range props {
		p[name] = map[string]any{"type": td[0], "description": td[1]}
	}
	s := map[string]any{"type": "object", "properties": p}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

// Registry menyimpan tool terdaftar (allowlist).
type Registry struct {
	tools map[string]Tool
}

// NewRegistry membuat registry kosong.
func NewRegistry() *Registry { return &Registry{tools: map[string]Tool{}} }

// Register menambahkan tool. Nama duplikat ditolak.
func (r *Registry) Register(t Tool) error {
	if _, ok := r.tools[t.Name()]; ok {
		return fmt.Errorf("tool %q sudah terdaftar", t.Name())
	}
	r.tools[t.Name()] = t
	return nil
}

// Get mengambil tool berdasarkan nama.
func (r *Registry) Get(name string) (Tool, error) {
	t, ok := r.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool %q tidak terdaftar", name)
	}
	return t, nil
}

// List mengembalikan semua tool terdaftar, terurut nama (deterministik —
// penting agar urutan definisi tool ke provider stabil).
func (r *Registry) List() []Tool {
	out := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

// ErrApprovalRequired berarti tool butuh approval manusia sebelum dieksekusi.
var ErrApprovalRequired = errors.New("tool memerlukan approval")

// Executor mengeksekusi tool dengan pemeriksaan policy, idempotency,
// timeout, dan batas output.
type Executor struct {
	store    *store.Store
	registry *Registry
	log      *slog.Logger
}

// NewExecutor membuat executor.
func NewExecutor(st *store.Store, reg *Registry, log *slog.Logger) *Executor {
	return &Executor{store: st, registry: reg, log: log}
}

// AlwaysAuto adalah tool internal yang tidak bisa diubah ke "tanya dulu"
// (dipakai mesin agent sendiri, mis. membaca skill).
var AlwaysAuto = map[string]bool{"skill_read": true}

// CanAutoApprove: risiko tool yang boleh diberi aturan "setujui selalu".
func CanAutoApprove(r policy.Risk) bool { return r <= policy.RiskMedium }

// Execute menjalankan tool. Idempotency key yang sama mengembalikan hasil
// rekaman sebelumnya tanpa menjalankan ulang (FR-010). Tool yang butuh
// approval mengembalikan ErrApprovalRequired tanpa dieksekusi.
func (e *Executor) Execute(ctx context.Context, taskID, toolName string, args map[string]any, idempotencyKey string) (string, error) {
	// Tool harus terdaftar (allowlist).
	tool, err := e.registry.Get(toolName)
	if err != nil {
		return "", err
	}
	// Aturan pemilik: tool yang dimatikan tidak pernah dijalankan.
	rule := e.store.ToolRule(toolName)
	if rule == store.ToolOff {
		return "", fmt.Errorf("tool %q dimatikan pemilik di menu Tools", toolName)
	}
	// Policy: Agent hanya boleh menjalankan tool risiko rendah tanpa approval.
	decision := policy.Check(policy.RoleAgent, "tool:"+toolName, tool.Risk())
	if decision == policy.Deny {
		return "", fmt.Errorf("tool %q ditolak policy", toolName)
	}
	if decision == policy.ApprovalRequired {
		// "Setujui selalu" hanya berlaku untuk risiko menengah; risiko tinggi
		// selalu bertanya.
		if !(rule == store.ToolAuto && tool.Risk() == policy.RiskMedium) {
			return "", ErrApprovalRequired
		}
		e.store.AddAuditEntry("owner-rule", "tool:auto-approved", taskID, toolName, idempotencyKey)
	} else if rule == store.ToolAsk && tool.Risk() == policy.RiskLow && !AlwaysAuto[toolName] {
		// Pemilik meminta tool aman ini juga ditanyakan dulu.
		return "", ErrApprovalRequired
	}
	return e.executeCore(ctx, taskID, toolName, args, idempotencyKey)
}

// ExecuteApproved menjalankan tool yang sudah disetujui: memeriksa ulang
// status approval di database tepat sebelum eksekusi (Thread 05) dan
// memastikan approval cocok dengan aksi yang diminta.
func (e *Executor) ExecuteApproved(ctx context.Context, taskID, toolName string, args map[string]any, idempotencyKey, approvalID string) (string, error) {
	appr, err := e.store.GetApproval(approvalID)
	if err != nil {
		return "", err
	}
	if appr.Status != "approved" {
		return "", fmt.Errorf("approval %s berstatus %s, bukan approved", approvalID, appr.Status)
	}
	if appr.Action != "tool:"+toolName || appr.TaskID != taskID {
		return "", fmt.Errorf("approval %s tidak cocok dengan aksi tool:%s pada task %s", approvalID, toolName, taskID)
	}
	return e.executeCore(ctx, taskID, toolName, args, idempotencyKey)
}

// executeCore adalah inti eksekusi: idempotency → timeout → rekam.
func (e *Executor) executeCore(ctx context.Context, taskID, toolName string, args map[string]any, idempotencyKey string) (string, error) {
	// 1. Idempotency: bila key sudah pernah dieksekusi, kembalikan hasil lama.
	if rec, err := e.store.GetToolCallByKey(idempotencyKey); err == nil {
		return rec.Output, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	// 2. Tool harus terdaftar (allowlist).
	tool, err := e.registry.Get(toolName)
	if err != nil {
		return "", err
	}
	// 3. Eksekusi dengan timeout.
	ctx, cancel := context.WithTimeout(ctx, tool.Timeout())
	defer cancel()
	output, err := tool.Execute(ctx, args)
	status := "completed"
	if err != nil {
		status = "failed"
		output = "error: " + err.Error()
	}
	if len(output) > tool.MaxOutputBytes() {
		output = output[:tool.MaxOutputBytes()]
	}
	// 4. Rekam (idempotency key unik — race aman lewat constraint).
	argsJSON, _ := json.Marshal(args)
	if err := e.store.AddToolCall("tc_"+newID(), taskID, toolName, idempotencyKey, string(argsJSON), output, status); err != nil {
		e.log.Error("gagal merekam tool call", "error", err)
	}
	// 5. Audit trail (FR-018): setiap eksekusi tool tercatat.
	e.store.AddAuditEntry("agent", "tool:"+toolName, taskID, status, idempotencyKey)
	if status == "failed" {
		return output, errors.New(output)
	}
	return output, nil
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b)
}

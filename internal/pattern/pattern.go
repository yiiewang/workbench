// Package pattern 提供从已脱敏事件信号聚合成声明式工作流草案的纯函数。
// 本包只依赖标准库；调用方负责工具注册表/只读权限门禁。
package pattern

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	ErrPatternNotFound = errors.New("pattern: not found")
	ErrNoPattern       = errors.New("pattern: no eligible read-only steps")
)

// toolNameRe 拒绝 URL/路径/邮箱/空白：只允许 ASCII 小写字母、数字、_、-，长度 ≤64。
var toolNameRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

type StepSignal struct {
	Kind string // 仅 "tool.call" | "step.started"
	Name string // 归一化后的 "tool/<name>"
}

type Signature struct {
	ExecutionID        string
	OrgID, UserID      int64
	OccurredAt         string
	Steps              []string
	ExcludedWriteSteps int
}

type Pattern struct {
	Key                string
	Steps              []string
	Count              int
	LastSeenAt         string
	ExecutionIDs       []string
	ExcludedWriteSteps int
}

type Definition struct {
	Name       string   `json:"name,omitempty"`
	AllowWrite []string `json:"allowWrite,omitempty"`
	Steps      []Step   `json:"steps"`
}

type Step struct {
	ID   string         `json:"id"`
	Uses string         `json:"uses"`
	With map[string]any `json:"with,omitempty"`
}

// NormalizeToolName 校验原始事件字段（tool.call 裸名 / step.started uses）并归一为 "tool/<name>"。
func NormalizeToolName(kind, raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if kind == "step.started" {
		if !strings.HasPrefix(name, "tool/") {
			return "", fmt.Errorf("pattern: unsupported uses %q", raw)
		}
		name = strings.TrimPrefix(name, "tool/")
	}
	if !toolNameRe.MatchString(name) {
		return "", fmt.Errorf("pattern: invalid tool name %q", raw)
	}
	return "tool/" + name, nil
}

// NormalizeUses 接受裸工具名或已归一 "tool/<name>"，拒绝路径/URL/邮箱。
func NormalizeUses(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	name = strings.TrimPrefix(name, "tool/")
	if !toolNameRe.MatchString(name) {
		return "", fmt.Errorf("pattern: invalid tool uses %q", raw)
	}
	return "tool/" + name, nil
}

func ExtractSignature(execID string, orgID, userID int64, occurredAt string, signals []StepSignal, excludedWrite int) (Signature, error) {
	if strings.TrimSpace(execID) == "" {
		return Signature{}, errors.New("pattern: execution id required")
	}
	out := Signature{
		ExecutionID: execID, OrgID: orgID, UserID: userID,
		OccurredAt: occurredAt, Steps: make([]string, 0, len(signals)),
		ExcludedWriteSteps: excludedWrite,
	}
	for _, sig := range signals {
		if sig.Kind != "tool.call" && sig.Kind != "step.started" {
			continue
		}
		uses, err := NormalizeUses(sig.Name)
		if err != nil {
			return Signature{}, err
		}
		out.Steps = append(out.Steps, uses)
	}
	return out, nil
}

func signatureKey(steps []string) string {
	raw, _ := json.Marshal(steps)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func Cluster(sigs []Signature, minCount int, maxAgeDays int, now time.Time) []Pattern {
	if minCount < 1 {
		minCount = 3
	}
	if maxAgeDays < 1 {
		maxAgeDays = 30
	}
	cutoff := now.AddDate(0, 0, -maxAgeDays)
	type group struct {
		steps    []string
		execs    map[string]bool
		order    []string
		lastSeen string
		excluded int
		owner    int64
		orgID    int64
	}
	groups := map[string]*group{}
	for _, s := range sigs {
		if len(s.Steps) == 0 {
			continue
		}
		if t, err := parseOccurredAt(s.OccurredAt); err == nil && t.Before(cutoff) {
			continue
		}
		key := fmt.Sprintf("%d|%d|%s", s.OrgID, s.UserID, signatureKey(s.Steps))
		g, ok := groups[key]
		if !ok {
			g = &group{steps: append([]string{}, s.Steps...), execs: map[string]bool{}, orgID: s.OrgID, owner: s.UserID}
			groups[key] = g
		}
		if !g.execs[s.ExecutionID] {
			g.execs[s.ExecutionID] = true
			g.order = append(g.order, s.ExecutionID)
			g.excluded += s.ExcludedWriteSteps
		}
		if s.OccurredAt > g.lastSeen {
			g.lastSeen = s.OccurredAt
		}
	}
	out := make([]Pattern, 0, len(groups))
	for key, g := range groups {
		if len(g.order) < minCount {
			continue
		}
		out = append(out, Pattern{
			Key: key, Steps: g.steps, Count: len(g.order), LastSeenAt: g.lastSeen,
			ExecutionIDs: g.order, ExcludedWriteSteps: g.excluded,
		})
	}
	// 稳定排序：最近出现优先，Key 次之（不依赖 map 遍历顺序）。
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].LastSeenAt > out[i].LastSeenAt || (out[j].LastSeenAt == out[i].LastSeenAt && out[j].Key < out[i].Key) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// BuildDraft 生成声明式定义；省略 needs（nil=依赖前一步的顺序执行，非 [] 并行）。
func BuildDraft(p Pattern, name string) (Definition, error) {
	if strings.TrimSpace(name) == "" {
		return Definition{}, errors.New("pattern: name is required")
	}
	if len(p.Steps) == 0 {
		return Definition{}, ErrNoPattern
	}
	def := Definition{Name: strings.TrimSpace(name), Steps: make([]Step, 0, len(p.Steps))}
	for i, uses := range p.Steps {
		if _, err := NormalizeUses(uses); err != nil {
			return Definition{}, err
		}
		def.Steps = append(def.Steps, Step{ID: fmt.Sprintf("s%d", i+1), Uses: uses})
	}
	return def, nil
}

// parseOccurredAt 兼容 RFC3339 与 SQLite datetime('now') 文本。
func parseOccurredAt(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02 15:04:05", s)
}

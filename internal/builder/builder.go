// Package builder 把自然语言需求转为 P3-1 声明式业务定义草案。
// 生成物只经 business.ParseDefinition 严格解码进入系统；本包不执行任何生成内容。
package builder

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/yiiewang/workbench/internal/business"
)

var (
	ErrDisabled     = errors.New("builder: disabled")
	ErrInvalidInput = errors.New("builder: invalid input")
	ErrGenerate     = errors.New("builder: generation failed")
	ErrNoValidDraft = errors.New("builder: no valid draft")
)

const (
	MaxPromptRunes = 4000
	MaxAttempts    = 3
	MaxReplyBytes  = business.MaxJSONBytes
)

// Generator 给定 system/user 消息返回模型文本；实现不得开放工具调用。
type Generator interface {
	Generate(ctx context.Context, system, user string) (string, error)
}

type Request struct {
	Requirement string
	// Tools 只读工具清单，仅工作流通道使用；业务定义通道忽略。
	Tools []ToolBrief
}

// Attempt.Error 仅返回给调用方，不落库。
type Attempt struct {
	N     int
	Error string
}

type Result struct {
	Definition business.Definition
	RawJSON    string
	Attempts   []Attempt
}

type Builder struct {
	gen     Generator
	enabled bool
}

func New(gen Generator, enabled bool) *Builder {
	return &Builder{gen: gen, enabled: enabled && gen != nil}
}

func (b *Builder) Enabled() bool { return b != nil && b.enabled }

// Build 生成并严格解码定义，解码失败时带错误反馈重试，至多 MaxAttempts 次。
// Generator 出错不重试：ctx 已结束时返回 ctx.Err()，否则返回 ErrGenerate（不包装原始错误）。
func (b *Builder) Build(ctx context.Context, req Request) (Result, error) {
	if !b.Enabled() {
		return Result{}, ErrDisabled
	}
	requirement, ok := normalizeRequirement(req.Requirement)
	if !ok {
		return Result{}, ErrInvalidInput
	}
	var def business.Definition
	attempts, raw, err := b.run(ctx, SystemPrompt(), UserPrompt, RepairPrompt, requirement, func(raw string) error {
		d, err := business.ParseDefinition([]byte(raw))
		if err == nil {
			def = d
		}
		return err
	})
	if err != nil {
		return Result{Attempts: attempts}, err
	}
	return Result{Definition: def, RawJSON: raw, Attempts: attempts}, nil
}

func normalizeRequirement(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > MaxPromptRunes {
		return "", false
	}
	return s, true
}

// run 是两条生成通道共用的修复循环：每轮 Generate → ExtractJSON → parse；
// 成功返回去围栏后的 JSON。parse 失败的错误摘要进入下一轮修复 prompt。
func (b *Builder) run(
	ctx context.Context,
	system string,
	userPrompt func(requirement string) string,
	repairPrompt func(requirement, previousReply, parseErr string) string,
	requirement string,
	parse func(raw string) error,
) ([]Attempt, string, error) {
	var attempts []Attempt
	var lastReply, lastErr string
	for n := 1; n <= MaxAttempts; n++ {
		user := userPrompt(requirement)
		if n > 1 {
			user = repairPrompt(requirement, lastReply, lastErr)
		}
		reply, err := b.gen.Generate(ctx, system, user)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return attempts, "", ctxErr
			}
			return attempts, "", ErrGenerate
		}
		raw, err := ExtractJSON(reply)
		if err == nil {
			if err = parse(raw); err == nil {
				attempts = append(attempts, Attempt{N: n})
				return attempts, raw, nil
			}
		}
		lastReply = reply
		lastErr = truncateBytes(err.Error(), maxAttemptErrBytes)
		attempts = append(attempts, Attempt{N: n, Error: lastErr})
	}
	return attempts, "", ErrNoValidDraft
}

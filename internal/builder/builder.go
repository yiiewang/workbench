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
	requirement := strings.TrimSpace(req.Requirement)
	if requirement == "" || utf8.RuneCountInString(requirement) > MaxPromptRunes {
		return Result{}, ErrInvalidInput
	}
	var res Result
	var lastReply, lastErr string
	for n := 1; n <= MaxAttempts; n++ {
		user := UserPrompt(requirement)
		if n > 1 {
			user = RepairPrompt(requirement, lastReply, lastErr)
		}
		reply, err := b.gen.Generate(ctx, SystemPrompt(), user)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return res, ctxErr
			}
			return res, ErrGenerate
		}
		raw, err := ExtractJSON(reply)
		if err == nil {
			var d business.Definition
			if d, err = business.ParseDefinition([]byte(raw)); err == nil {
				res.Definition = d
				res.RawJSON = raw
				res.Attempts = append(res.Attempts, Attempt{N: n})
				return res, nil
			}
		}
		lastReply = reply
		lastErr = truncateBytes(err.Error(), maxAttemptErrBytes)
		res.Attempts = append(res.Attempts, Attempt{N: n, Error: lastErr})
	}
	return res, ErrNoValidDraft
}

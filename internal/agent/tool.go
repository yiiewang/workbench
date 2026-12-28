// Package agent 定义 Runtime 与工具执行管线契约；默认实现由 server 装配。
// 本包只依赖标准库，不引用 server/db/config/iris 类型。
package agent

import "context"

// ToolCall 一次模型发起的工具调用。
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

// ToolRequest 单次工具执行请求；Meta 承载调用方私有上下文（如 grant/step），契约不解析其内容。
type ToolRequest struct {
	Call ToolCall
	Meta map[string]any
}

// ToolOutcome 单次工具执行结果；业务拒绝/成功由 stage 写入 Result，静态路径的 Go error 写入 Err。
type ToolOutcome struct {
	Result any
	Err    error
}

// ToolStage 管线阶段；不调用 next 即短路，也可设置 outcome 后返回 error 表示管线错误。
type ToolStage interface {
	Name() string
	Handle(ctx context.Context, req *ToolRequest, outcome *ToolOutcome, next func(context.Context) error) error
}

// ToolStageFunc 适配函数类型为 ToolStage。
type ToolStageFunc struct {
	StageName string
	Fn        func(ctx context.Context, req *ToolRequest, outcome *ToolOutcome, next func(context.Context) error) error
}

func (f ToolStageFunc) Name() string { return f.StageName }
func (f ToolStageFunc) Handle(ctx context.Context, req *ToolRequest, outcome *ToolOutcome, next func(context.Context) error) error {
	return f.Fn(ctx, req, outcome, next)
}

// ToolPipeline 按注册顺序执行阶段；无状态，可并发 Run（各 stage 实现须无状态或每次调用新建）。
type ToolPipeline struct {
	stages []ToolStage
}

func NewToolPipeline(stages ...ToolStage) *ToolPipeline {
	cp := make([]ToolStage, len(stages))
	copy(cp, stages)
	return &ToolPipeline{stages: cp}
}

// Run 执行管线；outcome 为 nil 时内部创建但不返回。stage 返回非 nil error 时立即停止并原样返回。
func (p *ToolPipeline) Run(ctx context.Context, req *ToolRequest, outcome *ToolOutcome) error {
	if outcome == nil {
		outcome = &ToolOutcome{}
	}
	if p == nil || len(p.stages) == 0 {
		return nil
	}
	var run func(int, context.Context) error
	run = func(i int, c context.Context) error {
		if i >= len(p.stages) {
			return nil
		}
		return p.stages[i].Handle(c, req, outcome, func(nextCtx context.Context) error {
			return run(i+1, nextCtx)
		})
	}
	return run(0, ctx)
}

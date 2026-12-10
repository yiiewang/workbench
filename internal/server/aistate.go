package server

// 任务状态与作用域：只负责「调度控制」，内容归 memories（全系统唯一一套记忆）。
//
//   - 读：执行前由 runner 把「第几轮 + 状态」注入 prompt
//   - 写：模型可调 update_state 改 status（只在任务作用域内可见，对话里不注册）
//   - meta（事件游标、打扰预算）是系统字段，模型不可写
//
// 内容型进展（做过什么、结论是什么）一律走 remember / recall，与对话共用同一张表。

import (
	"context"
	"fmt"
	"strings"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
)

type jobScopeKey struct{}

// withJobScope 标记「本次执行属于哪个任务」
func withJobScope(ctx context.Context, jobID int64) context.Context {
	if jobID <= 0 {
		return ctx
	}
	return context.WithValue(ctx, jobScopeKey{}, jobID)
}

// jobIDFrom 取任务作用域（0 = 非任务执行）
func jobIDFrom(ctx context.Context) int64 {
	if ctx == nil {
		return 0
	}
	if v, ok := ctx.Value(jobScopeKey{}).(int64); ok {
		return v
	}
	return 0
}

// jobIDFromIris 工具侧读取任务作用域
func jobIDFromIris(ctx iris.Context) int64 {
	if ctx == nil {
		return 0
	}
	if v, ok := ctx.Values().Get("jobID").(int64); ok {
		return v
	}
	return 0
}

// statePreamble 把任务的调度状态渲染成 prompt 前缀；没有状态行时返回空串。
// 只描述「第几轮、什么状态」——进展正文属于记忆，由 memoryPreamble 注入。
func statePreamble(st *db.JobState) string {
	if st == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("## 这个任务的运行状态\n")
	fmt.Fprintf(&b, "第 %d 轮", st.Iteration+1)
	if st.LastRunAt != "" {
		fmt.Fprintf(&b, "，上次 %s", st.LastRunAt)
	}
	if st.Status != "" {
		fmt.Fprintf(&b, "，状态 %s", st.Status)
	}
	b.WriteString("\n")
	if st.Status == db.JobStateDone {
		b.WriteString("目标已标记完成：除非用户明确要求继续，不要重复推进，也不要再发通知。\n")
	}
	b.WriteString("\n")
	return b.String()
}

// jobContextPreamble 任务执行前缀：既有进展（job_state）+ 长期记忆（与对话共用一张表）。
// 取最近+pinned 而不是按任务名过滤：任务名往往不含记忆里的关键词，
// 过滤会让「对话里说过的事」在任务里看不到，违背共享的初衷。
func (s *Server) jobContextPreamble(ctx context.Context, jobID int64) string {
	state := s.loadStatePreamble(ctx, jobID)
	if jobID <= 0 || s.db == nil {
		return state
	}
	job, err := s.db.GetAIJobAny(ctx, jobID)
	if err != nil || job == nil {
		return state
	}
	return state + s.memoryPreamble(ctx, job.OrgID, job.UserID, "")
}

// loadStatePreamble 读任务状态（读失败当作没有，不阻塞执行）
func (s *Server) loadStatePreamble(ctx context.Context, jobID int64) string {
	if jobID <= 0 || s.db == nil {
		return ""
	}
	st, err := s.db.GetJobState(ctx, jobID)
	if err != nil {
		return ""
	}
	return statePreamble(st)
}

// updateStateTool 只改调度状态（active / paused / done）。
// 进展内容不放这里：那是记忆的事（remember / recall），全系统只有一套。
func updateStateTool() aiTool {
	return aiTool{
		Name: "update_state",
		Desc: "改本任务的调度状态：active 继续按计划跑、paused 暂停、done 表示目标已达成且不再触发。" +
			"只改状态；进展与结论请用 remember 记进长期记忆（跨轮、跨任务共享）。",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"status": map[string]any{
					"type":        "string",
					"enum":        []string{"active", "paused", "done"},
					"description": "任务调度状态；done 后不再触发",
				},
			},
			"required": []string{"status"},
		},
		Exec: execUpdateState,
	}
}

// execUpdateState 只写 status
func execUpdateState(s *Server, ctx iris.Context, args map[string]any) any {
	jobID := jobIDFromIris(ctx)
	if jobID <= 0 {
		return map[string]any{"error": "update_state 只能在定时任务内使用"}
	}
	if s.db == nil {
		return map[string]any{"error": "db unavailable"}
	}
	status, _ := args["status"].(string)
	switch status {
	case db.JobStateActive, db.JobStatePaused, db.JobStateDone:
	default:
		return map[string]any{"error": "status 只能是 active / paused / done"}
	}

	dbCtx := ctx.Request().Context()
	if err := s.db.EnsureJobState(dbCtx, jobID, status); err != nil {
		return map[string]any{"error": "初始化状态失败：" + err.Error()}
	}
	ok, err := s.db.UpdateJobStateStatus(dbCtx, jobID, status)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	if !ok {
		return map[string]any{"error": "任务状态不存在"}
	}
	return map[string]any{"ok": true, "jobId": jobID, "status": status}
}

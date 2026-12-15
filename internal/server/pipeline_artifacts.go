package server

// 编排运行明细外置：每次运行结束时把步骤明细写一份到
// 用户根下 /runs/_pipeline/<runId>/steps.json。
//
// 分工：
//   - 库里 pipeline_runs 仍是权威副本（列表 / 详情 / 重跑都以库为准）；
//   - 文件是给用户看的可读产物：目录不隐藏，可直接浏览、grep、清理；
//   - 该路径属于过程数据载荷子树（procdata），RAG 与 query_activity(files)
//     都会跳过它，不会把步骤 JSON 收进语义检索；
//   - 保留策略按「最近 N 次 + 到期」清理（process_data.go 的 RunRoots）。
//
// 写失败只记 warn，绝不影响运行结果——外置是附产物，不能把一次成功的运行变失败。

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/procdata"
)

// pipelineRunIDRe 运行 id 允许的形态：调用方生成 uuid，但 HTTP 直调可能传任意串，
// 拼路径前必须挡掉 `..` 与分隔符（与步骤 id 同一套字符集，1-64 位）。
var pipelineRunIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// runDetailDir 返回某次运行的外置目录（相对用户根）；runID 非法时返回空串
func runDetailDir(root, runID string) string {
	if root == "" || !pipelineRunIDRe.MatchString(runID) {
		return ""
	}
	return filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(procdata.RunDetails, "/")), runID)
}

// writeRunDetail 落一份 steps.json；调用方已确保是终态（done / failed）。
func (s *Server) writeRunDetail(orgID, userID int64, runID, status, errMsg string, results any) {
	if s.db == nil || s.serDirAbs == "" {
		return
	}
	root := s.userRootByOwner(context.Background(), orgID, userID)
	dir := runDetailDir(root, runID)
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		slog.Warn("pipeline run detail mkdir failed", "run", runID, "err", err)
		return
	}
	payload := map[string]any{
		"runId":      runID,
		"status":     status,
		"error":      errMsg,
		"finishedAt": time.Now().Format(time.RFC3339),
		"steps":      results,
	}
	// Indent：这是给人看的产物，行号/字段对齐比体积重要（步骤输出本身已有截断）
	body, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		slog.Warn("pipeline run detail marshal failed", "run", runID, "err", err)
		return
	}
	if err := os.WriteFile(filepath.Join(dir, "steps.json"), body, 0o644); err != nil {
		slog.Warn("pipeline run detail write failed", "run", runID, "err", err)
	}
}

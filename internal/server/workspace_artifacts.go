package server

import (
	"context"
	"log/slog"
	"time"

	"github.com/kataras/iris/v12"

	"github.com/yiiewang/workbench/internal/capability"
	"github.com/yiiewang/workbench/internal/workspace"
)

// workspace_artifacts.go：S3 Workspace/Artifact 元数据的 server 侧影子埋点 helper。
// 所有操作 best-effort：禁用/未装配/出错仅短路或 warn，绝不改变文件操作结果。

func (s *Server) workspaceRecordWrite(orgID, userID int64, rootAbs, relPath, producedBy, execID, stepID string) {
	if s == nil {
		return
	}
	store := s.capabilities().Store()
	if store == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := store.RecordWrite(ctx, capability.StoreWriteRequest{
		OrgID: orgID, UserID: userID, RootAbs: rootAbs, Path: relPath,
		ProducedBy: producedBy, ExecutionID: execID, StepID: stepID,
	})
	if err != nil {
		slog.Warn("workspace artifact shadow failed", "op", "record", "path", relPath, "err", err)
	}
}

// workspaceRecordToolWrite 记录 AI 工具写入（含 chat/pipeline/job 工具步）产生的 artifact。
func (s *Server) workspaceRecordToolWrite(ctx iris.Context, relPath string) {
	if s == nil || ctx == nil {
		return
	}
	root := s.userRoot(ctx)
	if root == "" {
		return
	}
	runCtx := aiToolRunCtx(ctx)
	execID := executionIDFromContext(runCtx)
	stepID := executionStepIDFromContext(runCtx)
	producedBy := "unknown"
	if execID != "" {
		if src, _, ok := executionSourceValueFromContext(runCtx); ok {
			producedBy = src
		}
	}
	s.workspaceRecordWrite(currentOrgID(ctx), currentUserID(ctx), root, relPath, producedBy, execID, stepID)
}

// workspaceRecordUpload 记录 HTTP 上传产生的 artifact。
func (s *Server) workspaceRecordUpload(ctx iris.Context, rootAbs, relPath string) {
	if s == nil || ctx == nil {
		return
	}
	s.workspaceRecordWrite(currentOrgID(ctx), currentUserID(ctx), rootAbs, relPath, "upload", "", "")
}

func (s *Server) workspaceMovePath(orgID, userID int64, oldPath, newPath string) {
	if s == nil {
		return
	}
	store := s.capabilities().Store()
	if store == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := store.MovePath(ctx, orgID, userID, oldPath, newPath); err != nil {
		slog.Warn("workspace artifact shadow failed", "op", "move", "from", oldPath, "to", newPath, "err", err)
	}
}

func (s *Server) workspaceDeletePath(orgID, userID int64, targetPath string) {
	if s == nil {
		return
	}
	store := s.capabilities().Store()
	if store == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := store.DeletePath(ctx, orgID, userID, targetPath); err != nil {
		slog.Warn("workspace artifact shadow failed", "op", "delete", "path", targetPath, "err", err)
	}
}

func (s *Server) workspaceRenameTaskRefs(orgID, userID int64, oldPath, newPath string) {
	if s == nil {
		return
	}
	store := s.capabilities().Store()
	if store == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := store.RenameTaskRefs(ctx, orgID, userID, oldPath, newPath); err != nil {
		slog.Warn("workspace artifact shadow failed", "op", "rename_task_refs", "from", oldPath, "to", newPath, "err", err)
	}
}

// workspaceListByTask 供后续读取/测试使用：经 Service 按 tasks.files 派生任务关联 artifacts。
func (s *Server) workspaceListByTask(orgID, userID int64, taskID string) []workspace.Artifact {
	if s == nil {
		return nil
	}
	store := s.capabilities().Store()
	if store == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	list, err := store.ListByTask(ctx, orgID, userID, taskID)
	if err != nil {
		slog.Warn("workspace artifact list by task failed", "task", taskID, "err", err)
		return nil
	}
	return convertStoreArtifacts(list)
}

package workspace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// WriteObservation 一次文件写入的观测（server 埋点传入）。
type WriteObservation struct {
	OrgID       int64
	UserID      int64
	RootAbs     string // 用户根绝对路径（仅用于读文件计算 hash/size，不用于路径授权）
	Path        string // 用户根相对路径
	ProducedBy  string
	ExecutionID string
	StepID      string
}

// Service 是 Workspace/Artifact 元数据服务（影子索引：失败只由调用方 warn，不影响文件操作）。
type Service struct {
	store   Store
	tasks   TaskFiles
	enabled bool
}

func NewService(store Store, tasks TaskFiles, enabled bool) *Service {
	return &Service{store: store, tasks: tasks, enabled: enabled && store != nil}
}

func (s *Service) Enabled() bool { return s != nil && s.enabled }

// EnsureDefaultWorkspace 懒创建默认工作区（root_path=""、is_default=1、name="Personal"）。
func (s *Service) EnsureDefaultWorkspace(ctx context.Context, orgID, userID int64) (Workspace, error) {
	if !s.Enabled() {
		return Workspace{}, ErrDisabled
	}
	ws, err := s.store.GetDefaultWorkspace(ctx, orgID, userID)
	if err == nil {
		return ws, nil
	}
	if !errors.Is(err, ErrWorkspaceNotFound) {
		return Workspace{}, err
	}
	candidate := Workspace{
		ID: uuid.NewString(), OrgID: orgID, UserID: userID,
		Name: "Personal", RootPath: "", IsDefault: true, Template: "personal",
	}
	if err := s.store.CreateWorkspace(ctx, candidate); err != nil {
		if errors.Is(err, ErrWorkspaceConflict) {
			return s.store.GetDefaultWorkspace(ctx, orgID, userID)
		}
		return Workspace{}, err
	}
	return candidate, nil
}

// selectWorkspaceForPath 选择 root_path 与 path 最长目录前缀匹配的工作区；无则默认工作区。
func (s *Service) selectWorkspaceForPath(ctx context.Context, orgID, userID int64, relPath string) (Workspace, error) {
	list, err := s.store.ListWorkspaces(ctx, orgID, userID)
	if err != nil {
		return Workspace{}, err
	}
	var best Workspace
	bestLen := -1
	for _, ws := range list {
		if ws.RootPath == "" {
			continue
		}
		if matchWorkspaceRoot(relPath, ws.RootPath) && len(ws.RootPath) > bestLen {
			best = ws
			bestLen = len(ws.RootPath)
		}
	}
	if bestLen >= 0 {
		return best, nil
	}
	return s.EnsureDefaultWorkspace(ctx, orgID, userID)
}

// RecordWrite 记录/更新一次文件写入产生的 artifact 元数据（best-effort）。
func (s *Service) RecordWrite(ctx context.Context, obs WriteObservation) error {
	if !s.Enabled() {
		return nil
	}
	if obs.OrgID <= 0 || obs.UserID <= 0 || obs.RootAbs == "" {
		return fmt.Errorf("%w: missing owner or root", ErrInvalidPath)
	}
	rel, err := NormalizeFilePath(obs.Path)
	if err != nil {
		return err
	}
	if isExcludedArtifactPath(rel) {
		return nil
	}
	abs := filepath.Join(obs.RootAbs, filepath.FromSlash(rel))
	info, err := os.Lstat(abs)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	// 元数据只读索引，不成为路径授权：再做一次 realpath 根内复验，防中间目录符号链接逃逸。
	realAbs, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil
	}
	realRoot, err := filepath.EvalSymlinks(obs.RootAbs)
	if err != nil {
		return nil
	}
	relToRoot, err := filepath.Rel(realRoot, realAbs)
	if err != nil || relToRoot == ".." || strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) || filepath.IsAbs(relToRoot) {
		return nil
	}
	size := info.Size()
	sha := ""
	if f, err := os.Open(realAbs); err == nil {
		h := sha256.New()
		if _, err := io.Copy(h, f); err == nil {
			sha = hex.EncodeToString(h.Sum(nil))
		}
		_ = f.Close()
	}
	ws, err := s.selectWorkspaceForPath(ctx, obs.OrgID, obs.UserID, rel)
	if err != nil {
		return err
	}
	producedBy := strings.TrimSpace(obs.ProducedBy)
	if producedBy == "" {
		producedBy = "unknown"
	}
	// 元数据操作使用独立短超时，避免被已取消的请求 ctx 拖累。
	mctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err = s.store.UpsertArtifact(mctx, Artifact{
		ID: uuid.NewString(), OrgID: obs.OrgID, UserID: obs.UserID,
		WorkspaceID: ws.ID, Path: rel, Kind: "file",
		SizeBytes: size, SHA256: sha,
		ProducedBy: producedBy, ExecutionID: obs.ExecutionID, StepID: obs.StepID,
	})
	return err
}

// MovePath 文件/目录移动后更新 artifact 元数据（不触碰磁盘）。
func (s *Service) MovePath(ctx context.Context, orgID, userID int64, oldPath, newPath string) error {
	if !s.Enabled() {
		return nil
	}
	oldRel, err := NormalizeFilePath(oldPath)
	if err != nil {
		return err
	}
	newRel, err := NormalizeFilePath(newPath)
	if err != nil {
		return err
	}
	mctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := s.EnsureDefaultWorkspace(mctx, orgID, userID); err != nil {
		return err
	}
	return s.store.MoveArtifact(mctx, orgID, userID, oldRel, newRel)
}

// DeletePath 文件/目录删除后清理 artifact 元数据（不触碰磁盘）。
func (s *Service) DeletePath(ctx context.Context, orgID, userID int64, targetPath string) error {
	if !s.Enabled() {
		return nil
	}
	rel, err := NormalizeFilePath(targetPath)
	if err != nil {
		return err
	}
	mctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.store.DeleteArtifact(mctx, orgID, userID, rel)
}

// RenameTaskRefs 同步任务 files 引用（rename/move 后的唯一 Service 出口）。
func (s *Service) RenameTaskRefs(ctx context.Context, orgID, userID int64, oldPath, newPath string) (int, error) {
	if !s.Enabled() || s.tasks == nil {
		return 0, nil
	}
	oldRel, err := NormalizeFilePath(oldPath)
	if err != nil {
		return 0, err
	}
	newRel, err := NormalizeFilePath(newPath)
	if err != nil {
		return 0, err
	}
	mctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.tasks.RenameTaskFileRefs(mctx, orgID, userID, oldRel, newRel)
}

// CreateWorkspace 创建自定义工作区（rootPath 必须为非空子目录）。
func (s *Service) CreateWorkspace(ctx context.Context, orgID, userID int64, name, rootPath, template string) (Workspace, error) {
	if !s.Enabled() {
		return Workspace{}, ErrDisabled
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return Workspace{}, fmt.Errorf("%w: invalid workspace name", ErrInvalidWorkspace)
	}
	if strings.TrimSpace(rootPath) == "" || strings.TrimSpace(rootPath) == "/" || strings.TrimSpace(rootPath) == "\\" {
		return Workspace{}, fmt.Errorf("%w: custom workspace requires non-empty root_path", ErrInvalidPath)
	}
	root, err := NormalizeWorkspaceRoot(rootPath)
	if err != nil {
		return Workspace{}, err
	}
	if root == "" {
		return Workspace{}, fmt.Errorf("%w: custom workspace requires non-empty root_path", ErrInvalidPath)
	}
	if template == "" {
		template = "custom"
	}
	ws := Workspace{
		ID: uuid.NewString(), OrgID: orgID, UserID: userID,
		Name: name, RootPath: root, IsDefault: false, Template: template,
	}
	if err := s.store.CreateWorkspace(ctx, ws); err != nil {
		return Workspace{}, err
	}
	return ws, nil
}

func (s *Service) GetWorkspace(ctx context.Context, orgID, userID int64, id string) (Workspace, error) {
	if !s.Enabled() {
		return Workspace{}, ErrDisabled
	}
	ws, err := s.store.GetWorkspace(ctx, id)
	if err != nil {
		return Workspace{}, err
	}
	if ws.OrgID != orgID || ws.UserID != userID {
		return Workspace{}, ErrWorkspaceNotFound
	}
	return ws, nil
}

func (s *Service) ListWorkspaces(ctx context.Context, orgID, userID int64) ([]Workspace, error) {
	if !s.Enabled() {
		return nil, ErrDisabled
	}
	return s.store.ListWorkspaces(ctx, orgID, userID)
}

// DeleteWorkspace 仅删除元数据（artifacts 级联），不触碰磁盘文件。
func (s *Service) DeleteWorkspace(ctx context.Context, orgID, userID int64, id string) error {
	if !s.Enabled() {
		return ErrDisabled
	}
	return s.store.DeleteWorkspace(ctx, orgID, userID, id)
}

func (s *Service) ListArtifacts(ctx context.Context, orgID, userID int64, workspaceID string, limit int) ([]Artifact, error) {
	if !s.Enabled() {
		return nil, ErrDisabled
	}
	return s.store.ListArtifacts(ctx, orgID, userID, workspaceID, limit)
}

// ListByTask 通过 tasks.files 派生任务关联的 artifacts（不扫描磁盘）。
func (s *Service) ListByTask(ctx context.Context, orgID, userID int64, taskID string) ([]Artifact, error) {
	if !s.Enabled() {
		return nil, ErrDisabled
	}
	if s.tasks == nil {
		return nil, nil
	}
	files, err := s.tasks.TaskFiles(ctx, orgID, userID, taskID)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, nil
	}
	seen := make(map[string]bool, len(files))
	paths := make([]string, 0, len(files))
	for _, f := range files {
		rel, err := NormalizeFilePath(f)
		if err != nil {
			slog.Warn("workspace: skip invalid task file path", "task", taskID, "path", f, "err", err)
			continue
		}
		if seen[rel] {
			continue
		}
		seen[rel] = true
		paths = append(paths, rel)
	}
	if len(paths) == 0 {
		return nil, nil
	}
	return s.store.ListArtifactsByPaths(ctx, orgID, userID, paths)
}

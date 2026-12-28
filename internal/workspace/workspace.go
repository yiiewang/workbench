package workspace

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode"

	"github.com/yiiewang/workbench/internal/procdata"
)

var (
	ErrDisabled          = errors.New("workspace: disabled")
	ErrWorkspaceNotFound = errors.New("workspace: workspace not found")
	ErrArtifactNotFound  = errors.New("workspace: artifact not found")
	ErrInvalidPath       = errors.New("workspace: invalid path")
	ErrInvalidWorkspace  = errors.New("workspace: invalid workspace")
	ErrWorkspaceConflict = errors.New("workspace: workspace conflict")
	ErrArtifactConflict  = errors.New("workspace: artifact conflict")
)

// Workspace 元数据（不拥有磁盘目录，只是用户根下某路径范围的逻辑分组）。
type Workspace struct {
	ID        string
	OrgID     int64
	UserID    int64
	Name      string
	RootPath  string // 相对用户根；"" 仅用于默认工作区
	IsDefault bool
	Template  string
	CreatedAt string
	UpdatedAt string
}

// Artifact 文件产物元数据（用户根相对路径）。
type Artifact struct {
	ID          string
	OrgID       int64
	UserID      int64
	WorkspaceID string
	Path        string
	Kind        string
	SizeBytes   int64
	SHA256      string
	Version     int
	ProducedBy  string
	ExecutionID string
	StepID      string
	CreatedAt   string
	UpdatedAt   string
}

// Store 持久化接口；S3 由 *db.DB 实现。
type Store interface {
	GetWorkspace(ctx context.Context, id string) (Workspace, error)
	GetDefaultWorkspace(ctx context.Context, orgID, userID int64) (Workspace, error)
	CreateWorkspace(ctx context.Context, ws Workspace) error
	ListWorkspaces(ctx context.Context, orgID, userID int64) ([]Workspace, error)
	DeleteWorkspace(ctx context.Context, orgID, userID int64, id string) error
	FindWorkspaceByRoot(ctx context.Context, orgID, userID int64, rootPath string) (Workspace, bool, error)

	UpsertArtifact(ctx context.Context, art Artifact) (Artifact, error)
	GetArtifactByPath(ctx context.Context, workspaceID, path string) (Artifact, error)
	ListArtifacts(ctx context.Context, orgID, userID int64, workspaceID string, limit int) ([]Artifact, error)
	ListArtifactsByPaths(ctx context.Context, orgID, userID int64, paths []string) ([]Artifact, error)
	MoveArtifact(ctx context.Context, orgID, userID int64, oldPath, newPath string) error
	DeleteArtifact(ctx context.Context, orgID, userID int64, path string) error
}

// TaskFiles 任务文件引用适配（既有 tasks.files 为用户根相对路径）。
type TaskFiles interface {
	TaskFiles(ctx context.Context, orgID, userID int64, taskID string) ([]string, error)
	RenameTaskFileRefs(ctx context.Context, orgID, userID int64, oldPath, newPath string) (int, error)
}

// NormalizeFilePath 归一用户根相对文件路径：
// 反斜杠转 "/"；先按 "/" 切段拒绝 "."/".." 段（a/../b 直接拒绝）；去重复斜杠/前导尾随斜杠；
// 拒绝空串、控制字符、Windows 盘符；返回无前导 "/" 的规范路径。
func NormalizeFilePath(input string) (string, error) {
	raw := strings.ReplaceAll(input, "\\", "/")
	for _, r := range raw {
		if r < 0x20 || r == 0x7f || unicode.IsControl(r) {
			return "", fmt.Errorf("%w: control character", ErrInvalidPath)
		}
	}
	if len(raw) >= 2 && raw[1] == ':' && ((raw[0] >= 'a' && raw[0] <= 'z') || (raw[0] >= 'A' && raw[0] <= 'Z')) {
		return "", fmt.Errorf("%w: drive path not allowed", ErrInvalidPath)
	}
	parts := strings.Split(raw, "/")
	kept := make([]string, 0, len(parts))
	for _, seg := range parts {
		if seg == "" {
			continue
		}
		if seg == "." || seg == ".." {
			return "", fmt.Errorf("%w: path segment %q not allowed", ErrInvalidPath, seg)
		}
		kept = append(kept, seg)
	}
	if len(kept) == 0 {
		return "", fmt.Errorf("%w: empty path", ErrInvalidPath)
	}
	clean := path.Clean(strings.Join(kept, "/"))
	if clean == "" || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("%w: %q", ErrInvalidPath, input)
	}
	return clean, nil
}

// NormalizeWorkspaceRoot 归一工作区根目录：空串或 "/" 返回 ""（仅默认工作区使用）；
// 非空时按文件路径规则归一，并拒绝 procdata 载荷子树与点开头目录段。
func NormalizeWorkspaceRoot(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" || trimmed == "/" || trimmed == "\\" {
		return "", nil
	}
	clean, err := NormalizeFilePath(trimmed)
	if err != nil {
		return "", err
	}
	if procdata.InPayload("/"+clean+"/") || clean == "workbench" || clean == "runs/_pipeline" {
		return "", fmt.Errorf("%w: reserved process data path", ErrInvalidPath)
	}
	for _, seg := range strings.Split(clean, "/") {
		if strings.HasPrefix(seg, ".") {
			return "", fmt.Errorf("%w: hidden directory not allowed", ErrInvalidPath)
		}
	}
	return clean, nil
}

func isExcludedArtifactPath(rel string) bool {
	if procdata.InPayload("/" + rel) {
		return true
	}
	for _, seg := range strings.Split(rel, "/") {
		if strings.HasPrefix(seg, ".") {
			return true
		}
	}
	return false
}

// matchWorkspaceRoot 判断 path 是否位于 root 目录边界内（root 非空）。
func matchWorkspaceRoot(path, root string) bool {
	if root == "" {
		return true
	}
	return path == root || strings.HasPrefix(path, root+"/")
}

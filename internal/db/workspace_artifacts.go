package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yiiewang/workbench/internal/workspace"
)

// workspace_artifacts.go：*DB 实现 workspace.Store 与 workspace.TaskFiles。
// 元数据只做索引，不改变磁盘文件；任务关联复用既有 tasks.files。

var (
	_ workspace.Store     = (*DB)(nil)
	_ workspace.TaskFiles = (*DB)(nil)
)

const artifactPrefixLenExtra = 1

// sqliteUniqueConflict 判断是否 UNIQUE 约束冲突。
func sqliteUniqueConflict(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") || strings.Contains(msg, "constraint failed: UNIQUE")
}

func scanWorkspace(scanner interface{ Scan(...any) error }) (workspace.Workspace, error) {
	var ws workspace.Workspace
	var isDefault int
	err := scanner.Scan(&ws.ID, &ws.OrgID, &ws.UserID, &ws.Name, &ws.RootPath, &isDefault, &ws.Template, &ws.CreatedAt, &ws.UpdatedAt)
	if err != nil {
		return workspace.Workspace{}, err
	}
	ws.IsDefault = isDefault != 0
	return ws, nil
}

const workspaceCols = `id, org_id, user_id, name, root_path, is_default, template, created_at, updated_at`

func (d *DB) GetWorkspace(ctx context.Context, id string) (workspace.Workspace, error) {
	row := d.conn.QueryRowContext(ctx, `SELECT `+workspaceCols+` FROM workspaces WHERE id = ?`, id)
	ws, err := scanWorkspace(row)
	if err == sql.ErrNoRows {
		return workspace.Workspace{}, workspace.ErrWorkspaceNotFound
	}
	return ws, err
}

func (d *DB) GetDefaultWorkspace(ctx context.Context, orgID, userID int64) (workspace.Workspace, error) {
	row := d.conn.QueryRowContext(ctx,
		`SELECT `+workspaceCols+` FROM workspaces WHERE org_id = ? AND user_id = ? AND is_default = 1`, orgID, userID)
	ws, err := scanWorkspace(row)
	if err == sql.ErrNoRows {
		return workspace.Workspace{}, workspace.ErrWorkspaceNotFound
	}
	return ws, err
}

func (d *DB) FindWorkspaceByRoot(ctx context.Context, orgID, userID int64, rootPath string) (workspace.Workspace, bool, error) {
	row := d.conn.QueryRowContext(ctx,
		`SELECT `+workspaceCols+` FROM workspaces WHERE org_id = ? AND user_id = ? AND root_path = ?`, orgID, userID, rootPath)
	ws, err := scanWorkspace(row)
	if err == sql.ErrNoRows {
		return workspace.Workspace{}, false, nil
	}
	if err != nil {
		return workspace.Workspace{}, false, err
	}
	return ws, true, nil
}

func (d *DB) CreateWorkspace(ctx context.Context, ws workspace.Workspace) error {
	isDefault := 0
	if ws.IsDefault {
		isDefault = 1
	}
	_, err := d.conn.ExecContext(ctx,
		`INSERT INTO workspaces (id, org_id, user_id, name, root_path, is_default, template) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ws.ID, ws.OrgID, ws.UserID, ws.Name, ws.RootPath, isDefault, ws.Template)
	if sqliteUniqueConflict(err) {
		return workspace.ErrWorkspaceConflict
	}
	return err
}

func (d *DB) ListWorkspaces(ctx context.Context, orgID, userID int64) ([]workspace.Workspace, error) {
	rows, err := d.conn.QueryContext(ctx,
		`SELECT `+workspaceCols+` FROM workspaces WHERE org_id = ? AND user_id = ? ORDER BY is_default DESC, name ASC`, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]workspace.Workspace, 0)
	for rows.Next() {
		ws, err := scanWorkspace(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ws)
	}
	return out, rows.Err()
}

func (d *DB) DeleteWorkspace(ctx context.Context, orgID, userID int64, id string) error {
	res, err := d.conn.ExecContext(ctx, `DELETE FROM workspaces WHERE id = ? AND org_id = ? AND user_id = ?`, id, orgID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return workspace.ErrWorkspaceNotFound
	}
	return nil
}

const artifactCols = `id, org_id, user_id, workspace_id, path, kind, size_bytes, sha256, version, produced_by, execution_id, step_id, created_at, updated_at`

func scanArtifact(scanner interface{ Scan(...any) error }) (workspace.Artifact, error) {
	var a workspace.Artifact
	err := scanner.Scan(&a.ID, &a.OrgID, &a.UserID, &a.WorkspaceID, &a.Path, &a.Kind, &a.SizeBytes,
		&a.SHA256, &a.Version, &a.ProducedBy, &a.ExecutionID, &a.StepID, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func (d *DB) GetArtifactByPath(ctx context.Context, workspaceID, path string) (workspace.Artifact, error) {
	row := d.conn.QueryRowContext(ctx, `SELECT `+artifactCols+` FROM artifacts WHERE workspace_id = ? AND path = ?`, workspaceID, path)
	a, err := scanArtifact(row)
	if err == sql.ErrNoRows {
		return workspace.Artifact{}, workspace.ErrArtifactNotFound
	}
	return a, err
}

func (d *DB) UpsertArtifact(ctx context.Context, art workspace.Artifact) (workspace.Artifact, error) {
	if art.WorkspaceID == "" || art.Path == "" {
		return workspace.Artifact{}, fmt.Errorf("%w: workspace_id and path are required", workspace.ErrInvalidPath)
	}
	if art.OrgID <= 0 || art.UserID <= 0 {
		return workspace.Artifact{}, fmt.Errorf("%w: org/user required", workspace.ErrInvalidWorkspace)
	}
	if art.Kind == "" {
		art.Kind = "file"
	}
	if art.ID == "" {
		return workspace.Artifact{}, fmt.Errorf("%w: artifact id required", workspace.ErrInvalidWorkspace)
	}
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		res, err := d.upsertArtifactOnce(ctx, art)
		if err == nil {
			return res, nil
		}
		lastErr = err
		if !sqliteUniqueConflict(err) {
			break
		}
	}
	return workspace.Artifact{}, lastErr
}

func (d *DB) upsertArtifactOnce(ctx context.Context, art workspace.Artifact) (workspace.Artifact, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return workspace.Artifact{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var existingSHA string
	var existingVersion int
	err = tx.QueryRowContext(ctx,
		`SELECT sha256, version FROM artifacts WHERE workspace_id = ? AND path = ?`, art.WorkspaceID, art.Path).
		Scan(&existingSHA, &existingVersion)
	switch {
	case err == sql.ErrNoRows:
		version := art.Version
		if version <= 0 {
			version = 1
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO artifacts (id, org_id, user_id, workspace_id, path, kind, size_bytes, sha256, version, produced_by, execution_id, step_id)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			art.ID, art.OrgID, art.UserID, art.WorkspaceID, art.Path, art.Kind, art.SizeBytes, art.SHA256, version,
			art.ProducedBy, art.ExecutionID, art.StepID); err != nil {
			return workspace.Artifact{}, err
		}
	case err != nil:
		return workspace.Artifact{}, err
	default:
		version := existingVersion
		sha := existingSHA
		if art.SHA256 != "" && art.SHA256 != existingSHA {
			version++
			sha = art.SHA256
		}
		// sha 相同或未知（空）时保留 version 与既有 sha，仅更新非版本字段。
		if _, err := tx.ExecContext(ctx,
			`UPDATE artifacts SET size_bytes = ?, sha256 = ?, version = ?, produced_by = ?, execution_id = ?, step_id = ?, updated_at = datetime('now')
			 WHERE workspace_id = ? AND path = ?`,
			art.SizeBytes, sha, version, art.ProducedBy, art.ExecutionID, art.StepID, art.WorkspaceID, art.Path); err != nil {
			return workspace.Artifact{}, err
		}
	}
	var out workspace.Artifact
	out, err = scanArtifact(tx.QueryRowContext(ctx,
		`SELECT `+artifactCols+` FROM artifacts WHERE workspace_id = ? AND path = ?`, art.WorkspaceID, art.Path))
	if err != nil {
		return workspace.Artifact{}, err
	}
	if err := tx.Commit(); err != nil {
		return workspace.Artifact{}, err
	}
	return out, nil
}

func (d *DB) ListArtifacts(ctx context.Context, orgID, userID int64, workspaceID string, limit int) ([]workspace.Artifact, error) {
	if limit <= 0 {
		limit = 100
	}
	query := `SELECT ` + artifactCols + ` FROM artifacts WHERE org_id = ? AND user_id = ?`
	args := []any{orgID, userID}
	if workspaceID != "" {
		query += ` AND workspace_id = ?`
		args = append(args, workspaceID)
	}
	query += ` ORDER BY updated_at DESC, path ASC LIMIT ?`
	args = append(args, limit)
	rows, err := d.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]workspace.Artifact, 0)
	for rows.Next() {
		a, err := scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (d *DB) ListArtifactsByPaths(ctx context.Context, orgID, userID int64, paths []string) ([]workspace.Artifact, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(paths)), ",")
	args := make([]any, 0, len(paths)+2)
	args = append(args, orgID, userID)
	for _, p := range paths {
		args = append(args, p)
	}
	rows, err := d.conn.QueryContext(ctx,
		`SELECT `+artifactCols+` FROM artifacts WHERE org_id = ? AND user_id = ? AND path IN (`+placeholders+`) ORDER BY path ASC, workspace_id ASC`,
		args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]workspace.Artifact, 0)
	for rows.Next() {
		a, err := scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// pathTreeCondition 精确路径或目录边界前缀匹配（substr 二进制比较，大小写敏感，不用 LIKE）。
// 参数顺序：path=?1 OR (length(path)>?2 AND substr(path,1,?3)=?4)
func (d *DB) MoveArtifact(ctx context.Context, orgID, userID int64, oldPath, newPath string) error {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	prefixLen := len([]rune(oldPath))
	rows, err := tx.QueryContext(ctx,
		`SELECT `+artifactCols+` FROM artifacts
		 WHERE org_id = ? AND user_id = ?
		   AND (path = ? OR (length(path) > ? AND substr(path, 1, ?) = ?))`,
		orgID, userID, oldPath, prefixLen, prefixLen+1, oldPath+"/")
	if err != nil {
		return err
	}
	matched := make([]workspace.Artifact, 0)
	for rows.Next() {
		a, err := scanArtifact(rows)
		if err != nil {
			rows.Close()
			return err
		}
		matched = append(matched, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(matched) == 0 {
		return tx.Commit()
	}
	// 目标工作区列表（root_path 最长前缀匹配；无匹配用默认工作区）。
	wsRows, err := tx.QueryContext(ctx, `SELECT `+workspaceCols+` FROM workspaces WHERE org_id = ? AND user_id = ?`, orgID, userID)
	if err != nil {
		return err
	}
	workspaces := make([]workspace.Workspace, 0)
	for wsRows.Next() {
		ws, err := scanWorkspace(wsRows)
		if err != nil {
			wsRows.Close()
			return err
		}
		workspaces = append(workspaces, ws)
	}
	wsRows.Close()
	if err := wsRows.Err(); err != nil {
		return err
	}
	pickWorkspace := func(p string) (workspace.Workspace, bool) {
		var best workspace.Workspace
		bestLen := -1
		var def workspace.Workspace
		hasDef := false
		for _, ws := range workspaces {
			if ws.IsDefault {
				def = ws
				hasDef = true
				continue
			}
			if ws.RootPath != "" && (p == ws.RootPath || strings.HasPrefix(p, ws.RootPath+"/")) && len(ws.RootPath) > bestLen {
				best = ws
				bestLen = len(ws.RootPath)
			}
		}
		if bestLen >= 0 {
			return best, true
		}
		return def, hasDef
	}
	oldRunes := []rune(oldPath)
	for _, a := range matched {
		newP := newPath + string([]rune(a.Path)[len(oldRunes):])
		targetWS, ok := pickWorkspace(newP)
		if !ok {
			return workspace.ErrWorkspaceNotFound
		}
		var exists int
		err := tx.QueryRowContext(ctx,
			`SELECT 1 FROM artifacts WHERE workspace_id = ? AND path = ? AND id <> ?`, targetWS.ID, newP, a.ID).Scan(&exists)
		if err == nil {
			return workspace.ErrArtifactConflict
		}
		if err != sql.ErrNoRows {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE artifacts SET workspace_id = ?, path = ?, updated_at = datetime('now') WHERE id = ?`, targetWS.ID, newP, a.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (d *DB) DeleteArtifact(ctx context.Context, orgID, userID int64, targetPath string) error {
	prefixLen := len([]rune(targetPath))
	_, err := d.conn.ExecContext(ctx,
		`DELETE FROM artifacts
		 WHERE org_id = ? AND user_id = ?
		   AND (path = ? OR (length(path) > ? AND substr(path, 1, ?) = ?))`,
		orgID, userID, targetPath, prefixLen, prefixLen+1, targetPath+"/")
	return err
}

// TaskFiles 实现 workspace.TaskFiles：返回任务关联的文件路径（不存在返回 nil,nil）。
func (d *DB) TaskFiles(ctx context.Context, orgID, userID int64, taskID string) ([]string, error) {
	task, ok, err := d.GetTaskByID(ctx, orgID, userID, taskID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil
	}
	return task.Files, nil
}

// RenameTaskFileRefs 同步任务 files 中的路径引用（精确/目录前缀；保留原前导 "/" 风格），
// 有改动才更新 tasks.files / updated_at 并 bump 用户 revision。返回受影响任务数。
func (d *DB) RenameTaskFileRefs(ctx context.Context, orgID, userID int64, oldPath, newPath string) (int, error) {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	type taskFilesRow struct {
		id    string
		files string
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, files FROM tasks WHERE org_id = ? AND user_id = ?`, orgID, userID)
	if err != nil {
		return 0, err
	}
	var candidates []taskFilesRow
	for rows.Next() {
		var r taskFilesRow
		if err := rows.Scan(&r.id, &r.files); err != nil {
			rows.Close()
			return 0, err
		}
		candidates = append(candidates, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	affected := 0
	for _, c := range candidates {
		var files []string
		if err := json.Unmarshal([]byte(c.files), &files); err != nil || len(files) == 0 {
			continue
		}
		changed := false
		for i, entry := range files {
			raw := strings.ReplaceAll(entry, "\\", "/")
			hadLeading := strings.HasPrefix(raw, "/")
			canon := strings.TrimPrefix(raw, "/")
			if canon == oldPath {
				repl := newPath
				if hadLeading {
					repl = "/" + repl
				}
				files[i] = repl
				changed = true
			} else if strings.HasPrefix(canon, oldPath+"/") {
				repl := newPath + canon[len(oldPath):]
				if hadLeading {
					repl = "/" + repl
				}
				files[i] = repl
				changed = true
			}
		}
		if !changed {
			continue
		}
		raw, err := json.Marshal(files)
		if err != nil {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE tasks SET files = ?, updated_at = datetime('now') WHERE id = ? AND org_id = ? AND user_id = ?`,
			string(raw), c.id, orgID, userID); err != nil {
			return 0, err
		}
		affected++
	}
	if affected > 0 {
		if _, err := bumpUserRevision(ctx, tx, userID); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return affected, nil
}

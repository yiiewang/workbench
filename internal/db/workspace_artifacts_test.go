package db

import (
	"context"
	"io/fs"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/workspace"
)

func TestWorkspaceArtifactsMigrationAndDown(t *testing.T) {
	d := newTestDB(t)
	for _, table := range []string{"workspaces", "artifacts"} {
		ok, err := hasTable(d.conn, table)
		require.NoError(t, err)
		assert.True(t, ok, "table %s missing", table)
	}
	for _, idx := range []string{"idx_workspaces_default", "idx_artifacts_owner_path", "idx_artifacts_execution"} {
		var n int
		require.NoError(t, d.conn.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?`, idx).Scan(&n))
		assert.Equal(t, 1, n, "index %s missing", idx)
	}

	d2 := newTestDB(t)
	down, err := fs.ReadFile(migrationsFS, "migrations/000033_workspace_artifacts.down.sql")
	require.NoError(t, err)
	_, err = d2.conn.Exec(string(down))
	require.NoError(t, err)
	for _, table := range []string{"workspaces", "artifacts"} {
		ok, err := hasTable(d2.conn, table)
		require.NoError(t, err)
		assert.False(t, ok, "table %s should be dropped", table)
	}
}

func TestWorkspaceStoreAndArtifactStore(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()

	// 默认工作区唯一
	ws := workspace.Workspace{ID: "ws-default", OrgID: 1, UserID: 2, Name: "Personal", RootPath: "", IsDefault: true, Template: "personal"}
	require.NoError(t, d.CreateWorkspace(ctx, ws))
	err := d.CreateWorkspace(ctx, workspace.Workspace{ID: "ws-default-2", OrgID: 1, UserID: 2, Name: "Other", RootPath: "", IsDefault: true})
	assert.ErrorIs(t, err, workspace.ErrWorkspaceConflict)
	// 重名/重 root_path
	require.NoError(t, d.CreateWorkspace(ctx, workspace.Workspace{ID: "ws-proj", OrgID: 1, UserID: 2, Name: "Proj", RootPath: "projects", Template: "custom"}))
	err = d.CreateWorkspace(ctx, workspace.Workspace{ID: "ws-dup", OrgID: 1, UserID: 2, Name: "Proj", RootPath: "other", Template: "custom"})
	assert.ErrorIs(t, err, workspace.ErrWorkspaceConflict)

	got, err := d.GetDefaultWorkspace(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, "ws-default", got.ID)
	assert.True(t, got.IsDefault)
	_, err = d.GetDefaultWorkspace(ctx, 9, 9)
	assert.ErrorIs(t, err, workspace.ErrWorkspaceNotFound)
	_, err = d.GetWorkspace(ctx, "missing")
	assert.ErrorIs(t, err, workspace.ErrWorkspaceNotFound)

	list, err := d.ListWorkspaces(ctx, 1, 2)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.True(t, list[0].IsDefault, "default workspace ordered first")

	// Upsert：新建 version=1；sha 相同不增版本；sha 变化 version+1；sha 空不增版本且保留旧 sha
	a1, err := d.UpsertArtifact(ctx, workspace.Artifact{ID: "a1", OrgID: 1, UserID: 2, WorkspaceID: "ws-default", Path: "notes/a.md", Kind: "file", SizeBytes: 5, SHA256: "sha1", ProducedBy: "chat", ExecutionID: "e1", StepID: "s1"})
	require.NoError(t, err)
	assert.Equal(t, 1, a1.Version)
	a2, err := d.UpsertArtifact(ctx, workspace.Artifact{ID: "a1-new", OrgID: 1, UserID: 2, WorkspaceID: "ws-default", Path: "notes/a.md", SizeBytes: 5, SHA256: "sha1", ProducedBy: "upload"})
	require.NoError(t, err)
	assert.Equal(t, "a1", a2.ID)
	assert.Equal(t, 1, a2.Version)
	assert.Equal(t, "upload", a2.ProducedBy)
	a3, err := d.UpsertArtifact(ctx, workspace.Artifact{ID: "x", OrgID: 1, UserID: 2, WorkspaceID: "ws-default", Path: "notes/a.md", SizeBytes: 8, SHA256: "sha2", ProducedBy: "api", ExecutionID: "e2", StepID: "s2"})
	require.NoError(t, err)
	assert.Equal(t, 2, a3.Version)
	assert.Equal(t, "sha2", a3.SHA256)
	a4, err := d.UpsertArtifact(ctx, workspace.Artifact{ID: "x", OrgID: 1, UserID: 2, WorkspaceID: "ws-default", Path: "notes/a.md", SizeBytes: 9, SHA256: "", ProducedBy: "tool"})
	require.NoError(t, err)
	assert.Equal(t, 2, a4.Version)
	assert.Equal(t, "sha2", a4.SHA256)
	assert.Equal(t, int64(9), a4.SizeBytes)

	_, err = d.GetArtifactByPath(ctx, "ws-default", "missing")
	assert.ErrorIs(t, err, workspace.ErrArtifactNotFound)
	_, err = d.UpsertArtifact(ctx, workspace.Artifact{ID: "", OrgID: 1, UserID: 2, WorkspaceID: "ws-default", Path: "p"})
	assert.ErrorIs(t, err, workspace.ErrInvalidWorkspace)

	listArts, err := d.ListArtifacts(ctx, 1, 2, "", 10)
	require.NoError(t, err)
	require.Len(t, listArts, 1)
	byPaths, err := d.ListArtifactsByPaths(ctx, 1, 2, []string{"notes/a.md", "other.md"})
	require.NoError(t, err)
	require.Len(t, byPaths, 1)
	assert.Equal(t, "notes/a.md", byPaths[0].Path)

	// 删除工作区：级联删 artifact 元数据，但不动磁盘（这里仅测元数据）
	require.NoError(t, d.DeleteWorkspace(ctx, 1, 2, "ws-proj"))
	err = d.DeleteWorkspace(ctx, 1, 2, "missing")
	assert.ErrorIs(t, err, workspace.ErrWorkspaceNotFound)
}

func TestMoveArtifactPrefixCaseSensitivityAndWorkspaceRebind(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	require.NoError(t, d.CreateWorkspace(ctx, workspace.Workspace{ID: "ws-default", OrgID: 1, UserID: 2, Name: "Personal", RootPath: "", IsDefault: true}))
	require.NoError(t, d.CreateWorkspace(ctx, workspace.Workspace{ID: "ws-proj", OrgID: 1, UserID: 2, Name: "Proj", RootPath: "projects", Template: "custom"}))

	arts := []workspace.Artifact{
		{ID: "a1", OrgID: 1, UserID: 2, WorkspaceID: "ws-default", Path: "notes/a.md", SHA256: "s1"},
		{ID: "a2", OrgID: 1, UserID: 2, WorkspaceID: "ws-default", Path: "notes/sub/b.md", SHA256: "s2"},
		{ID: "a3", OrgID: 1, UserID: 2, WorkspaceID: "ws-default", Path: "Notes/keep.md", SHA256: "s3"},
	}
	for _, a := range arts {
		_, err := d.UpsertArtifact(ctx, a)
		require.NoError(t, err)
	}

	// 目录前缀移动（大小写敏感：Notes/ 不受影响）
	require.NoError(t, d.MoveArtifact(ctx, 1, 2, "notes", "archive/notes"))
	got, err := d.GetArtifactByPath(ctx, "ws-default", "archive/notes/a.md")
	require.NoError(t, err)
	assert.Equal(t, "a1", got.ID)
	got, err = d.GetArtifactByPath(ctx, "ws-default", "archive/notes/sub/b.md")
	require.NoError(t, err)
	assert.Equal(t, "a2", got.ID)
	_, err = d.GetArtifactByPath(ctx, "ws-default", "Notes/keep.md")
	require.NoError(t, err, "case-different path must not match prefix move")

	// 跨工作区移动：重绑 workspace_id（projects/** → ws-proj）
	require.NoError(t, d.MoveArtifact(ctx, 1, 2, "archive/notes/a.md", "projects/a.md"))
	got, err = d.GetArtifactByPath(ctx, "ws-proj", "projects/a.md")
	require.NoError(t, err)
	assert.Equal(t, "a1", got.ID)
	_, err = d.GetArtifactByPath(ctx, "ws-default", "projects/a.md")
	assert.ErrorIs(t, err, workspace.ErrArtifactNotFound)

	// 目标冲突：projects/a.md 已存在而把 archive/notes/sub/b.md 也移到 projects/a.md？用中间路径构造
	_, err = d.UpsertArtifact(ctx, workspace.Artifact{ID: "a4", OrgID: 1, UserID: 2, WorkspaceID: "ws-proj", Path: "projects/taken.md", SHA256: "s4"})
	require.NoError(t, err)
	_, err = d.UpsertArtifact(ctx, workspace.Artifact{ID: "a5", OrgID: 1, UserID: 2, WorkspaceID: "ws-default", Path: "archive/notes/taken.md", SHA256: "s5"})
	require.NoError(t, err)
	err = d.MoveArtifact(ctx, 1, 2, "archive/notes/taken.md", "projects/taken.md")
	assert.ErrorIs(t, err, workspace.ErrArtifactConflict)

	// DeleteArtifact：精确与目录前缀，大小写敏感
	require.NoError(t, d.DeleteArtifact(ctx, 1, 2, "archive/notes"))
	_, err = d.GetArtifactByPath(ctx, "ws-default", "archive/notes/sub/b.md")
	assert.ErrorIs(t, err, workspace.ErrArtifactNotFound)
	got, err = d.GetArtifactByPath(ctx, "ws-default", "Notes/keep.md")
	require.NoError(t, err)
	assert.Equal(t, "a3", got.ID)
}

func TestRenameTaskFileRefsAndTaskFiles(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	orgID, err := d.EnsureOrg(ctx, "acme")
	require.NoError(t, err)
	userID, err := d.UpsertUser(ctx, orgID, "alice", "hash", RoleIDUser)
	require.NoError(t, err)

	// 插入两条任务：一条命中精确/前缀（带与不带前导 /），一条含非法 JSON / 无关路径
	_, err = d.conn.Exec(`INSERT INTO tasks (id, user_id, org_id, title, files) VALUES (?, ?, ?, ?, ?)`,
		"t1", userID, orgID, "task1", `["/notes/a.md","notes/dir/b.md","other.md"]`)
	require.NoError(t, err)
	_, err = d.conn.Exec(`INSERT INTO tasks (id, user_id, org_id, title, files) VALUES (?, ?, ?, ?, ?)`,
		"t2", userID, orgID, "task2", `{bad json`)
	require.NoError(t, err)
	_, err = d.conn.Exec(`INSERT INTO tasks (id, user_id, org_id, title, files) VALUES (?, ?, ?, ?, ?)`,
		"t3", userID, orgID, "task3", `["other.md"]`)
	require.NoError(t, err)

	// 目录前缀重命名：notes -> docs
	affected, err := d.RenameTaskFileRefs(ctx, orgID, userID, "notes", "docs")
	require.NoError(t, err)
	assert.Equal(t, 1, affected, "only t1 changed; invalid JSON t2 skipped, t3 unmatched")

	task, ok, err := d.GetTaskByID(ctx, orgID, userID, "t1")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, []string{"/docs/a.md", "docs/dir/b.md", "other.md"}, task.Files, "leading slash style preserved")

	// 精确重命名保留原风格
	affected, err = d.RenameTaskFileRefs(ctx, orgID, userID, "other.md", "misc/other.md")
	require.NoError(t, err)
	assert.Equal(t, 2, affected, "t1 and t3 exact match")
	task, _, _ = d.GetTaskByID(ctx, orgID, userID, "t1")
	assert.Equal(t, []string{"/docs/a.md", "docs/dir/b.md", "misc/other.md"}, task.Files)

	// TaskFiles 读取
	files, err := d.TaskFiles(ctx, orgID, userID, "t1")
	require.NoError(t, err)
	assert.Equal(t, []string{"/docs/a.md", "docs/dir/b.md", "misc/other.md"}, files)
	files, err = d.TaskFiles(ctx, orgID, userID, "missing")
	require.NoError(t, err)
	assert.Nil(t, files)
}

func TestDeleteWorkspaceCascadesArtifacts(t *testing.T) {
	d := newTestDB(t)
	ctx := context.Background()
	require.NoError(t, d.CreateWorkspace(ctx, workspace.Workspace{ID: "ws1", OrgID: 1, UserID: 2, Name: "Custom", RootPath: "custom", Template: "custom"}))
	_, err := d.UpsertArtifact(ctx, workspace.Artifact{ID: "a1", OrgID: 1, UserID: 2, WorkspaceID: "ws1", Path: "custom/a.md", SHA256: "s1"})
	require.NoError(t, err)
	require.NoError(t, d.DeleteWorkspace(ctx, 1, 2, "ws1"))
	n := 0
	require.NoError(t, d.conn.QueryRow(`SELECT COUNT(*) FROM artifacts WHERE workspace_id = 'ws1'`).Scan(&n))
	assert.Equal(t, 0, n, "artifacts must be cascade-deleted with workspace metadata")
}

func TestEnsureDefaultWorkspaceConcurrentWithRealDB(t *testing.T) {
	d := newTestDB(t)
	svc := workspace.NewService(d, nil, true)
	ctx := context.Background()
	const workers = 8
	ids := make([]string, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			ws, err := svc.EnsureDefaultWorkspace(ctx, 1, 2)
			ids[i] = ws.ID
			errs[i] = err
		}(i)
	}
	wg.Wait()
	for i := 0; i < workers; i++ {
		require.NoError(t, errs[i], "worker %d", i)
		require.NotEmpty(t, ids[i])
		assert.Equal(t, ids[0], ids[i], "all workers must converge to the same default workspace")
	}
	var n int
	require.NoError(t, d.conn.QueryRow(`SELECT COUNT(*) FROM workspaces WHERE org_id = 1 AND user_id = 2 AND is_default = 1`).Scan(&n))
	assert.Equal(t, 1, n)
}

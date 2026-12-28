package workspace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memStore struct {
	mu          sync.Mutex
	workspaces  map[string]Workspace
	artifacts   map[string]Artifact // workspaceID + "\x00" + path
	createCalls int
	createErr   error
	moveErr     error
	deleteErr   error
	lastMoved   [2]string
	lastDeleted string
}

func newMemStore() *memStore {
	return &memStore{workspaces: map[string]Workspace{}, artifacts: map[string]Artifact{}}
}

func (m *memStore) key(wsID, p string) string { return wsID + "\x00" + p }

func (m *memStore) GetWorkspace(_ context.Context, id string) (Workspace, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ws := range m.workspaces {
		if ws.ID == id {
			return ws, nil
		}
	}
	return Workspace{}, ErrWorkspaceNotFound
}

func (m *memStore) GetDefaultWorkspace(_ context.Context, orgID, userID int64) (Workspace, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ws := range m.workspaces {
		if ws.OrgID == orgID && ws.UserID == userID && ws.IsDefault {
			return ws, nil
		}
	}
	return Workspace{}, ErrWorkspaceNotFound
}

func (m *memStore) CreateWorkspace(_ context.Context, ws Workspace) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createCalls++
	if m.createErr != nil {
		return m.createErr
	}
	for _, ex := range m.workspaces {
		if ex.OrgID == ws.OrgID && ex.UserID == ws.UserID && (ex.Name == ws.Name || ex.RootPath == ws.RootPath || (ex.IsDefault && ws.IsDefault)) {
			return ErrWorkspaceConflict
		}
	}
	m.workspaces[ws.ID] = ws
	return nil
}

func (m *memStore) ListWorkspaces(_ context.Context, orgID, userID int64) ([]Workspace, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Workspace, 0)
	for _, ws := range m.workspaces {
		if ws.OrgID == orgID && ws.UserID == userID {
			out = append(out, ws)
		}
	}
	return out, nil
}

func (m *memStore) DeleteWorkspace(_ context.Context, orgID, userID int64, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ws, ok := m.workspaces[id]
	if !ok || ws.OrgID != orgID || ws.UserID != userID {
		return ErrWorkspaceNotFound
	}
	delete(m.workspaces, id)
	for k, a := range m.artifacts {
		if a.WorkspaceID == id {
			delete(m.artifacts, k)
		}
	}
	return nil
}

func (m *memStore) FindWorkspaceByRoot(_ context.Context, orgID, userID int64, rootPath string) (Workspace, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ws := range m.workspaces {
		if ws.OrgID == orgID && ws.UserID == userID && ws.RootPath == rootPath {
			return ws, true, nil
		}
	}
	return Workspace{}, false, nil
}

func (m *memStore) UpsertArtifact(_ context.Context, art Artifact) (Artifact, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := m.key(art.WorkspaceID, art.Path)
	if prev, ok := m.artifacts[k]; ok {
		art.ID = prev.ID
		art.Version = prev.Version
		if art.SHA256 != "" && art.SHA256 != prev.SHA256 {
			art.Version = prev.Version + 1
		} else {
			art.SHA256 = prev.SHA256
		}
		art.CreatedAt = prev.CreatedAt
		m.artifacts[k] = art
		return art, nil
	}
	if art.Version <= 0 {
		art.Version = 1
	}
	m.artifacts[k] = art
	return art, nil
}

func (m *memStore) GetArtifactByPath(_ context.Context, workspaceID, path string) (Artifact, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.artifacts[m.key(workspaceID, path)]
	if !ok {
		return Artifact{}, ErrArtifactNotFound
	}
	return a, nil
}

func (m *memStore) ListArtifacts(_ context.Context, orgID, userID int64, workspaceID string, limit int) ([]Artifact, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Artifact{}
	for _, a := range m.artifacts {
		if a.OrgID == orgID && a.UserID == userID && (workspaceID == "" || a.WorkspaceID == workspaceID) {
			out = append(out, a)
		}
	}
	return out, nil
}

func (m *memStore) ListArtifactsByPaths(_ context.Context, orgID, userID int64, paths []string) ([]Artifact, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	want := map[string]bool{}
	for _, p := range paths {
		want[p] = true
	}
	out := []Artifact{}
	for _, a := range m.artifacts {
		if a.OrgID == orgID && a.UserID == userID && want[a.Path] {
			out = append(out, a)
		}
	}
	return out, nil
}

func (m *memStore) MoveArtifact(_ context.Context, orgID, userID int64, oldPath, newPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastMoved = [2]string{oldPath, newPath}
	if m.moveErr != nil {
		return m.moveErr
	}
	return nil
}

func (m *memStore) DeleteArtifact(_ context.Context, orgID, userID int64, path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastDeleted = path
	return m.deleteErr
}

type memTasks struct {
	taskFiles map[string][]string
	renamed   [3]any
	renameErr error
}

func (m *memTasks) TaskFiles(_ context.Context, orgID, userID int64, taskID string) ([]string, error) {
	if m.taskFiles == nil {
		return nil, nil
	}
	return m.taskFiles[taskID], nil
}

func (m *memTasks) RenameTaskFileRefs(_ context.Context, orgID, userID int64, oldPath, newPath string) (int, error) {
	m.renamed = [3]any{oldPath, newPath, 1}
	return 1, m.renameErr
}

func TestServiceDisabledAndNilSafe(t *testing.T) {
	svc := NewService(nil, nil, true)
	assert.False(t, svc.Enabled())
	assert.NoError(t, svc.RecordWrite(context.Background(), WriteObservation{}))
	assert.NoError(t, svc.MovePath(context.Background(), 1, 2, "a", "b"))
	assert.NoError(t, svc.DeletePath(context.Background(), 1, 2, "a"))
	n, err := svc.RenameTaskRefs(context.Background(), 1, 2, "a", "b")
	require.NoError(t, err)
	assert.Equal(t, 0, n)
	_, err = svc.EnsureDefaultWorkspace(context.Background(), 1, 2)
	assert.ErrorIs(t, err, ErrDisabled)
	_, err = svc.CreateWorkspace(context.Background(), 1, 2, "x", "x", "")
	assert.ErrorIs(t, err, ErrDisabled)
	_, err = svc.ListWorkspaces(context.Background(), 1, 2)
	assert.ErrorIs(t, err, ErrDisabled)
	_, err = svc.ListArtifacts(context.Background(), 1, 2, "", 0)
	assert.ErrorIs(t, err, ErrDisabled)
	_, err = svc.ListByTask(context.Background(), 1, 2, "t")
	assert.ErrorIs(t, err, ErrDisabled)

	var nilSvc *Service
	assert.False(t, nilSvc.Enabled())
	assert.NoError(t, nilSvc.RecordWrite(context.Background(), WriteObservation{}))

	off := NewService(newMemStore(), &memTasks{}, false)
	assert.False(t, off.Enabled())
	assert.NoError(t, off.RecordWrite(context.Background(), WriteObservation{}))
}

func TestEnsureDefaultWorkspaceAndCreateWorkspace(t *testing.T) {
	store := newMemStore()
	svc := NewService(store, &memTasks{}, true)
	ctx := context.Background()

	ws, err := svc.EnsureDefaultWorkspace(ctx, 1, 2)
	require.NoError(t, err)
	assert.True(t, ws.IsDefault)
	assert.Equal(t, "", ws.RootPath)
	assert.Equal(t, "Personal", ws.Name)
	assert.NotEmpty(t, ws.ID)
	// 幂等：再次调用返回同一默认工作区，不重复创建
	ws2, err := svc.EnsureDefaultWorkspace(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, ws.ID, ws2.ID)

	// 并发冲突时重读已存在默认工作区
	store2 := newMemStore()
	existing := Workspace{ID: "default-1", OrgID: 1, UserID: 2, Name: "Personal", RootPath: "", IsDefault: true}
	store2.workspaces[existing.ID] = existing
	store2.createErr = ErrWorkspaceConflict
	// 先让 GetDefaultWorkspace 看不到（模拟并发创建前），通过预置仅 createErr 模拟冲突后重读可成功
	store2.workspaces = map[string]Workspace{}
	svc2 := NewService(&conflictStore{memStore: store2, existing: existing}, &memTasks{}, true)
	got, err := svc2.EnsureDefaultWorkspace(ctx, 1, 2)
	require.NoError(t, err)
	assert.Equal(t, existing.ID, got.ID)

	// CreateWorkspace 校验
	_, err = svc.CreateWorkspace(ctx, 1, 2, " ", "proj", "")
	assert.ErrorIs(t, err, ErrInvalidWorkspace)
	_, err = svc.CreateWorkspace(ctx, 1, 2, "x", "", "")
	assert.ErrorIs(t, err, ErrInvalidPath)
	_, err = svc.CreateWorkspace(ctx, 1, 2, "x", "/", "")
	assert.ErrorIs(t, err, ErrInvalidPath)
	_, err = svc.CreateWorkspace(ctx, 1, 2, "x", "workbench/jobs/a", "")
	assert.ErrorIs(t, err, ErrInvalidPath)
	_, err = svc.CreateWorkspace(ctx, 1, 2, "x", ".hidden/a", "")
	assert.ErrorIs(t, err, ErrInvalidPath)
	custom, err := svc.CreateWorkspace(ctx, 1, 2, "Proj", "/projects/demo", "")
	require.NoError(t, err)
	assert.False(t, custom.IsDefault)
	assert.Equal(t, "projects/demo", custom.RootPath)
	assert.Equal(t, "custom", custom.Template)
	_, err = svc.CreateWorkspace(ctx, 1, 2, "Proj", "/projects/other", "")
	assert.ErrorIs(t, err, ErrWorkspaceConflict)

	// GetWorkspace 所有权校验
	_, err = svc.GetWorkspace(ctx, 9, 9, custom.ID)
	assert.ErrorIs(t, err, ErrWorkspaceNotFound)
	gotWS, err := svc.GetWorkspace(ctx, 1, 2, custom.ID)
	require.NoError(t, err)
	assert.Equal(t, "Proj", gotWS.Name)
}

// conflictStore 让首次 GetDefaultWorkspace 返回未找到，CreateWorkspace 返回冲突，之后重读成功。
type conflictStore struct {
	*memStore
	existing Workspace
	tries    int
}

func (c *conflictStore) GetDefaultWorkspace(ctx context.Context, orgID, userID int64) (Workspace, error) {
	c.tries++
	if c.tries == 1 {
		return Workspace{}, ErrWorkspaceNotFound
	}
	return c.existing, nil
}

func (c *conflictStore) CreateWorkspace(context.Context, Workspace) error {
	return ErrWorkspaceConflict
}

func TestRecordWriteNormalizeExcludeShaAndVersion(t *testing.T) {
	store := newMemStore()
	svc := NewService(store, &memTasks{}, true)
	ctx := context.Background()
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "notes"), 0o755))
	file := filepath.Join(root, "notes", "a.md")
	require.NoError(t, os.WriteFile(file, []byte("hello"), 0o644))

	obs := WriteObservation{OrgID: 1, UserID: 2, RootAbs: root, Path: "/notes/a.md", ProducedBy: "chat", ExecutionID: "exec-1", StepID: "s1"}
	require.NoError(t, svc.RecordWrite(ctx, obs))

	// 验证 sha256/size/默认工作区/元数据
	sum := sha256.Sum256([]byte("hello"))
	arts, err := svc.ListArtifacts(ctx, 1, 2, "", 10)
	require.NoError(t, err)
	require.Len(t, arts, 1)
	a := arts[0]
	assert.Equal(t, "notes/a.md", a.Path)
	assert.Equal(t, int64(5), a.SizeBytes)
	assert.Equal(t, hex.EncodeToString(sum[:]), a.SHA256)
	assert.Equal(t, 1, a.Version)
	assert.Equal(t, "chat", a.ProducedBy)
	assert.Equal(t, "exec-1", a.ExecutionID)
	assert.Equal(t, "s1", a.StepID)
	ws, err := store.GetWorkspace(ctx, a.WorkspaceID)
	require.NoError(t, err)
	assert.True(t, ws.IsDefault)

	// 同内容再次写入：version 不变
	require.NoError(t, svc.RecordWrite(ctx, obs))
	arts, _ = svc.ListArtifacts(ctx, 1, 2, "", 10)
	require.Len(t, arts, 1)
	assert.Equal(t, 1, arts[0].Version)

	// 内容变化：version+1
	require.NoError(t, os.WriteFile(file, []byte("hello v2"), 0o644))
	require.NoError(t, svc.RecordWrite(ctx, obs))
	arts, _ = svc.ListArtifacts(ctx, 1, 2, "", 10)
	require.Len(t, arts, 1)
	assert.Equal(t, 2, arts[0].Version)
	assert.Equal(t, int64(8), arts[0].SizeBytes)

	// 非法路径/未知 root 返回错误
	assert.ErrorIs(t, svc.RecordWrite(ctx, WriteObservation{OrgID: 1, UserID: 2, RootAbs: root, Path: "../x"}), ErrInvalidPath)
	assert.ErrorIs(t, svc.RecordWrite(ctx, WriteObservation{OrgID: 1, UserID: 2, RootAbs: "", Path: "a.md"}), ErrInvalidPath)

	// procdata/隐藏/目录/不存在文件：跳过（无错误、不新增 artifact）
	for _, p := range []string{"workbench/jobs/a.json", "runs/_pipeline/r1/steps.json", ".agent/x", "notes", "notes/missing.md"} {
		require.NoError(t, svc.RecordWrite(ctx, WriteObservation{OrgID: 1, UserID: 2, RootAbs: root, Path: p}))
	}
	arts, _ = svc.ListArtifacts(ctx, 1, 2, "", 100)
	assert.Len(t, arts, 1, "excluded/non-regular paths must not create artifacts")

	// 自定义工作区最长前缀匹配
	require.NoError(t, os.MkdirAll(filepath.Join(root, "projects", "demo"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "projects", "demo", "b.md"), []byte("b"), 0o644))
	custom, err := svc.CreateWorkspace(ctx, 1, 2, "Demo", "projects", "")
	require.NoError(t, err)
	sub, err := svc.CreateWorkspace(ctx, 1, 2, "DemoSub", "projects/demo", "")
	require.NoError(t, err)
	_ = custom
	require.NoError(t, svc.RecordWrite(ctx, WriteObservation{OrgID: 1, UserID: 2, RootAbs: root, Path: "projects/demo/b.md", ProducedBy: "pipeline"}))
	arts, _ = svc.ListArtifacts(ctx, 1, 2, "", 100)
	var found Artifact
	for _, a := range arts {
		if a.Path == "projects/demo/b.md" {
			found = a
		}
	}
	require.NotEmpty(t, found.ID)
	assert.Equal(t, sub.ID, found.WorkspaceID, "longest root_path prefix must win")
}

func TestRecordWriteSkipsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o644))
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "linkdir")))

	store := newMemStore()
	svc := NewService(store, &memTasks{}, true)
	require.NoError(t, svc.RecordWrite(context.Background(), WriteObservation{
		OrgID: 1, UserID: 2, RootAbs: root, Path: "linkdir/secret.txt", ProducedBy: "chat",
	}))
	arts, err := svc.ListArtifacts(context.Background(), 1, 2, "", 10)
	require.NoError(t, err)
	assert.Empty(t, arts, "symlink escaping user root must not be indexed")
}

func TestServiceMoveDeleteRenameTaskRefsAndListByTask(t *testing.T) {
	store := newMemStore()
	tasks := &memTasks{taskFiles: map[string][]string{
		"t1": {"/notes/a.md", "notes/a.md", "../bad", "notes/b.md"},
		"t2": {"other.md"},
	}}
	svc := NewService(store, tasks, true)
	ctx := context.Background()
	_, err := svc.CreateWorkspace(ctx, 1, 2, "Proj", "projects", "")
	require.NoError(t, err)

	require.NoError(t, svc.MovePath(ctx, 1, 2, "/notes/a.md", "/notes/c.md"))
	assert.Equal(t, [2]string{"notes/a.md", "notes/c.md"}, store.lastMoved)

	require.NoError(t, svc.DeletePath(ctx, 1, 2, "/notes/c.md"))
	assert.Equal(t, "notes/c.md", store.lastDeleted)

	store.moveErr = errors.New("boom")
	require.ErrorIs(t, svc.MovePath(ctx, 1, 2, "a", "b"), store.moveErr)

	n, err := svc.RenameTaskRefs(ctx, 1, 2, "/notes/a.md", "/notes/c.md")
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	assert.Equal(t, [3]any{"notes/a.md", "notes/c.md", 1}, tasks.renamed)

	// 禁用时任务同步不执行
	offSvc := NewService(store, tasks, false)
	n, err = offSvc.RenameTaskRefs(ctx, 1, 2, "a", "b")
	require.NoError(t, err)
	assert.Equal(t, 0, n)

	// 任务关联：任务不存在返回空；存在但无 files 返回空；files 含前导 / 与非法条目
	arts, err := svc.ListByTask(ctx, 1, 2, "missing")
	require.NoError(t, err)
	assert.Empty(t, arts)
	arts, err = svc.ListByTask(ctx, 1, 2, "empty")
	require.NoError(t, err)
	assert.Empty(t, arts)
	// 建 artifact 匹配 notes/a.md
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "notes"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "notes", "a.md"), []byte("a"), 0o644))
	require.NoError(t, svc.RecordWrite(ctx, WriteObservation{OrgID: 1, UserID: 2, RootAbs: root, Path: "notes/a.md"}))
	arts, err = svc.ListByTask(ctx, 1, 2, "t1")
	require.NoError(t, err)
	require.Len(t, arts, 1, "duplicate/invalid entries deduped; only matching artifact")
	assert.Equal(t, "notes/a.md", arts[0].Path)
}

func TestMovePathEnsuresDefaultWorkspace(t *testing.T) {
	store := newMemStore()
	svc := NewService(store, &memTasks{}, true)
	require.NoError(t, svc.MovePath(context.Background(), 1, 2, "a", "b"))
	_, err := store.GetDefaultWorkspace(context.Background(), 1, 2)
	require.NoError(t, err)
}

package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/kataras/iris/v12"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/pipeline"
	"github.com/yiiewang/workbench/internal/workspace"
)

type wsIrisCall struct {
	rec   *httptest.ResponseRecorder
	ictx  iris.Context
	clean func()
}

func newWSIrisCtx(t *testing.T, srv *Server, orgID, userID int64, orgName, userName string, req *http.Request) wsIrisCall {
	t.Helper()
	rec := httptest.NewRecorder()
	ictx := srv.app.ContextPool.Acquire(rec, req)
	ictx.Values().Set("orgID", orgID)
	ictx.Values().Set("userID", userID)
	ictx.Values().Set("orgName", orgName)
	ictx.Values().Set("userName", userName)
	return wsIrisCall{rec: rec, ictx: ictx, clean: func() { srv.app.ContextPool.Release(ictx) }}
}

func runJSONHandler(t *testing.T, srv *Server, orgID, userID int64, method, target string, payload any, fn func(iris.Context)) string {
	t.Helper()
	raw, err := json.Marshal(payload)
	require.NoError(t, err)
	req := httptest.NewRequest(method, target, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	c := newWSIrisCtx(t, srv, orgID, userID, "acme", "alice", req)
	defer c.clean()
	fn(c.ictx)
	return c.rec.Body.String()
}

func runUploadHandler(t *testing.T, srv *Server, orgID, userID int64, dir, filename, content string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	require.NoError(t, mw.WriteField("path", dir))
	fw, err := mw.CreateFormFile("files", filename)
	require.NoError(t, err)
	_, err = fw.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, mw.Close())
	req := httptest.NewRequest(http.MethodPost, "/api/upload", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	c := newWSIrisCtx(t, srv, orgID, userID, "acme", "alice", req)
	defer c.clean()
	srv.handleUpload(c.ictx)
	assert.Equal(t, http.StatusOK, c.rec.Code, "upload body=%s", c.rec.Body.String())
}

func queryCount(t *testing.T, dbPath, table string) int {
	t.Helper()
	sqlDB, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer sqlDB.Close()
	var n int
	require.NoError(t, sqlDB.QueryRow(`SELECT COUNT(*) FROM `+table).Scan(&n))
	return n
}

func TestWorkspaceArtifactPipelineWriteFile(t *testing.T) {
	srv, d, _, dbPath := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)

	def := pipeline.Definition{AllowWrite: []string{"write_file"}, Steps: []pipeline.Step{{
		ID: "s1", Uses: "tool/write_file", With: map[string]any{"path": "notes/a.md", "content": "hello"},
	}}}
	results, err := srv.runPipeline(withExecutionSource(ctx, events.SourceAPI, "api"), orgID, userID, "run-w1", def)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "ok", results[0].Status)

	root := srv.userRootByOwner(ctx, orgID, userID)
	data, err := os.ReadFile(filepath.Join(root, "notes", "a.md"))
	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))

	arts, err := srv.workspaces.ListArtifacts(ctx, orgID, userID, "", 10)
	require.NoError(t, err)
	require.Len(t, arts, 1)
	a := arts[0]
	assert.Equal(t, "notes/a.md", a.Path)
	assert.Equal(t, int64(5), a.SizeBytes)
	sum := sha256.Sum256([]byte("hello"))
	assert.Equal(t, hex.EncodeToString(sum[:]), a.SHA256)
	assert.Equal(t, 1, a.Version)
	assert.Equal(t, events.SourceAPI, a.ProducedBy)
	assert.NotEmpty(t, a.ExecutionID)
	assert.Equal(t, "s1", a.StepID)
	exec, err := d.GetExecution(ctx, a.ExecutionID)
	require.NoError(t, err)
	assert.Equal(t, orgID, exec.OrgID)
	assert.Equal(t, "run-w1", exec.RunID)

	// 第二次写同内容：version 不变；写新内容：version+1
	results, err = srv.runPipeline(ctx, orgID, userID, "run-w2", def)
	require.NoError(t, err)
	require.Equal(t, "ok", results[0].Status)
	arts, _ = srv.workspaces.ListArtifacts(ctx, orgID, userID, "", 10)
	require.Len(t, arts, 1)
	assert.Equal(t, 1, arts[0].Version)

	def2 := pipeline.Definition{AllowWrite: []string{"write_file"}, Steps: []pipeline.Step{{
		ID: "s1", Uses: "tool/write_file", With: map[string]any{"path": "notes/a.md", "content": "hello v2"},
	}}}
	results, err = srv.runPipeline(ctx, orgID, userID, "run-w3", def2)
	require.NoError(t, err)
	require.Equal(t, "ok", results[0].Status)
	arts, _ = srv.workspaces.ListArtifacts(ctx, orgID, userID, "", 10)
	require.Len(t, arts, 1)
	assert.Equal(t, 2, arts[0].Version)
	assert.Equal(t, int64(8), arts[0].SizeBytes)

	// 过程数据路径不产生 artifact
	assert.Equal(t, 0, queryCountForPath(t, dbPath, "workbench/jobs/x.json"))
}

func queryCountForPath(t *testing.T, dbPath, path string) int {
	t.Helper()
	sqlDB, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer sqlDB.Close()
	var n int
	require.NoError(t, sqlDB.QueryRow(`SELECT COUNT(*) FROM artifacts WHERE path = ?`, path).Scan(&n))
	return n
}

func TestWorkspaceArtifactUploadRenameMoveDeleteAndTasks(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	root := srv.userRootByOwner(ctx, orgID, userID)
	require.NotEmpty(t, root)

	// 上传到根目录
	runUploadHandler(t, srv, orgID, userID, "/", "a.md", "v1")
	arts, err := srv.workspaces.ListArtifacts(ctx, orgID, userID, "", 10)
	require.NoError(t, err)
	require.Len(t, arts, 1)
	assert.Equal(t, "a.md", arts[0].Path)
	assert.Equal(t, "upload", arts[0].ProducedBy)
	assert.Equal(t, 1, arts[0].Version)

	// 建任务引用带前导 / 的路径
	_, err = d.AddTask(ctx, orgID, userID, db.TaskItem{ID: "t1", Title: "task1", Status: "todo", Priority: "medium", Files: []string{"/a.md"}})
	require.NoError(t, err)
	linked := srv.workspaceListByTask(orgID, userID, "t1")
	require.Len(t, linked, 1)
	assert.Equal(t, "a.md", linked[0].Path)

	// rename /a.md -> /b.md：artifact 与任务引用同步，revision 递增
	revBefore, err := d.GetRevision(ctx, userID)
	require.NoError(t, err)
	runJSONHandler(t, srv, orgID, userID, http.MethodPost, "/api/rename", map[string]any{"path": "/a.md", "newName": "b.md"}, srv.handleRename)
	arts, _ = srv.workspaces.ListArtifacts(ctx, orgID, userID, "", 10)
	require.Len(t, arts, 1)
	assert.Equal(t, "b.md", arts[0].Path)
	task, ok, err := d.GetTaskByID(ctx, orgID, userID, "t1")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, []string{"/b.md"}, task.Files, "task.files ref updated with leading slash style")
	revAfter, err := d.GetRevision(ctx, userID)
	require.NoError(t, err)
	assert.Greater(t, revAfter, revBefore, "users.revision must bump")
	linked = srv.workspaceListByTask(orgID, userID, "t1")
	require.Len(t, linked, 1)
	assert.Equal(t, "b.md", linked[0].Path)

	// move /b.md -> /notes/b.md（目录前缀/任务同步）
	require.NoError(t, os.MkdirAll(filepath.Join(root, "notes"), 0o755))
	runJSONHandler(t, srv, orgID, userID, http.MethodPost, "/api/move", map[string]any{"path": "/b.md", "destDir": "/notes"}, srv.handleMove)
	arts, _ = srv.workspaces.ListArtifacts(ctx, orgID, userID, "", 10)
	require.Len(t, arts, 1)
	assert.Equal(t, "notes/b.md", arts[0].Path)
	task, _, _ = d.GetTaskByID(ctx, orgID, userID, "t1")
	assert.Equal(t, []string{"/notes/b.md"}, task.Files)

	// 目录 move：创建目录内两个上传文件，然后移动目录到 archive
	require.NoError(t, os.MkdirAll(filepath.Join(root, "dir", "sub"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "archive"), 0o755))
	runUploadHandler(t, srv, orgID, userID, "/dir/sub", "c.md", "c1")
	runUploadHandler(t, srv, orgID, userID, "/dir", "d.md", "d1")
	runJSONHandler(t, srv, orgID, userID, http.MethodPost, "/api/move", map[string]any{"path": "/dir", "destDir": "/archive"}, srv.handleMove)
	arts, _ = srv.workspaces.ListArtifacts(ctx, orgID, userID, "", 100)
	paths := map[string]bool{}
	for _, a := range arts {
		paths[a.Path] = true
	}
	assert.True(t, paths["archive/dir/sub/c.md"], "dir prefix move updates nested artifacts: %v", paths)
	assert.True(t, paths["archive/dir/d.md"], "dir prefix move updates artifact: %v", paths)
	assert.False(t, paths["dir/sub/c.md"])

	// delete /notes/b.md：artifact 元数据删除且磁盘文件删除（既有行为不变）
	req := httptest.NewRequest(http.MethodDelete, "/api/file?path=/notes/b.md", nil)
	c := newWSIrisCtx(t, srv, orgID, userID, "acme", "alice", req)
	srv.handleDeleteFile(c.ictx)
	c.clean()
	assert.Equal(t, http.StatusOK, c.rec.Code, "delete body=%s", c.rec.Body.String())
	_, err = os.Stat(filepath.Join(root, "notes", "b.md"))
	assert.True(t, os.IsNotExist(err))
	arts, _ = srv.workspaces.ListArtifacts(ctx, orgID, userID, "notes", 10)
	_ = arts
	all, _ := srv.workspaces.ListArtifacts(ctx, orgID, userID, "", 100)
	for _, a := range all {
		assert.NotEqual(t, "notes/b.md", a.Path)
	}
	// 任务引用保留（既有行为：删除不修改 tasks.files），但 ListByTask 只剩仍存在的 artifact
	linked = srv.workspaceListByTask(orgID, userID, "t1")
	assert.Empty(t, linked)
}

func TestWorkspaceArtifactChatProducedBy(t *testing.T) {
	srv, d, _, _ := newExecutionShadowTestServer(t, nil)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	rec := srv.startExecution(ctx, events.Execution{OrgID: orgID, UserID: userID, Kind: events.ExecutionKindAgent, Source: events.SourceChat, Trigger: "chat"})
	require.NotNil(t, rec)

	runCtx := withExecutionSource(withExecutionRecorder(context.Background(), rec), events.SourceChat, "chat")
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	c := newWSIrisCtx(t, srv, orgID, userID, "acme", "alice", req)
	defer c.clean()
	c.ictx.Values().Set(aiRunCtxKey, runCtx)
	res := execWriteFile(srv, c.ictx, map[string]any{"path": "notes/chat.md", "content": "chat"})
	m, ok := res.(map[string]any)
	require.True(t, ok, "res=%#v", res)
	assert.Nil(t, m["error"])

	arts, err := srv.workspaces.ListArtifacts(ctx, orgID, userID, "", 10)
	require.NoError(t, err)
	require.Len(t, arts, 1)
	assert.Equal(t, "chat", arts[0].ProducedBy)
	assert.Equal(t, rec.ExecutionID(), arts[0].ExecutionID)
	assert.Equal(t, "", arts[0].StepID)
}

func TestWorkspaceArtifactDisabledAndFailureIsolation(t *testing.T) {
	off := false
	srvOff, d, _, dbPath := newExecutionShadowTestServer(t, func(cfg *config.Config) {
		cfg.WorkspaceArtifacts.Enabled = &off
	})
	assert.Nil(t, srvOff.workspaces)
	ctx := context.Background()
	orgID, userID := createTestOrgUser(t, d)
	root := srvOff.userRootByOwner(ctx, orgID, userID)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "notes"), 0o755))
	def := pipeline.Definition{AllowWrite: []string{"write_file"}, Steps: []pipeline.Step{{
		ID: "s1", Uses: "tool/write_file", With: map[string]any{"path": "notes/off.md", "content": "off"},
	}}}
	_, err := srvOff.runPipeline(ctx, orgID, userID, "run-off", def)
	require.NoError(t, err)
	data, err := os.ReadFile(filepath.Join(root, "notes", "off.md"))
	require.NoError(t, err)
	assert.Equal(t, "off", string(data))
	assert.Equal(t, 0, queryCount(t, dbPath, "workspaces"))
	assert.Equal(t, 0, queryCount(t, dbPath, "artifacts"))

	// 禁用时上传/rename/delete 仍成功且 tasks.files/users.revision 不变
	runUploadHandler(t, srvOff, orgID, userID, "/", "u.md", "u1")
	_, err = d.AddTask(ctx, orgID, userID, db.TaskItem{ID: "t-off", Title: "task-off", Status: "todo", Priority: "medium", Files: []string{"/u.md"}})
	require.NoError(t, err)
	rev0, err := d.GetRevision(ctx, userID)
	require.NoError(t, err)
	runJSONHandler(t, srvOff, orgID, userID, http.MethodPost, "/api/rename", map[string]any{"path": "/u.md", "newName": "v.md"}, srvOff.handleRename)
	taskOff, ok, err := d.GetTaskByID(ctx, orgID, userID, "t-off")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, []string{"/u.md"}, taskOff.Files, "disabled must not touch tasks.files")
	rev1, err := d.GetRevision(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, rev0, rev1, "disabled must not bump revision")
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/file?path=/v.md", nil)
	cDel := newWSIrisCtx(t, srvOff, orgID, userID, "acme", "alice", reqDel)
	srvOff.handleDeleteFile(cDel.ictx)
	cDel.clean()
	assert.Equal(t, http.StatusOK, cDel.rec.Code)
	assert.Equal(t, 0, queryCount(t, dbPath, "artifacts"))

	// 注入 failing store：写文件仍成功、无 artifact
	srvOn, d2, _, _ := newExecutionShadowTestServer(t, nil)
	org2, user2 := createTestOrgUser(t, d2)
	srvOn.workspaces = workspace.NewService(failingWorkspaceStore{}, failingWorkspaceStore{}, true)
	root2 := srvOn.userRootByOwner(ctx, org2, user2)
	defOn := pipeline.Definition{AllowWrite: []string{"write_file"}, Steps: []pipeline.Step{{
		ID: "s1", Uses: "tool/write_file", With: map[string]any{"path": "notes/ok.md", "content": "ok"},
	}}}
	results, err := srvOn.runPipeline(ctx, org2, user2, "run-failstore", defOn)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "ok", results[0].Status)
	data, err = os.ReadFile(filepath.Join(root2, "notes", "ok.md"))
	require.NoError(t, err)
	assert.Equal(t, "ok", string(data))

	// failing Store 时 upload/rename/delete 仍成功，tasks.files 不变
	runUploadHandler(t, srvOn, org2, user2, "/", "f.md", "f1")
	_, err = d2.AddTask(ctx, org2, user2, db.TaskItem{ID: "t-fail", Title: "t", Status: "todo", Priority: "medium", Files: []string{"/f.md"}})
	require.NoError(t, err)
	runJSONHandler(t, srvOn, org2, user2, http.MethodPost, "/api/rename", map[string]any{"path": "/f.md", "newName": "g.md"}, srvOn.handleRename)
	taskFail, ok, err := d2.GetTaskByID(ctx, org2, user2, "t-fail")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, []string{"/f.md"}, taskFail.Files, "failing store must not modify tasks.files")
	reqDel2 := httptest.NewRequest(http.MethodDelete, "/api/file?path=/g.md", nil)
	cDel2 := newWSIrisCtx(t, srvOn, org2, user2, "acme", "alice", reqDel2)
	srvOn.handleDeleteFile(cDel2.ictx)
	cDel2.clean()
	assert.Equal(t, http.StatusOK, cDel2.rec.Code)

	// &Server{} 字面量 nil-safe
	bare := &Server{}
	assert.NotPanics(t, func() {
		bare.workspaceRecordWrite(1, 2, "/tmp", "a", "", "", "")
		bare.workspaceMovePath(1, 2, "a", "b")
		bare.workspaceDeletePath(1, 2, "a")
		bare.workspaceRenameTaskRefs(1, 2, "a", "b")
		assert.Nil(t, bare.workspaceListByTask(1, 2, "t"))
	})
}

type failingWorkspaceStore struct{}

func (failingWorkspaceStore) GetWorkspace(context.Context, string) (workspace.Workspace, error) {
	return workspace.Workspace{}, errors.New("boom")
}
func (failingWorkspaceStore) GetDefaultWorkspace(context.Context, int64, int64) (workspace.Workspace, error) {
	return workspace.Workspace{}, errors.New("boom")
}
func (failingWorkspaceStore) CreateWorkspace(context.Context, workspace.Workspace) error {
	return errors.New("boom")
}
func (failingWorkspaceStore) ListWorkspaces(context.Context, int64, int64) ([]workspace.Workspace, error) {
	return nil, errors.New("boom")
}
func (failingWorkspaceStore) DeleteWorkspace(context.Context, int64, int64, string) error {
	return errors.New("boom")
}
func (failingWorkspaceStore) FindWorkspaceByRoot(context.Context, int64, int64, string) (workspace.Workspace, bool, error) {
	return workspace.Workspace{}, false, errors.New("boom")
}
func (failingWorkspaceStore) UpsertArtifact(context.Context, workspace.Artifact) (workspace.Artifact, error) {
	return workspace.Artifact{}, errors.New("boom")
}
func (failingWorkspaceStore) GetArtifactByPath(context.Context, string, string) (workspace.Artifact, error) {
	return workspace.Artifact{}, errors.New("boom")
}
func (failingWorkspaceStore) ListArtifacts(context.Context, int64, int64, string, int) ([]workspace.Artifact, error) {
	return nil, errors.New("boom")
}
func (failingWorkspaceStore) ListArtifactsByPaths(context.Context, int64, int64, []string) ([]workspace.Artifact, error) {
	return nil, errors.New("boom")
}
func (failingWorkspaceStore) MoveArtifact(context.Context, int64, int64, string, string) error {
	return errors.New("boom")
}
func (failingWorkspaceStore) DeleteArtifact(context.Context, int64, int64, string) error {
	return errors.New("boom")
}
func (failingWorkspaceStore) TaskFiles(context.Context, int64, int64, string) ([]string, error) {
	return nil, nil
}
func (failingWorkspaceStore) RenameTaskFileRefs(context.Context, int64, int64, string, string) (int, error) {
	return 0, errors.New("boom")
}

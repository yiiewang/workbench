package db

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
)

func newMemoryTestDB(t *testing.T) (*DB, int64, int64) {
	t.Helper()
	d := newTestDB(t)
	ctx := ctx()
	orgID, err := d.EnsureOrg(ctx, "mem-org")
	if err != nil {
		t.Fatal(err)
	}
	userID, err := d.UpsertUser(ctx, orgID, "mem-user", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	return d, orgID, userID
}

// 写入与去重：同一句话只留一条，重复写会刷新 kind/tags
func TestAddMemoryDedup(t *testing.T) {
	d, orgID, userID := newMemoryTestDB(t)
	ctx := ctx()

	id, err := d.AddMemory(ctx, orgID, userID, Memory{Kind: "preference", Content: "  用户偏好中文回复  ", Tags: []string{"偏好"}})
	if err != nil || id == 0 {
		t.Fatalf("add = (%d, %v)", id, err)
	}
	// 空白差异不应产生第二条
	id2, err := d.AddMemory(ctx, orgID, userID, Memory{Kind: "decision", Content: "用户偏好中文回复", Tags: []string{"偏好", "语言"}})
	if err != nil {
		t.Fatal(err)
	}
	if id2 != id {
		t.Fatalf("dedupe failed: %d != %d", id, id2)
	}
	n, _ := d.CountMemories(ctx, orgID, userID)
	if n != 1 {
		t.Fatalf("count = %d, want 1", n)
	}

	list, err := d.ListMemories(ctx, orgID, userID, 10, 0)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	if list[0].Kind != "decision" { // 后写覆盖 kind
		t.Fatalf("kind = %q", list[0].Kind)
	}
	if len(list[0].Tags) != 2 {
		t.Fatalf("tags = %v", list[0].Tags)
	}
}

// 检索：中文短词、标签、pinned 恒在且排最前、空查询取最近
func TestSearchMemories(t *testing.T) {
	d, orgID, userID := newMemoryTestDB(t)
	ctx := ctx()

	for _, m := range []Memory{
		{Content: "周报要按项目分组", Tags: []string{"周报"}},
		{Content: "A股收盘总结用 Markdown 表格", Tags: []string{"格式"}},
		{Content: "不要自动发邮件", Pinned: true},
	} {
		if _, err := d.AddMemory(ctx, orgID, userID, m); err != nil {
			t.Fatal(err)
		}
	}

	// pinned 不参与关键词裁剪：命中词条 + pinned，pinned 在前
	got, err := d.SearchMemories(ctx, orgID, userID, "周报", 10)
	if err != nil || len(got) != 2 || !got[0].Pinned || !strings.Contains(got[1].Content, "周报") {
		t.Fatalf("search 周报 = %+v err=%v", got, err)
	}

	// 标签也能命中
	got, _ = d.SearchMemories(ctx, orgID, userID, "格式", 2)
	if len(got) != 2 || !got[0].Pinned {
		t.Fatalf("tag search = %+v", got)
	}

	// 空查询：pinned 排最前
	got, _ = d.SearchMemories(ctx, orgID, userID, "", 2)
	if len(got) != 2 || !got[0].Pinned {
		t.Fatalf("recent = %+v", got)
	}

	// 通配符按字面处理，不当作模式（只剩恒在的 pinned）
	got, _ = d.SearchMemories(ctx, orgID, userID, "%", 10)
	if len(got) != 1 || !got[0].Pinned {
		t.Fatalf("wildcard must be escaped: %+v", got)
	}
}

// 改写：局部字段生效、改正文重算去重指纹、撞到别的同一句话时报重复
func TestUpdateMemory(t *testing.T) {
	d, orgID, userID := newMemoryTestDB(t)
	ctx := ctx()

	id, err := d.AddMemory(ctx, orgID, userID, Memory{Kind: "preference", Content: "周报周五发", Tags: []string{"周报"}})
	if err != nil {
		t.Fatal(err)
	}
	content, kind, tags, pinned := "周报周四发", "decision", []string{"周报", "时间"}, true
	m, err := d.UpdateMemory(ctx, orgID, userID, id, MemoryPatch{
		Content: &content, Kind: &kind, Tags: &tags, Pinned: &pinned,
	})
	if err != nil {
		t.Fatal(err)
	}
	if m.Content != content || m.Kind != kind || !m.Pinned || len(m.Tags) != 2 {
		t.Fatalf("updated = %+v", m)
	}
	if n, _ := d.CountMemories(ctx, orgID, userID); n != 1 {
		t.Fatalf("update must not insert: count = %d", n)
	}

	// 只传一个字段时其余保持原值
	same := "周报周四发"
	if m, err = d.UpdateMemory(ctx, orgID, userID, id, MemoryPatch{Content: &same}); err != nil {
		t.Fatal(err)
	}
	if m.Kind != kind || !m.Pinned {
		t.Fatalf("partial update wiped other fields: %+v", m)
	}

	// 改成另一条记忆的同一句话：报重复给出对方 id
	other, _ := d.AddMemory(ctx, orgID, userID, Memory{Content: "部署走 Makefile"})
	dup := "部署走 Makefile"
	var dupErr ErrMemoryDuplicate
	if _, err = d.UpdateMemory(ctx, orgID, userID, id, MemoryPatch{Content: &dup}); !errors.As(err, &dupErr) || dupErr.ID != other {
		t.Fatalf("duplicate update err = %v", err)
	}
	// 别人的 / 不存在的：not found
	otherUser, _ := d.UpsertUser(ctx, orgID, "other2", "h", RoleIDUser)
	if _, err = d.UpdateMemory(ctx, orgID, otherUser, id, MemoryPatch{Content: &same}); err != sql.ErrNoRows {
		t.Fatalf("cross-user update err = %v", err)
	}
}

// 删除只对自己生效；召回计数累加
func TestDeleteAndTouchMemory(t *testing.T) {
	d, orgID, userID := newMemoryTestDB(t)
	ctx := ctx()

	id, err := d.AddMemory(ctx, orgID, userID, Memory{Content: "记一条"})
	if err != nil {
		t.Fatal(err)
	}

	// 别的用户删不掉
	other, _ := d.UpsertUser(ctx, orgID, "other", "h", RoleIDUser)
	if ok, err := d.DeleteMemory(ctx, orgID, other, id); err != nil || ok {
		t.Fatalf("cross-user delete = (%v, %v)", ok, err)
	}

	if err := d.TouchMemories(ctx, []int64{id}); err != nil {
		t.Fatalf("touch: %v", err)
	}
	list, _ := d.ListMemories(ctx, orgID, userID, 1, 0)
	if len(list) != 1 || list[0].Hits != 1 {
		t.Fatalf("hits = %+v", list)
	}

	if ok, err := d.DeleteMemory(ctx, orgID, userID, id); err != nil || !ok {
		t.Fatalf("delete = (%v, %v)", ok, err)
	}
	if n, _ := d.CountMemories(ctx, orgID, userID); n != 0 {
		t.Fatalf("count after delete = %d", n)
	}
}

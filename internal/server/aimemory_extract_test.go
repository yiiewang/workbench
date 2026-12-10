package server

// 记忆自动整理：一轮对话结束后由后台抽取 pass 落库。
// 这里直接调同步的 extractMemories，跳过 goroutine 与 SSE，只验证
// "输入带上了已有记忆 id / 输出被正确解析 / add·update·delete 生效 / 垃圾输出不炸"。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yiiewang/workbench/internal/config"
	"github.com/yiiewang/workbench/internal/db"
)

// 接线验证：正常对话结束后，后台抽取真的被触发并把记忆写进库
func TestHandleAIChatTriggersMemoryExtract(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Messages []map[string]any `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&p)
		for _, m := range p.Messages {
			if strings.Contains(fmt.Sprint(m["content"]), "对话记忆整理") {
				writeChatReplySSE(w, chatReply(`{"ops":[{"op":"add","content":"用户希望周报周四发","kind":"preference"}]}`))
				return
			}
		}
		writeChatReplySSE(w, chatReply("好的，以后周四发。"))
	}))
	defer upstream.Close()

	on := true
	e, d, secret, _ := setupTestServerWith(t, func(cfg *config.Config) {
		cfg.AI.Chat.Gateways = []config.ChatGateway{{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}}
		cfg.AI.Chat.MemoryExtract = &on
	})
	orgID, userID := createTestOrgUser(t, d)
	auth := authHeader(GenerateToken(userID, secret, 30))

	e.POST("/api/ai/chat").WithHeader("Authorization", auth).
		WithJSON(map[string]any{
			"sessionId": "s1",
			"messages":  []map[string]any{{"role": "user", "content": "以后周报改到周四发，用 Markdown"}},
		}).Expect().Status(http.StatusOK)

	ctx := context.Background()
	deadline := time.Now().Add(3 * time.Second)
	for {
		list, err := d.ListMemories(ctx, orgID, userID, 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(list) > 0 {
			if !strings.Contains(list[0].Content, "周四") || list[0].Source != aiMemorySource {
				t.Fatalf("auto memory = %+v", list[0])
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("memory extract did not write anything")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestExtractMemoriesAppliesOps(t *testing.T) {
	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	userID, _ := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)

	keepID, err := d.AddMemory(ctx, orgID, userID, db.Memory{Kind: "preference", Content: "周报周五发"})
	if err != nil {
		t.Fatal(err)
	}
	dropID, err := d.AddMemory(ctx, orgID, userID, db.Memory{Content: "部署可以先用脚本顶着"})
	if err != nil {
		t.Fatal(err)
	}

	// 抽取输出：改一条、加一条、删一条，外加一条空白 add 应当被丢掉
	reply := fmt.Sprintf(`整理如下：
`+"```json"+`
{"ops":[
 {"op":"update","id":%d,"content":"周报改到周四发，用 Markdown","kind":"preference","tags":["周报"],"pinned":true},
 {"op":"add","content":"用户负责 A 股收盘总结","kind":"fact","tags":["A股"]},
 {"op":"delete","id":%d},
 {"op":"add","content":"   "}
]}
`+"```", keepID, dropID)

	var prompts []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Messages []map[string]any `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&p)
		var joined []string
		for _, m := range p.Messages {
			joined = append(joined, fmt.Sprint(m["content"]))
		}
		prompts = append(prompts, strings.Join(joined, "\n"))
		writeChatReplySSE(w, chatReply(reply))
	}))
	defer upstream.Close()

	gw := config.ChatGateway{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}
	userText := "以后周报改到周四发，用 Markdown；A 股收盘总结也归我"
	applied, err := srv.extractMemories(ctx, orgID, userID, gw, "sess-1", userText, "好的，已记下：周报周四发、用 Markdown。")
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if applied != 3 {
		t.Fatalf("applied = %d, want 3", applied)
	}

	// update：正文/kind/tags/pinned 都改到，且没有多出一行
	m, err := d.GetMemory(ctx, orgID, userID, keepID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.Content, "周四") || m.Kind != "preference" || !m.Pinned || len(m.Tags) != 1 {
		t.Fatalf("updated memory = %+v", m)
	}
	// delete：过时结论没了
	if _, err := d.GetMemory(ctx, orgID, userID, dropID); err == nil {
		t.Fatal("delete op not applied")
	}
	// add：新增一条，空白 content 的那条被丢掉
	list, _ := d.ListMemories(ctx, orgID, userID, 10, 0)
	if len(list) != 2 {
		t.Fatalf("memories = %+v", list)
	}
	var hasAStock bool
	for _, it := range list {
		if strings.Contains(it.Content, "A 股收盘总结") {
			hasAStock = true
			if it.Source != aiMemorySource || it.SourceRef != "sess-1" {
				t.Fatalf("auto memory source = %q/%q", it.Source, it.SourceRef)
			}
		}
	}
	if !hasAStock {
		t.Fatalf("add op not applied: %+v", list)
	}

	// 输入侧：已有记忆带 id 一起进 prompt，本轮对话也在
	if len(prompts) != 1 {
		t.Fatalf("upstream called %d times", len(prompts))
	}
	for _, want := range []string{"id=" + fmt.Sprint(keepID), "本轮对话", userText, "周报改到周四发"} {
		if !strings.Contains(prompts[0], want) {
			t.Fatalf("extract prompt missing %q:\n%s", want, prompts[0])
		}
	}
}

// 模型不按格式回（纯文本）：当作"没有要记的"，不报错、不写库
func TestExtractMemoriesIgnoresJunkReply(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeChatReplySSE(w, chatReply("这轮没什么值得记的。"))
	}))
	defer upstream.Close()

	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	userID, _ := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)

	gw := config.ChatGateway{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}
	applied, err := srv.extractMemories(ctx, orgID, userID, gw, "sess-1", "帮我把这个文件重命名一下", "已改好")
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if applied != 0 {
		t.Fatalf("applied = %d", applied)
	}
	if n, _ := d.CountMemories(ctx, orgID, userID); n != 0 {
		t.Fatalf("junk reply must not write memories: %d", n)
	}
}

// 太短的一轮（"好""继续"）不该花一次模型调用
func TestAsyncExtractSkipsTrivialTurn(t *testing.T) {
	called := false
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		writeChatReplySSE(w, chatReply(`{"ops":[]}`))
	}))
	defer upstream.Close()

	srv, d := newAIJobSaveTestServer(t)
	ctx := context.Background()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	userID, _ := d.UpsertUser(ctx, orgID, "alice", "hash", db.RoleIDUser)
	gw := config.ChatGateway{ID: "g1", BaseURL: upstream.URL, APIKey: "k", Model: "m1"}

	srv.asyncExtractMemories(ctx, orgID, userID, gw, "sess-1", "好", "好的")
	if called {
		t.Fatal("trivial turn must not call upstream")
	}
}

package server

// AI 工具调用（Function Calling）：内置工具注册表 + 执行分发。
//
// 设计要点：
//   - 工具只在后端执行：文件路径一律经 resolveUserPathSafe 沙箱校验
//     （safeJoin + EvalSymlinks），复用现有 HTTP 接口同等的安全边界，
//     前端只做展示，永远拿不到"执行权"；
//   - 工具结果作为 tool 消息回传上游模型，多轮循环见 ai.go 的 handleAIChat；
//   - 结果统一限长（aiToolMaxResult），防单个工具结果撑爆模型上下文；
//   - execAITool 对执行器 panic 兜底，任何工具异常都以 {"error": ...}
//     形式回传模型，模型可据此向用户解释失败原因，而不是中断整次对话。

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kataras/iris/v12"
	"github.com/yiiewang/workbench/internal/db"
	"github.com/yiiewang/workbench/internal/events"
	"github.com/yiiewang/workbench/internal/pipeline"
	"github.com/yiiewang/workbench/internal/schedule"
)

// aiToolMaxResult 工具结果序列化后的大小上限：超出则降级（数组截断 / 前 16KB 原文），
// 防止单个工具返回（如超大搜索结果）撑爆模型上下文与会话存储。
// 错误文案已经让模型换更窄的查询，剩下的大段原文它用不上。
const aiToolMaxResult = 16 * 1024

// aiReadFileMaxBytes read_file 单次返回的原文上限，同时是 limit 参数的上限。
// 比 aiToolMaxResult 小 4KB：给 JSON 包装与转义膨胀（换行、引号、反斜杠）留余量，
// 否则窗口本身没超限、序列化后却超限，会被通用降级整条换成错误提示。
const aiReadFileMaxBytes = 12 * 1024

// aiTool 单个内置工具：JSON Schema 描述 + 执行器。
// args 为模型给出的参数（已从 arguments JSON 字符串解析为 map），
// 返回值会被序列化为 tool 消息内容回传模型。
type aiTool struct {
	Name   string
	Desc   string
	Params map[string]any
	// NeedApproval 写类工具标记：执行前需经用户确认（见 aiapproval.go），
	// 审批不通过时模型收到的结果是拒绝说明，由模型向用户解释。
	// 该字段保持现状语义，不由 Access 推导（存在无审批写工具例外）。
	NeedApproval bool
	Exec         func(s *Server, ctx iris.Context, args map[string]any) any

	// 规范化元数据（见 tool_registry.go）：分类/筛选用途，不参与执行与审批判定。
	Kind         toolKind
	Group        string
	Access       toolAccess
	Capabilities []string
	Source       toolSource
}

// aiTools 工具注册表：顺序稳定（tools payload 顺序会影响模型选择倾向）
var aiTools []aiTool

func init() {
	aiTools = []aiTool{
		{
			Name: "list_dir",
			Desc: "列出用户文件目录下的一层条目（名称/是否目录/大小）。path 为相对用户根目录的路径，根目录传 /",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "目录路径，如 /docs 或 /（用户根目录）",
					},
				},
				"required": []string{"path"},
			},
			Exec: execListDir,
		},
		{
			Name: "read_file",
			Desc: "读取用户文件目录下的文本文件内容（代码/文档/JSON 等，二进制文件不支持）。单次最多返回约 12KB，返回 hasMore=true 时按 nextOffset 续读下一段，超长文件不要试图一次读完",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "文件路径，如 /docs/readme.md",
					},
					"offset": map[string]any{
						"type":        "integer",
						"description": "起始字节偏移，默认 0；续读时传入上次返回的 nextOffset",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "本次返回的字节数，默认与上限均为 12288（12KB）",
					},
				},
				"required": []string{"path"},
			},
			Exec: execReadFile,
		},
		{
			Name: "search_files",
			Desc: "语义检索用户文件（RAG）：按自然语言问题返回最相关的文本片段（含文件路径与起始行号）。回答文件内容类问题时必须先检索；片段不够时换关键词再次调用，不要转为读取整个文件",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "检索内容：关键词或自然语言问题描述",
					},
					"topK": map[string]any{
						"type":        "integer",
						"description": "返回片段数，1-10，默认 5",
					},
				},
				"required": []string{"query"},
			},
			Exec: execSearchFiles,
		},
		{
			Name: "list_tasks",
			Desc: "查询当前用户的 Todo 任务列表（默认只返回未完成的 todo/progress，按 sort_order）。非必要不要查已完成任务：找任务、看进度、做规划都用默认的 open；只有用户明确要求回顾/统计/核对已完成任务时才传 done 或 all。结果可能超量，返回带 total/returned/offset/hasMore 供翻页；找特定任务用 query 按标题过滤，不要先拉全量再筛。每条含 id/title/status/priority/due/progress；配了抄送的会多一个 cc（users.id 数组，要显示人名先用 list_contacts 映射），没抄送时不出现该字段",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"status": map[string]any{
						"type":        "string",
						"enum":        []string{"open", "done", "all"},
						"description": "open = 未完成（默认，绝大多数情况用这个）/ done = 已完成（仅用户明确要求时）/ all = 全部（仅用户明确要求时）",
					},
					"query": map[string]any{
						"type":        "string",
						"description": "标题包含匹配（不区分大小写），如「【逾期跟进】」",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "单次返回条数，默认 50、上限 100",
					},
					"offset": map[string]any{
						"type":        "integer",
						"description": "翻页游标，默认 0；hasMore=true 时用 offset+returned 继续取",
					},
					"includeDone": map[string]any{
						"type":        "boolean",
						"description": "兼容参数：true 等价于 status=all；非必要不要打开",
					},
				},
			},
			Exec: execListTasks,
		},
		{
			Name: "list_contacts",
			Desc: "列出同组织里可以被抄送的成员（含未激活的邮箱联系人），返回 id / 名字 / 昵称 / 邮箱 / 是否有邮箱。给任务配抄送时先用它查 id，再传 create_task / update_task 的 cc；用户只说了姓名就用 query 过滤，不要编造 id",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "按姓名 / 昵称 / 邮箱模糊过滤，不区分大小写；省略 = 全部",
					},
				},
			},
			Exec: execListContacts,
		},
		{
			Name: "create_task",
			Desc: "为当前用户创建一条 Todo 任务（默认待办；用户说「这件事已经做完了」时直接传 status=done，一次调用落地，不要再补一次 update_task）。scheduled/due 可省略：省略开始取当前时刻，省略截止取「开始时间 + 1 小时」——用户没说截止时间时就用这个默认，不要自行编造更远的日期。日期与时刻一律按系统提示中的当前时间换算为真实值。需要循环提醒（每天/每周/每月第几个星期几）时传 repeat",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title": map[string]any{
						"type":        "string",
						"description": "任务标题，必填",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "任务详细说明，可选",
					},
					"priority": map[string]any{
						"type":        "string",
						"enum":        []string{"high", "medium", "low"},
						"description": "优先级，默认 medium",
					},
					"status": map[string]any{
						"type":        "string",
						"enum":        []string{"todo", "progress", "done"},
						"description": "创建时的状态（默认 todo）：用户说「这件事已经做完了」传 done（同时进度置 100，不再留待办），已开始未完成传 progress；不要先建待办再 update_task",
					},
					"scheduled": map[string]any{
						"type":        "string",
						"description": "计划开始日期 YYYY-MM-DD（省略 = 今天）；「明天/下周五」等相对表述按当前时间换算",
					},
					"due": map[string]any{
						"type":        "string",
						"description": "截止日期 YYYY-MM-DD（省略 = 开始时刻 + 1 小时，跨零点顺延到次日）；「明天/下周五」等相对表述按当前时间换算",
					},
					"repeat": repeatParamSchema(),
					"cc":     taskCCParamSchema(false),
					"scheduledTime": map[string]any{
						"type":        "string",
						"description": "计划开始时刻 HH:mm，到点自动邮件提醒。用户给出明确时刻（如「下午3点」「晚上8点前」）时必须换算为 24 小时制传入；未提及时刻时省略本字段（省略且开始日是今天则取当前时刻），不要传 00:00",
					},
					"dueTime": map[string]any{
						"type":        "string",
						"description": "截止时刻 HH:mm，到点自动邮件提醒。用户给出明确时刻（如「下午3点」「晚上8点前」）时必须换算为 24 小时制传入；未提及时刻时省略本字段（默认规则推导时 = 开始 + 1 小时），不要传 00:00",
					},
				},
				"required": []string{"title"},
			},
			Exec: execCreateTask,
		},
		{
			Name: "write_file",
			Desc: "在用户文件目录写入或覆盖一个文本文件（执行前需要用户在界面上确认）",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "目标文件路径，如 /docs/note.md（父目录不存在会自动创建，已有同名文件会被覆盖）",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "文件完整内容（文本）",
					},
				},
				"required": []string{"path", "content"},
			},
			NeedApproval: true,
			Exec:         execWriteFile,
		},
		{
			Name: "update_task",
			Desc: "更新当前用户已有的一条 Todo 任务（只更新提供的字段；执行前需要用户在界面上确认）",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"taskId": map[string]any{
						"type":        "string",
						"description": "任务 ID（可用 list_tasks 查询），必填",
					},
					"title":         map[string]any{"type": "string", "description": "新标题"},
					"content":       map[string]any{"type": "string", "description": "新详细说明"},
					"status":        map[string]any{"type": "string", "enum": []string{"todo", "progress", "done"}, "description": "新状态"},
					"priority":      map[string]any{"type": "string", "enum": []string{"high", "medium", "low"}, "description": "新优先级"},
					"scheduled":     map[string]any{"type": "string", "description": "新计划开始日期 YYYY-MM-DD；「明天/下周五」等相对表述按当前时间换算"},
					"due":           map[string]any{"type": "string", "description": "新截止日期 YYYY-MM-DD；「明天/下周五」等相对表述按当前时间换算"},
					"dueTime":       map[string]any{"type": "string", "description": "截止时刻 HH:mm，到点自动邮件提醒；用户给出明确时刻时换算为 24 小时制传入，未提及时刻省略本字段（勿默认 00:00）；传空串清除"},
					"scheduledTime": map[string]any{"type": "string", "description": "计划开始时刻 HH:mm，到点自动邮件提醒；用户给出明确时刻时换算为 24 小时制传入，未提及时刻省略本字段（勿默认 00:00）；传空串清除"},
					"progress":      map[string]any{"type": "integer", "description": "进度百分比 0-100"},
					"repeat":        repeatUpdateParamSchema(),
					"cc":            taskCCParamSchema(true),
				},
				"required": []string{"taskId"},
			},
			NeedApproval: true,
			Exec:         execUpdateTask,
		},
		{
			Name: "delete_task",
			Desc: "删除当前用户的 Todo 任务（不可恢复，执行前需要用户在界面上确认）。默认只删这一条；周期任务可指定删除范围。只把任务标为完成时不要用它，用 update_task 改 status=done",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"taskId": map[string]any{
						"type":        "string",
						"description": "任务 ID（可用 list_tasks 查询），必填",
					},
					"scope": map[string]any{
						"type":        "string",
						"enum":        []string{"one", "after", "series"},
						"description": "删除范围，默认 one：one = 只删这一条 / after = 本条及之后（同系列计划日不早于它）/ series = 整个系列（含已完成）。只有用户明确说要删后续或整个系列时才传 after/series",
					},
				},
				"required": []string{"taskId"},
			},
			NeedApproval: true,
			Exec:         execDeleteTask,
		},
		{
			Name: "list_events",
			Desc: "查看事件总线上有哪些事件（topic）：各事件的用途说明与当前订阅者数量。据此了解可以触发什么",
			Params: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
			Exec: execListEvents,
		},
		{
			Name: "list_jobs",
			Desc: "列出当前用户的定时任务（含系统公共任务）：默认只返回摘要（id、名称、cron、启用状态、retry、最近执行）；传 jobId 返回该任务的步骤骨架（每步的 with 字段只给字节数，不含 prompt 原文）；再传 stepId 返回那一步的完整定义（含 prompt 原文）",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"jobId": map[string]any{
						"type":        "integer",
						"description": "可选：只返回该任务；只传 jobId 给步骤骨架，配合 stepId 才给完整定义",
					},
					"stepId": map[string]any{
						"type":        "string",
						"description": "可选：配合 jobId 使用，返回该步的完整定义（含 prompt 原文）",
					},
				},
			},
			Exec: execListAIJobs,
		},
		{
			Name: "create_job",
			Desc: "创建一条定时任务：提交 pipeline Definition（steps 支持 llm / tool/<name> / api/<path>），到点执行并邮件通知（创建动作需要用户在界面上确认；确认后即启用，cron 到点自动执行，没有单独的「批准执行」步骤，最小粒度分钟、增删改下一分钟生效）。写类工具与站内非 GET 接口需在 allowWrite 预授权",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "任务名称，如：每日工作总结",
					},
					"cronExpr": map[string]any{
						"type":        "string",
						"description": "5 段 cron（分 时 日 月 周），如 \"0 18 * * *\" = 每天 18:00",
					},
					"prompt": map[string]any{
						"type":        "string",
						"description": "AI 提示词（target 缺省时必填；提供 target 时可省略）。配合 allowWrite 工具白名单，任务运行时模型可自主调用工具",
					},
					"target": map[string]any{
						"type":        "object",
						"description": "任务定义（可选，替代 prompt）：{type:\"pipeline\", definition:{name, steps}}；steps 每项为 {id, uses, needs?, when?, retry?, with}；完整 Definition 较长时建议拆分",
					},
					"allowWrite": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "ai 类型（含只传 prompt）下是模型唯一可用的工具白名单，填写即视为提前审批通过，只读工具也可填（如 list_tasks），留空则不调任何工具；tool/interface/pipeline 类型下仍是写类工具名（如 notify_user）或非 GET 的 api/<path>（如 api/tasks）的静态预授权",
					},
					"retry": map[string]any{
						"type":        "integer",
						"description": "失败重试次数 0-3（仅无写操作时生效；只填只读工具白名单仍可重试）",
					},
				},
				"required": []string{"name", "cronExpr"},
			},
			NeedApproval: true,
			Exec:         execCreateAIJob,
		},
		{
			Name: "update_job",
			Desc: "更新当前用户的定时任务（只更新提供的字段，未提供的沿用现值；执行前需要用户在界面上确认）。任务定义是 pipeline：prompt 默认改写第一个 llm 步的 with.prompt，传 stepId 则只改该步（须为 llm 步），无需重放整段 target；写类工具授权在 allowWrite",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"jobId":    map[string]any{"type": "integer", "description": "任务 ID（可用 list_jobs 查询），必填"},
					"name":     map[string]any{"type": "string", "description": "新名称"},
					"cronExpr": map[string]any{"type": "string", "description": "新 cron 表达式（分 时 日 月 周）"},
					"prompt":   map[string]any{"type": "string", "description": "新 AI 提示词（改写 llm 步的 with.prompt）"},
					"stepId":   map[string]any{"type": "string", "description": "可选：配合 prompt 使用，只改这一步（须为 llm 步）；不填改第一个 llm 步"},
					"target": map[string]any{
						"type":        "object",
						"description": "新任务定义：{type:\"pipeline\", definition:{name, steps}}（整段覆盖）；完整 Definition 较长时建议拆分或只传 prompt/retry",
					},
					"allowWrite": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "静态预授权清单（覆盖原值）；ai 类型下同时是任务运行时模型唯一可用的工具白名单，填写即预授权，留空则不调工具",
					},
					"retry":   map[string]any{"type": "integer", "description": "失败重试次数 0-3（仅无写操作时生效）"},
					"enabled": map[string]any{"type": "boolean", "description": "启用/停用"},
				},
				"required": []string{"jobId"},
			},
			NeedApproval: true,
			Exec:         execUpdateAIJob,
		},
		{
			Name: "delete_job",
			Desc: "删除当前用户的定时任务（执行前需要用户在界面上确认）",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"jobId": map[string]any{"type": "integer", "description": "任务 ID（可用 list_jobs 查询），必填"},
				},
				"required": []string{"jobId"},
			},
			NeedApproval: true,
			Exec:         execDeleteAIJob,
		},
		{
			Name: "notify_user",
			Desc: "向当前用户发送一条自定义通知（写站内信，并发邮件到本人邮箱；用户未配置邮箱时只写站内信；执行前需要用户在界面上确认）",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"subject": map[string]any{
						"type":        "string",
						"description": "通知主题（邮件标题），必填",
					},
					"body": map[string]any{
						"type":        "string",
						"description": "通知正文（纯文本，支持换行），必填",
					},
				},
				"required": []string{"subject", "body"},
			},
			NeedApproval: true,
			Exec:         execNotifyUser,
		},
		{
			Name: "send_email",
			Desc: "把正文以邮件发给当前用户（默认本人邮箱；发往其他地址需在静态预授权列出 email:<地址>）。支持抄送：cc 里的每个地址同样需要 email:<地址> 预授权，一封邮件的 To + Cc 一次投递，不要为每个抄送人各建一个步骤。定时任务默认不发邮件，只有在流程里显式加入本步骤并在静态预授权列出 send_email 时才会发送；执行前需要用户在界面上确认",
			Params: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"subject": map[string]any{
						"type":        "string",
						"description": "邮件主题，必填",
					},
					"body": map[string]any{
						"type":        "string",
						"description": "邮件正文（纯文本 / Markdown），必填",
					},
					"to": map[string]any{
						"type":        "string",
						"description": "收件人；缺省为本人邮箱，其他地址需静态预授权 email:<地址>",
					},
					"cc": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "抄送地址列表（≤10；也接受逗号分隔字符串）。每个地址都要在静态预授权列出 email:<地址>，任一未授权则整封拒绝；本人与主收件人自动剔除",
					},
				},
				"required": []string{"subject", "body"},
			},
			NeedApproval: true,
			Exec:         execSendEmail,
		},
		{
			Name: "reindex_files",
			Desc: "触发当前用户文件的全量向量索引重建（后台异步，耗时取决于文件数量，执行前需要用户在界面上确认）；进度用 reindex_status 查询",
			Params: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
			NeedApproval: true,
			Exec:         execReindexFiles,
		},
		{
			Name: "reindex_status",
			Desc: "查询最近一次全量索引重建的进度（running/total/processed/indexed/skipped/failed/currentPath/startedAt/updatedAt）；running=false 表示最近一次已结束。只读，可反复调用",
			Params: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
			Exec: execReindexStatus,
		},
		activityTool(),
		memoryTool(),
		updateMemoryTool(),
		recallTool(),
		forgetTool(),
	}
}

// pipelineTool 运行时合成的编排工具。不能直接放进 aiTools 包级注册表：
// aiTools → execRunPipeline → execAITool → aiToolByName → aiTools
// 会构成 Go 包级变量初始化循环，因此由 allTools 在读取时合成。
func pipelineTool() aiTool {
	return aiTool{
		Name: "run_pipeline",
		Desc: "按依赖编排执行一组能力：每步可以是现有 AI 工具、站内 API 或 LLM 生成。字符串参数支持 {{ steps.<id>.output }}（或 {{ steps.<id>.<字段> }} 取对象字段）引用上游产出，也支持 {{ run.date }} / {{ run.id }} 等运行上下文字段；steps[].needs 声明依赖（缺省=依赖前一步即顺序执行，显式 []=无依赖可并行，填 id 列表组成 DAG），主流程失败即停；steps[].when 控制条件（on_success 默认 / on_failure / always，可写失败补偿步骤），steps[].if 是数据条件（true/false 或单个 {{ steps.<id>.<字段> }} 引用，只能引用上游；为 false 时该步跳过并在运行视图写明原因），steps[].retry 指定失败重试次数（0-5）。整条流程只需一次界面确认；写类工具与非 GET 的 api 步骤必须在 allowWrite 里显式授权。执行状态写入 pipeline_runs；返回结果含最后一步的 output（可用 returnStep 指定别的步骤，超长会截断）。传 jobId 可把本次执行同时写入该任务的运行历史（不读取任务 Definition）",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name": map[string]any{"type": "string", "description": "流程名称"},
				"allowWrite": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "显式授权：写类工具名（如 reindex_files），或非 GET 的 api 步骤（如 api/tasks）",
				},
				"jobId": map[string]any{
					"type":        "integer",
					"description": "可选：关联一个已有的定时任务（只能关联自己的），本次执行会写入该任务的运行历史；不读取任务本身的 Definition",
				},
				"returnStep": map[string]any{
					"type":        "string",
					"description": "可选：回传哪一步的产出作为 output（步骤 id）；不填回传最后一个成功步骤",
				},
				"steps": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"id": map[string]any{"type": "string", "description": "步骤唯一 id（字母/数字/_/-），供后续步骤引用"},
							"needs": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "string"},
								"description": "依赖的步骤 id；不填=依赖前一步（顺序），填 []=无依赖可与同层并行，填多个 id 组成 DAG",
							},
							"when": map[string]any{
								"type":        "string",
								"enum":        []string{"on_success", "on_failure", "always"},
								"description": "执行条件：默认 on_success（无失败才跑），on_failure 用于失败补偿，always 总是执行",
							},
							"if": map[string]any{
								"type":        "string",
								"description": "数据条件（与 when 正交）：true/false 或单个 {{ steps.<id>.<字段> }} 引用，只能引用 needs 上游；为 false 时该步跳过（skipped，运行视图带原因），写错或引用未产出按步失败",
							},
							"retry": map[string]any{
								"type":        "integer",
								"description": "失败重试次数 0-5，按 200ms×次数退避",
							},
							"uses": map[string]any{"type": "string", "description": "tool/<工具名> | api/<站内 api 路径，如 ai/reindex/status> | llm | condition/eval（内置谓词求值，不调模型）| condition/llm（AI 布尔判定）| transform/map（结构化参数映射）"},
							"with": map[string]any{"type": "object", "description": "步骤参数；llm 用 prompt，可选 tools 传工具名白名单让该步自主调工具（轮数用 maxRounds 调整，默认 5、上限 20）；不带 tools 时传 reasoning:true 走多轮自省（默认 3 轮，同样用 maxRounds 调整）；api 可用 method/body，字符串值支持 {{ steps.<id>.output }}；condition/eval 用 expr，如 {{ run.date }} eq '2026-12-18'（操作符 eq/neq/in/gte/lte/contains/regex/and/or/not，产出 {pass, reason}）；condition/llm 用 prompt，强制输出 {pass:boolean, reason:string}，不合 schema 该步失败（可配 retry）；transform/map 的字段原样输出为结构化字典（pass 归一布尔、cc 归一地址列表，供 send_email 的 cc 插值）"},
						},
						"required": []string{"id", "uses"},
					},
				},
			},
			"required": []string{"steps"},
		},
		NeedApproval: true,
		Exec:         execRunPipeline,
	}
}

// runJobTool 运行时合成的任务触发工具。不能放进 aiTools 包级注册表：
// aiTools → execRunJob → RunJobNow → ... → aiToolByName → allTools → aiTools
// 会构成 Go 包级初始化循环（与 run_pipeline 同理）。
func runJobTool() aiTool {
	return aiTool{
		Name: "run_job",
		Desc: "立即执行一次已有的定时任务：按 jobId 读取其当前 Definition，执行并写入该任务的运行历史，同时按任务配置发送通知。只能触发自己的任务；全局公共任务按调用者身份执行一次，不会展开给其他用户",
		Params: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"jobId": map[string]any{"type": "integer", "description": "任务 ID（可用 list_jobs 查询），必填"},
			},
			"required": []string{"jobId"},
		},
		NeedApproval: true,
		Exec:         execRunJob,
	}
}

// aiToolsPayload 组装 OpenAI /chat/completions 的 tools 参数
func aiToolsPayload(tools []aiTool) []map[string]any {
	payloads := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		payloads = append(payloads, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        t.Name,
				"description": t.Desc,
				"parameters":  t.Params,
			},
		})
	}
	return payloads
}

// summarizeToolArgs 日志用的参数摘要：只保留排障定位需要的短字段，
// 正文类参数（notify_user 的 body、write_file 的 content）与编排 Definition
// 一律只打字节数/步骤数，避免单条日志几 KB。
func summarizeToolArgs(raw string) string {
	if raw == "" {
		return ""
	}
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil {
		return fmt.Sprintf("%d bytes", len(raw))
	}
	var parts []string
	for _, k := range []string{"query", "path", "subject", "prompt"} {
		if v, ok := m[k].(string); ok && v != "" {
			parts = append(parts, fmt.Sprintf("%s=%q", k, truncateStr(v, 120)))
		}
	}
	for _, k := range []string{"jobId", "taskId", "topK", "numResults"} {
		if v, ok := m[k]; ok {
			parts = append(parts, fmt.Sprintf("%s=%v", k, v))
		}
	}
	for _, k := range []string{"body", "content"} {
		if v, ok := m[k].(string); ok {
			parts = append(parts, fmt.Sprintf("%s_bytes=%d", k, len(v)))
		}
	}
	if arr, ok := m["steps"].([]any); ok {
		ids := make([]string, 0, len(arr))
		for _, it := range arr {
			if step, ok := it.(map[string]any); ok {
				if id, _ := step["id"].(string); id != "" {
					ids = append(ids, id)
				}
			}
		}
		if len(ids) > 5 {
			ids = append(ids[:5], "…")
		}
		if len(ids) > 0 {
			parts = append(parts, fmt.Sprintf("steps=%d[%s]", len(arr), strings.Join(ids, ",")))
		} else {
			parts = append(parts, fmt.Sprintf("steps=%d", len(arr)))
		}
	}
	if len(parts) == 0 {
		return fmt.Sprintf("%d bytes", len(raw))
	}
	return strings.Join(parts, " ")
}

// validateToolArgs 参数名白名单校验：schema 里没声明的字段直接报错。
//
// 此前只做 JSON 解析，模型塞的未知字段被静默忽略——`send_email` 的 `cc` 就这么
// 消失过（任务返回 ok、实际只发本人），模型也永远收不到纠错信号。
// properties 为空（无参工具 / 远端 MCP 未给 schema）时不限制。
func validateToolArgs(tool *aiTool, args map[string]any) error {
	props, _ := tool.Params["properties"].(map[string]any)
	if len(props) == 0 || len(args) == 0 {
		return nil
	}
	var unknown []string
	for key := range args {
		if _, ok := props[key]; !ok {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	sort.Strings(unknown)
	allowed := make([]string, 0, len(props))
	for key := range props {
		allowed = append(allowed, key)
	}
	sort.Strings(allowed)
	return fmt.Errorf("unknown argument(s) %s: %s only accepts %s",
		strings.Join(unknown, ", "), tool.Name, strings.Join(allowed, ", "))
}

// execAITool 分发执行一次工具调用：
// 解析 arguments JSON → 查注册表 → 校验参数名 → 执行（panic 兜底）→ 结果限长。
func (s *Server) execAITool(ctx iris.Context, call aiToolCall) (result any) {
	tool := s.aiToolByName(call.Function.Name)
	if tool == nil {
		return map[string]any{"error": "unknown tool: " + call.Function.Name}
	}

	defer func() {
		if r := recover(); r != nil {
			slog.Error("ai tool panic", "tool", tool.Name, "panic", r)
			result = map[string]any{"error": fmt.Sprintf("tool internal error: %v", r)}
		}
	}()

	args := map[string]any{}
	if strings.TrimSpace(call.Function.Arguments) != "" {
		if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
			return map[string]any{"error": "invalid arguments JSON: " + err.Error()}
		}
	}
	if verr := validateToolArgs(tool, args); verr != nil {
		return map[string]any{"error": verr.Error()}
	}

	// 读类/检索类调用高频且无副作用，降为 Debug；写操作与编排保留 Info，
	// 避免定时任务每轮检索刷屏（一次补跑可产生数十条）。
	level := slog.LevelDebug
	if tool.NeedApproval {
		level = slog.LevelInfo
	}
	slog.Log(ctx, level, "ai tool call", "org", currentOrgID(ctx), "user", currentUserID(ctx),
		"tool", tool.Name, "args", summarizeToolArgs(call.Function.Arguments))

	start := time.Now()
	result = tool.Exec(s, ctx, args)
	s.auditToolCall(ctx, tool.Name, args, result, start)
	if b, err := json.Marshal(result); err == nil && len(b) > aiToolMaxResult {
		return degradeToolResult(result, len(b))
	}
	return result
}

// degradeToolResult 工具结果超限时的降级：结果是「map 里一个大数组」时只回
// 前 N 条（二分出能装下的条数），并带 total/returned，让模型知道还有多少没取到、
// 据此收窄查询；正文在单个字符串字段（MCP 的 {"result": ...}）时截出能装下的
// 前缀并保留原字段，让模型先用部分结果；其它形状退回「错误 + 原文前缀 + 未返回字节数」。
// 直接硬报错会让调用方在同一处反复重试（见 list_jobs / MCP 搜索的踩坑）。
func degradeToolResult(result any, total int) any {
	m, ok := result.(map[string]any)
	if !ok {
		return toolResultTooLarge(result, total)
	}
	key, arr, count := largestSliceField(m)
	if count > 0 {
		// 二分找能装下的最大条数：数组元素大小不均（长 prompt、长日志），
		// 按平均数估不靠谱，直接按序列化后的实际大小二分
		lo, hi, best := 0, count, 0
		for lo <= hi {
			mid := (lo + hi) / 2
			if toolResultSize(withSlicedField(m, key, arr, mid)) <= aiToolMaxResult {
				best, lo = mid, mid+1
			} else {
				hi = mid - 1
			}
		}
		if best > 0 {
			out := withSlicedField(m, key, arr, best)
			out["truncated"] = true
			out["total"] = count
			out["returned"] = best
			out["bytes"] = total
			return out
		}
	}
	if skey, sval, ok := largestStringField(m); ok {
		if out, ok := clipStringResult(m, skey, sval, total); ok {
			return out
		}
	}
	return toolResultTooLarge(m, total)
}

// clipStringResult 单字段超长字符串：按 rune 二分出能装进预算的前缀，
// 保留原字段名并带 truncated/bytes/note，模型据此知道结果被截断。
func clipStringResult(m map[string]any, key, val string, total int) (map[string]any, bool) {
	runes := []rune(val)
	build := func(n int) map[string]any {
		out := withStringField(m, key, string(runes[:n]))
		out["truncated"] = true
		out["bytes"] = total
		out["note"] = "结果已截断，只返回前一部分；需要更多请缩小查询范围或改用更精确的参数"
		return out
	}
	lo, hi, best := 0, len(runes), -1
	for lo <= hi {
		mid := (lo + hi) / 2
		if toolResultSize(build(mid)) <= aiToolMaxResult {
			best, lo = mid, mid+1
		} else {
			hi = mid - 1
		}
	}
	if best <= 0 {
		return nil, false
	}
	return build(best), true
}

// largestStringField 找 map 中最长的字符串字段（无字符串时 ok=false）。
func largestStringField(m map[string]any) (key, val string, ok bool) {
	size := -1
	for k, v := range m {
		s, isStr := v.(string)
		if !isStr || len(s) <= size {
			continue
		}
		key, val, size, ok = k, s, len(s), true
	}
	return key, val, ok
}

// withStringField 复制 map 并替换指定字符串字段（不改动原 map）。
func withStringField(m map[string]any, key, val string) map[string]any {
	out := make(map[string]any, len(m)+3)
	for k, v := range m {
		out[k] = v
	}
	out[key] = val
	return out
}

// largestSliceField 找出 map 中序列化后最大的数组字段（无数组时 count=0）。
func largestSliceField(m map[string]any) (key string, arr reflect.Value, count int) {
	size := -1
	for k, v := range m {
		rv := reflect.ValueOf(v)
		if rv.Kind() != reflect.Slice || rv.IsNil() {
			continue
		}
		n := rv.Len()
		if n == 0 {
			continue
		}
		if s := len(mustJSON(v)); s > size {
			key, arr, count, size = k, rv, n, s
		}
	}
	return key, arr, count
}

// withSlicedField 复制 map 并把指定数组字段截到前 n 条（不改动原 map）。
func withSlicedField(m map[string]any, key string, arr reflect.Value, n int) map[string]any {
	out := make(map[string]any, len(m)+4)
	for k, v := range m {
		out[k] = v
	}
	out[key] = arr.Slice(0, n).Interface()
	return out
}

// toolResultTooLarge 兜底：错误 + 原文前缀 + 未返回字节数。
func toolResultTooLarge(result any, total int) any {
	b := mustJSON(result)
	if total <= 0 {
		total = len(b)
	}
	prefix := string(b[:clipRuneBoundary(string(b), aiToolMaxResult)])
	return map[string]any{
		"error":     "tool result too large, please narrow the query",
		"bytes":     total,
		"remain":    total - len(prefix),
		"truncated": prefix,
	}
}

// toolResultSize 序列化后的字节数（失败按 0 处理，只用于比较大小）。
func toolResultSize(v any) int { return len(mustJSON(v)) }

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

// ============================================================
// 工具执行器
// ============================================================

// execListDir 列目录：路径沙箱校验 → ReadDir → 过滤隐藏条目
func execListDir(s *Server, ctx iris.Context, args map[string]any) any {
	path, _ := args["path"].(string)
	if strings.TrimSpace(path) == "" {
		path = "/"
	}
	fsPath, _, ok := s.resolveUserPathSafe(ctx, path)
	if !ok {
		return map[string]any{"error": "invalid path"}
	}
	entries, err := os.ReadDir(fsPath)
	if err != nil {
		return map[string]any{"error": "read dir failed: " + err.Error()}
	}
	items := make([]map[string]any, 0, len(entries))
	for _, e := range entries {
		if s.isHidden(e.Name()) {
			continue
		}
		item := map[string]any{"name": e.Name(), "isDir": e.IsDir()}
		if !e.IsDir() {
			if info, err := e.Info(); err == nil {
				item["size"] = info.Size()
			}
		}
		items = append(items, item)
	}
	return map[string]any{"path": path, "entries": items}
}

// execReadFile 分段读文本文件：按字节窗口（默认/最多 12KB）只读这一段，
// 文件本体不设上限，靠 hasMore + nextOffset 续读；二进制粗判只看文件前 512 字节。
func execReadFile(s *Server, ctx iris.Context, args map[string]any) any {
	path, _ := args["path"].(string)
	if strings.TrimSpace(path) == "" {
		return map[string]any{"error": "path is required"}
	}
	fsPath, cleanRel, ok := s.resolveUserPathSafe(ctx, path)
	if !ok {
		return map[string]any{"error": "invalid path"}
	}
	info, err := os.Stat(fsPath)
	if err != nil {
		return map[string]any{"error": "file not found"}
	}
	if info.IsDir() {
		return map[string]any{"error": "path is a directory, use list_dir instead"}
	}
	size := info.Size()
	offset := int64(0)
	if v, ok := args["offset"].(float64); ok && v > 0 {
		offset = int64(v)
	}
	if offset > size {
		return map[string]any{"error": "offset beyond file size", "size": size}
	}
	limit := aiReadFileMaxBytes
	if v, ok := args["limit"].(float64); ok && v > 0 && int(v) < limit {
		limit = int(v)
	}
	if remain := size - offset; remain < int64(limit) {
		limit = int(remain)
	}
	f, err := os.Open(fsPath)
	if err != nil {
		return map[string]any{"error": "read file failed"}
	}
	defer f.Close()
	// 粗判二进制：文件前 512 字节含 NUL 视为二进制文件（与窗口无关）
	head := make([]byte, 512)
	n, _ := f.ReadAt(head, 0)
	for _, b := range head[:n] {
		if b == 0 {
			return map[string]any{"error": "binary file not supported"}
		}
	}
	content, end := readFileWindow(f, size, offset, limit)
	out := map[string]any{
		"path": cleanRel, "size": size, "offset": offset,
		"content": content, "hasMore": end < size,
	}
	if end < size {
		out["nextOffset"] = end
	}
	return out
}

// readFileWindow 读 [offset, offset+limit) 这一段，返回内容与结束位置。
// 窗口尾部若正好切断多字节字符，退回到完整 rune 边界再返回，
// end 相应前移，续读从该字符的首字节开始，不会漏字符也不会出现乱码。
func readFileWindow(f *os.File, size, offset int64, limit int) (string, int64) {
	if limit <= 0 {
		return "", offset
	}
	buf := make([]byte, limit)
	n, _ := f.ReadAt(buf, offset)
	if n == 0 {
		return "", offset
	}
	buf = buf[:n]
	if offset+int64(n) < size {
		buf = trimPartialRune(buf)
	}
	return string(buf), offset + int64(len(buf))
}

// trimPartialRune 去掉尾部被切断的多字节字符（最多 3 字节）。
func trimPartialRune(b []byte) []byte {
	if utf8.Valid(b) {
		return b
	}
	for i := 1; i <= 3 && i < len(b); i++ {
		if cut := b[:len(b)-i]; utf8.Valid(cut) {
			return cut
		}
	}
	return b
}

// execSearchFiles 语义检索用户文件（RAG）：query → 向量 KNN → 片段列表
// （含路径与起始行号）。片段自带原文，比开一个 12KB 的 read_file 窗口更省；
// 命中为空明确要求停止检索，避免模型换关键词反复试探。
func execSearchFiles(s *Server, ctx iris.Context, args map[string]any) any {
	if s.rag == nil {
		return map[string]any{"error": "RAG not enabled (ai.embedding not configured)"}
	}
	query, _ := args["query"].(string)
	query = strings.TrimSpace(query)
	if query == "" {
		return map[string]any{"error": "query is required"}
	}
	topK := 5
	if v, ok := args["topK"].(float64); ok && v >= 1 && v <= 10 {
		topK = int(v)
	}
	hits, err := s.rag.Search(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), query, topK)
	if err != nil {
		return map[string]any{"error": "search failed: " + err.Error()}
	}
	if len(hits) == 0 {
		return map[string]any{"ok": true, "hits": []any{}, "hint": "无命中：停止检索，直接说明未找到"}
	}
	// 片段截断：topK=10 全中文长块会逼近 32KB 工具结果上限（截断=整个结果变错误提示）
	const quoteMax = 500
	trimmed := make([]map[string]any, len(hits))
	for i, h := range hits {
		content := h.Content
		if len([]rune(content)) > quoteMax {
			content = string([]rune(content)[:quoteMax]) + "…"
		}
		trimmed[i] = map[string]any{
			"path": h.Path, "startLine": h.StartLine, "content": content,
		}
	}
	return map[string]any{
		"ok":   true,
		"hits": trimmed,
		"hint": "片段含文件路径与起始行号；需要更大上下文时对该文件 read_file（路径取自 hits）",
	}
}

// execListTasks 查任务：默认只返回未完成，可选包含已完成，上限 100 条
// taskListLimit / taskListLimitMax list_tasks 的默认与上限条数。
// 一次拉全量会被工具结果上限截断（实测 79 条里 69 条已完成就 6.5 KB），
// 所以默认就要收窄，翻页与过滤交给调用方显式指定。
const (
	taskListLimit    = 50
	taskListLimitMax = 100
)

// execListTasks 任务列表：status 分组 + query 标题过滤 + limit/offset 翻页。
// 返回 total（过滤后总数）与 hasMore，调用方据此决定是否继续取，而不是靠猜。
func execListTasks(s *Server, ctx iris.Context, args map[string]any) any {
	tasks, err := s.db.GetTasks(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx))
	if err != nil {
		return map[string]any{"error": "get tasks failed"}
	}
	status := "open"
	if v, ok := args["status"].(string); ok && strings.TrimSpace(v) != "" {
		status = strings.ToLower(strings.TrimSpace(v))
	}
	// 兼容老调用：includeDone=true 时拉全部
	if v, ok := args["includeDone"].(bool); ok && v {
		status = "all"
	}
	switch status {
	case "open", "done", "all":
	default:
		return map[string]any{"error": "status must be open / done / all"}
	}
	query, _ := args["query"].(string)
	query = strings.ToLower(strings.TrimSpace(query))

	matched := make([]map[string]any, 0, len(tasks))
	for _, t := range tasks {
		isDone := t.Status == "done"
		if status == "open" && isDone {
			continue
		}
		if status == "done" && !isDone {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(t.Title), query) {
			continue
		}
		item := map[string]any{
			"id":       string(t.ID),
			"title":    t.Title,
			"status":   t.Status,
			"priority": t.Priority,
			"due":      t.Due,
			"progress": t.Progress,
		}
		// 抄送只在有值时出现：多数任务没有抄送，空数组会白白占工具结果长度。
		// 值是 users.id，模型要显示人名时先 list_contacts 映射（同 create/update 的入参口径）。
		if len(t.CC) > 0 {
			item["cc"] = t.CC
		}
		matched = append(matched, item)
	}

	limit := argInt(args, "limit")
	if limit <= 0 {
		limit = taskListLimit
	}
	if limit > taskListLimitMax {
		limit = taskListLimitMax
	}
	offset := argInt(args, "offset")
	if offset < 0 {
		offset = 0
	}
	if offset > len(matched) {
		offset = len(matched)
	}
	end := offset + limit
	if end > len(matched) {
		end = len(matched)
	}
	return map[string]any{
		"tasks":    matched[offset:end],
		"total":    len(matched),
		"returned": end - offset,
		"offset":   offset,
		"hasMore":  end < len(matched),
	}
}

// repeatParamSchema create_task / update_task 共用的重复规则参数描述
// （RFC 5545 RRULE 子集，与 Calendar 的 repeat 字段对齐）。
func repeatParamSchema() map[string]any {
	return map[string]any{
		"type":        "object",
		"description": "重复规则（可选）。两种含义由任务的跨度决定：(1) 单日任务（scheduled 与 due 同一天）传了 repeat 就按规则生成后续实例，完成/跳过当前实例后自动生成下一条独立任务；(2) 跨天任务（due 晚于 scheduled，例如持续 5 天）的 repeat 只表示「持续期内按 freq 重复提醒」，任务本身覆盖这几天，不生成任何实例，此时 until/count/byDay/leadDays 无意义。做「每月第一个周五提前一周提醒」这类任务时，scheduled 填第一个实例的真实日期，repeat 用 {freq:\"monthly\", byDay:[{weekday:5, ordinal:1}]}；提前量体现在 scheduled 与锚点的日差上，后续实例会自动保留同样的提前量。注意单日系列的任务的 due 只是「本条截止」，不会终止系列；用户说「到某天/本周五为止」「持续到这周」又要求重复时，必须把那个日期同时写进 until，否则系列会一直生成",
		"properties": map[string]any{
			"freq": map[string]any{
				"type":        "string",
				"enum":        []string{"daily", "weekdays", "weekly", "monthly", "yearly"},
				"description": "频率：daily 每天 / weekdays 每个工作日 / weekly 每周 / monthly 每月 / yearly 每年",
			},
			"interval": map[string]any{
				"type":        "integer",
				"description": "间隔倍数（每 N 个频率单位），默认 1",
			},
			"byDay": map[string]any{
				"type":        "array",
				"description": "monthly 下指定「第 N 个星期 X」，如每月第一个周五 = [{weekday:5, ordinal:1}]",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"weekday": map[string]any{"type": "integer", "description": "星期：1=周一 … 7=周日"},
						"ordinal": map[string]any{"type": "integer", "description": "1=当月第一个，-1=最后一个；省略 = 第一个"},
					},
					"required": []string{"weekday"},
				},
			},
			"until": map[string]any{
				"type":        "string",
				"description": "系列结束日期 YYYY-MM-DD（含当天），不传 = 无限重复。用户说「到 X 截止」并要重复时填这里（等价于 Calendar 的 endDate）——只写任务的 due 不会停止生成",
			},
			"count": map[string]any{
				"type":        "integer",
				"description": "总次数（含首条），不传 = 无限重复",
			},
			"leadDays": map[string]any{
				"description": "提前量（天）：单值 = 只提前这一档（0/不传 = 准时）；数组 = 多档同时提前（如 [7,3,1] 表示提前 7 天、3 天、1 天各提醒一次）。数组的最小档决定 scheduled 与锚点的日差——scheduled = 锚点 − min(leadDays)，其余档由服务端换算成额外提醒，不要为每一档单独建任务。例：每月 10 号为锚点、三档提前 → leadDays [1,3,7]、scheduled 填每月 9 号 09:00；只要提前一周 → leadDays 7、scheduled 填每月 3 号 09:00",
				"oneOf": []any{
					map[string]any{"type": "integer"},
					map[string]any{
						"type":     "array",
						"items":    map[string]any{"type": "integer"},
						"minItems": 1,
						"maxItems": 8,
					},
				},
			},
		},
		"required": []string{"freq"},
	}
}

// repeatEndLabel 把重复规则的结束条件翻成一句话回给模型。
// 模型经常把任务的 due 当成系列结束，回显能立刻暴露「其实没设 until」。
func repeatEndLabel(r *db.RepeatRule) string {
	if r == nil {
		return ""
	}
	if r.Until != "" {
		return "至 " + r.Until
	}
	if r.Count > 0 {
		return fmt.Sprintf("共 %d 次", r.Count)
	}
	return "无限重复（不随任务的 due 结束）"
}

// repeatOutcome 回给模型的重复结论。跨天任务（due 晚于 scheduled）的 repeat 只表示
// 「持续期内重复提醒」，结束条件就是跨度终点，不该再提示「无限重复、请补 until」。
func repeatOutcome(t db.TaskItem) (label, hint string) {
	if t.Repeat == nil {
		return "", ""
	}
	if t.Due != "" && t.Due > t.Scheduled {
		return "持续期内提醒（至 " + t.Due + "）", ""
	}
	label = repeatEndLabel(t.Repeat)
	if t.Repeat.Until == "" && t.Repeat.Count == 0 {
		hint = "该规则没有结束条件，会一直生成；若用户说的「到某天截止」是要停止重复，请补 repeat.until 再更新一次"
	}
	return label, hint
}

// taskCCParamSchema 任务抄送参数：create 与 update 共用；update 补「传 [] 清空」。
func taskCCParamSchema(forUpdate bool) map[string]any {
	desc := "邮件抄送人：同组织用户 id 数组（最多 10 个，自动剔除本人），任务到期与时刻提醒邮件会带上 Cc。id 用 list_contacts 查（按姓名 / 邮箱过滤），不要编造"
	if forUpdate {
		desc += "；传 [] 清空抄送，不传则保留原值"
	}
	return map[string]any{
		"type":        "array",
		"items":       map[string]any{"type": "integer"},
		"description": desc,
	}
}

// taskCCFromArgs 解析 cc 参数；given=true 表示模型显式传了该字段（update 据此覆盖或清空）。
func taskCCFromArgs(args map[string]any) (ids []int64, given bool, err error) {
	raw, ok := args["cc"]
	if !ok {
		return nil, false, nil
	}
	if raw == nil {
		return nil, true, nil
	}
	arr, ok := raw.([]any)
	if !ok {
		return nil, true, fmt.Errorf("cc must be an array of user ids")
	}
	ids = make([]int64, 0, len(arr))
	for _, it := range arr {
		n, ok := it.(float64)
		if !ok || n <= 0 || n != float64(int64(n)) {
			return nil, true, fmt.Errorf("cc items must be positive user ids")
		}
		ids = append(ids, int64(n))
	}
	return ids, true, nil
}

// execListContacts 同组织可抄送成员（只读）：给 cc 选人用，不做任何写操作。
func execListContacts(s *Server, ctx iris.Context, args map[string]any) any {
	items, err := s.db.ListOrgUserOptions(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx))
	if err != nil {
		return map[string]any{"error": "list contacts failed"}
	}
	q, _ := args["query"].(string)
	q = strings.ToLower(strings.TrimSpace(q))
	out := make([]map[string]any, 0, len(items))
	for _, u := range items {
		if q != "" && !strings.Contains(strings.ToLower(u.Name+" "+u.Nickname+" "+u.Email), q) {
			continue
		}
		out = append(out, map[string]any{
			"id": u.ID, "name": u.Name, "nickname": u.Nickname,
			"email": u.Email, "hasEmail": u.HasEmail, "disabled": u.Disabled,
		})
	}
	total := len(out)
	if len(out) > 50 {
		out = out[:50]
	}
	return map[string]any{
		"contacts": out, "total": total, "returned": len(out),
		"note": "id 可直接用于 create_task / update_task 的 cc；未激活联系人只能抄送、不能登录",
	}
}

// repeatUpdateParamSchema update_task 用：在共用描述上补「传 null 取消重复」，
// 否则模型只看 type=object，不知道能显式清空规则。
func repeatUpdateParamSchema() map[string]any {
	s := repeatParamSchema()
	if d, ok := s["description"].(string); ok {
		s["description"] = d + "。update_task 传 null = 取消重复（不再按规则生成后续实例）"
	}
	return s
}

// repeatLead 是 repeat.leadDays 的解析结果。
// give = 模型这次给了 leadDays（区分「没给、别动提醒」与「给了单值、清掉残留多档」）；
// reminders = 要写入任务的提醒偏移（升序、含最小档 0；单值时为 nil）；
// maxDays = 最大档，用于和前端同款的「提前量压过周期」校验。
type repeatLead struct {
	reminders []int
	give      bool
	maxDays   int
}

// repeatRuleFromArgs 解析模型给出的 repeat 参数；非法取值返回错误让模型纠正。
// 兼容 Calendar 命名：frequency 等价 freq，endDate 等价 until。
// leadDays 支持多档：最小档写进 rule.LeadDays（决定 scheduled 与锚点的日差），
// 全档（含最小档 = 0）换算成 (d − min) × 1440 的提醒偏移，与前端 chips 语义一致。
func repeatRuleFromArgs(v any) (*db.RepeatRule, repeatLead, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, repeatLead{}, fmt.Errorf("repeat must be an object")
	}
	freq, _ := m["freq"].(string)
	if freq == "" {
		freq, _ = m["frequency"].(string)
	}
	switch freq {
	case "daily", "weekdays", "weekly", "monthly", "yearly":
	default:
		return nil, repeatLead{}, fmt.Errorf("repeat.freq must be daily|weekdays|weekly|monthly|yearly")
	}
	r := &db.RepeatRule{Freq: freq}
	if n, ok := m["interval"].(float64); ok && n > 0 {
		r.Interval = int(n)
	}
	until, _ := m["until"].(string)
	if until == "" {
		until, _ = m["endDate"].(string)
	}
	if until != "" {
		if _, err := time.Parse("2006-01-02", until); err != nil {
			return nil, repeatLead{}, fmt.Errorf("repeat.until must be YYYY-MM-DD")
		}
		r.Until = until
	}
	if n, ok := m["count"].(float64); ok && n > 0 {
		r.Count = int(n)
	}
	var lead repeatLead
	leadDays, err := leadDaysFromArgs(m["leadDays"])
	if err != nil {
		return nil, repeatLead{}, err
	}
	if len(leadDays) > 0 {
		lead.give = true
		lead.maxDays = leadDays[len(leadDays)-1]
		r.LeadDays = leadDays[0]
	}
	if len(leadDays) > 1 {
		for _, d := range leadDays {
			lead.reminders = append(lead.reminders, (d-leadDays[0])*1440)
		}
	}
	if arr, ok := m["byDay"].([]any); ok {
		for _, it := range arr {
			im, ok := it.(map[string]any)
			if !ok {
				return nil, repeatLead{}, fmt.Errorf("repeat.byDay items must be objects")
			}
			wd, _ := im["weekday"].(float64)
			if wd < 1 || wd > 7 {
				return nil, repeatLead{}, fmt.Errorf("repeat.byDay.weekday must be 1-7 (1=Monday, 7=Sunday)")
			}
			ord := 0
			if o, ok := im["ordinal"].(float64); ok {
				ord = int(o)
			}
			if ord < -1 || ord > 5 {
				return nil, repeatLead{}, fmt.Errorf("repeat.byDay.ordinal must be -1..5")
			}
			r.ByDay = append(r.ByDay, db.RepeatByDay{Weekday: int(wd), Ordinal: ord})
		}
	}
	return r, lead, nil
}

// leadDaysFromArgs 解析提前量：单值 int 或多档 int 数组，返回升序去重后的天数。
// 数值非法（负数/超 365/非整数）直接报错，让模型改；空数组视为未提供。
func leadDaysFromArgs(v any) ([]int, error) {
	switch lv := v.(type) {
	case nil:
		return nil, nil
	case float64:
		if lv < 0 || lv > 365 || lv != float64(int(lv)) {
			return nil, fmt.Errorf("repeat.leadDays must be an integer 0-365")
		}
		return []int{int(lv)}, nil
	case []any:
		if len(lv) == 0 {
			return nil, fmt.Errorf("repeat.leadDays array must not be empty")
		}
		if len(lv) > 8 {
			return nil, fmt.Errorf("repeat.leadDays supports at most 8 entries")
		}
		seen := make(map[int]bool, len(lv))
		days := make([]int, 0, len(lv))
		for _, it := range lv {
			n, ok := it.(float64)
			if !ok || n < 0 || n > 365 || n != float64(int(n)) {
				return nil, fmt.Errorf("repeat.leadDays items must be integers 0-365")
			}
			if d := int(n); !seen[d] {
				seen[d] = true
				days = append(days, d)
			}
		}
		sort.Ints(days)
		return days, nil
	default:
		return nil, fmt.Errorf("repeat.leadDays must be an integer or an array of integers")
	}
}

// validateRepeatLead 提前量必须小于周期间隔（与前端 leadOverlapDays 同一口径），
// 否则最早的提醒会压到上一条任务上。周期天数按名义值估：月 28 天、年 365 天。
func validateRepeatLead(r *db.RepeatRule, maxDays int) error {
	if r == nil || maxDays <= 0 {
		return nil
	}
	interval := r.Interval
	if interval < 1 {
		interval = 1
	}
	var unit string
	var period int
	switch r.Freq {
	case "daily":
		unit, period = "天", interval
	case "weekdays":
		unit, period = "个工作日", interval*7
	case "weekly":
		unit, period = "周", interval*7
	case "monthly":
		unit, period = "月", interval*28
	case "yearly":
		unit, period = "年", interval*365
	default:
		return nil
	}
	if maxDays >= period {
		return fmt.Errorf("repeat.leadDays 最大 %d 天不小于周期「每 %d %s」（约 %d 天）：最早的提醒会与上一条重叠，请缩短提前量或拉长间隔", maxDays, interval, unit, period)
	}
	return nil
}

// execCreateTask 建任务：字段取值与前端 Todo 应用保持一致
// （status: todo/progress/done；priority: high/medium/low；due: YYYY-MM-DD）
func execCreateTask(s *Server, ctx iris.Context, args map[string]any) any {
	title, _ := args["title"].(string)
	title = strings.TrimSpace(title)
	if title == "" {
		return map[string]any{"error": "title is required"}
	}
	priority, _ := args["priority"].(string)
	switch priority {
	case "high", "medium", "low":
	default:
		priority = "medium"
	}
	// 状态：默认待办；done 同时把进度置满（与 update_task 改 done 的语义一致），
	// 这样「已做完」的事一次调用就落成 done，不用再补一次审批过的 update_task。
	status, _ := args["status"].(string)
	status = strings.ToLower(strings.TrimSpace(status))
	switch status {
	case "":
		status = "todo"
	case "todo", "progress", "done":
	default:
		return map[string]any{"error": "status must be todo|progress|done"}
	}
	due, _ := args["due"].(string)
	scheduled, _ := args["scheduled"].(string)
	dueTime, _ := args["dueTime"].(string)
	scheduledTime, _ := args["scheduledTime"].(string)
	scheduled, scheduledTime, due, dueTime, err := resolveTaskWindow(
		scheduled, scheduledTime, due, dueTime, time.Now())
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	content, _ := args["content"].(string)

	var repeat *db.RepeatRule
	var lead repeatLead
	if v, ok := args["repeat"]; ok && v != nil {
		r, ld, err := repeatRuleFromArgs(v)
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		repeat, lead = r, ld
	}

	// 跨天重复（due 晚于 scheduled）的 repeat 只表示「持续期内按频率提醒」：
	// 与前端 normalizeSpanRepeatTask 一致，只留 freq/interval，提前量不写 reminders。
	spanRepeat := due > scheduled
	if spanRepeat && repeat != nil {
		repeat = &db.RepeatRule{Freq: repeat.Freq, Interval: repeat.Interval}
	}
	if !spanRepeat {
		if err := validateRepeatLead(repeat, lead.maxDays); err != nil {
			return map[string]any{"error": err.Error()}
		}
	}
	// 抄送：与 HTTP 接口同一套归一/校验（去重、剔本人、≤10、同组织）
	ccIDs, _, err := taskCCFromArgs(args)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	ccIDs = normalizeCCIDs(ccIDs, currentUserID(ctx))
	if err := s.validateTaskCC(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), ccIDs); err != nil {
		return map[string]any{"error": err.Error()}
	}
	progress := 0
	if status == "done" {
		progress = 100
	}
	task := db.TaskItem{
		ID:            db.FlexString("ai-" + newAITaskID()),
		Title:         title,
		Content:       content,
		Status:        status,
		Priority:      priority,
		Scheduled:     scheduled,
		Due:           due,
		DueTime:       dueTime,
		ScheduledTime: scheduledTime,
		Progress:      progress,
		Repeat:        repeat,
		CC:            ccIDs,
		Assignee:      db.FlexString(strconv.FormatInt(currentUserID(ctx), 10)),
	}
	if !spanRepeat {
		task.Reminders = lead.reminders
	}
	rev, err := s.db.AddTask(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), task)
	if err != nil {
		return map[string]any{"error": "create task failed"}
	}
	out := map[string]any{"ok": true, "taskId": string(task.ID), "title": title,
		"status": status, "priority": priority,
		"scheduled": scheduled, "scheduledTime": scheduledTime,
		"due": due, "dueTime": dueTime, "revision": rev}
	if len(task.CC) > 0 {
		out["cc"] = task.CC
	}
	if repeat != nil {
		out["repeat"] = repeat
		if len(lead.reminders) > 0 && !spanRepeat {
			out["reminders"] = lead.reminders
			out["repeatLead"] = repeatLeadLabel(repeat.LeadDays, lead.reminders)
		}
		if spanRepeat {
			out["repeatNormalized"] = "跨天重复任务只保留 freq/interval（持续期内按频率提醒），提前量与结束条件已忽略"
		}
		label, hint := repeatOutcome(task)
		out["repeatEnd"] = label
		if hint != "" {
			out["repeatHint"] = hint
		}
	}
	return out
}

// repeatLeadLabel 把多档提醒偏移翻成「提前 7 天 / 提前 3 天 / 提前 1 天 / 准时」，
// 回给模型确认落库的档位，避免它以为多档需要建多条任务。
func repeatLeadLabel(leadDays int, reminders []int) string {
	parts := make([]string, 0, len(reminders))
	for i := len(reminders) - 1; i >= 0; i-- { // reminders 升序，倒着拼让大档在前
		off := reminders[i]
		switch {
		case off == 0 && leadDays == 0:
			parts = append(parts, "准时")
		case off%1440 == 0:
			parts = append(parts, fmt.Sprintf("提前 %d 天", leadDays+off/1440))
		default:
			parts = append(parts, fmt.Sprintf("提前 %d 分钟", off))
		}
	}
	return strings.Join(parts, " / ")
}

// resolveTaskWindow 归一化 create_task 的时间窗（与前端「新建任务」的默认一致）：
//   - 未给开始：取当前时刻（日期 + HH:mm；整点 00:00 归一为空串 = 无精确提醒）
//   - 未给截止：开始时刻 + 1 小时，跨零点时截止日期顺延；开始没有精确时刻时与开始同日
//
// 返回归一化后的 (scheduled, scheduledTime, due, dueTime)；err 直接作为工具错误回给模型。
func resolveTaskWindow(scheduled, scheduledTime, due, dueTime string, now time.Time) (string, string, string, string, error) {
	norm := func(t string) string {
		if t == "00:00" {
			return ""
		}
		return t
	}
	scheduledTime, dueTime = norm(scheduledTime), norm(dueTime)
	if !validHHMM(scheduledTime) || !validHHMM(dueTime) {
		return "", "", "", "", fmt.Errorf("dueTime/scheduledTime must be HH:mm")
	}

	if scheduled == "" {
		scheduled = now.Format("2006-01-02")
		if scheduledTime == "" {
			scheduledTime = norm(now.Format("15:04"))
		}
	}
	if _, err := time.Parse("2006-01-02", scheduled); err != nil {
		return "", "", "", "", fmt.Errorf("scheduled must be YYYY-MM-DD")
	}

	if due == "" {
		if scheduledTime == "" {
			due = scheduled
		} else {
			start, err := time.ParseInLocation("2006-01-02 15:04", scheduled+" "+scheduledTime, time.Local)
			if err != nil {
				return "", "", "", "", fmt.Errorf("scheduled + scheduledTime is not a valid moment")
			}
			end := start.Add(time.Hour)
			due = end.Format("2006-01-02")
			dueTime = norm(end.Format("15:04"))
		}
	}
	if _, err := time.Parse("2006-01-02", due); err != nil {
		return "", "", "", "", fmt.Errorf("due must be YYYY-MM-DD")
	}
	if scheduled > due {
		return "", "", "", "", fmt.Errorf("scheduled must not be later than due")
	}
	return scheduled, scheduledTime, due, dueTime, nil
}

// validHHMM 校验 HH:mm 时刻（空串合法 = 无精确时间）
func validHHMM(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse("15:04", s)
	return err == nil
}

// newAITaskID 生成 AI 建任务用的 ID：毫秒时间戳 + 4 字节随机数
func newAITaskID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%d-%s", time.Now().UnixMilli(), hex.EncodeToString(b))
}

// ============================================================
// AI 定时任务工具执行器
// ============================================================

// execListAIJobs 列出当前用户的定时任务（含全局公共任务，标注只读）
// execRunJob 手动触发一次已有任务；审批由工具 NeedApproval 负责。
func execRunJob(s *Server, ctx iris.Context, args map[string]any) any {
	jobID := aiJobIDFromArgs(args["jobId"])
	if jobID <= 0 {
		return map[string]any{"error": "jobId is required"}
	}
	state, stateErr := s.jobEntryState(ctx, jobID)
	if stateErr != nil {
		return map[string]any{"error": stateErr.Error()}
	}
	baseCtx := aiToolRunCtx(ctx)
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	if err := s.RunJobNow(withExecutionSource(withPipelineExecState(baseCtx, state), events.SourceJob, "job"), currentOrgID(ctx), currentUserID(ctx), jobID); err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{
		"ok":    true,
		"jobId": jobID,
		"note":  "执行记录已写入任务运行历史，结果通知已投递",
	}
}

// aiJobToolSummary 任务结构摘要：只给步骤骨架与各 with 字段的字节数。
// 不回 target / prompt 原文——中文场景下一条 A 股任务的完整定义就 4-7 KB，
// 直接回会被工具结果上限截掉尾部，而截断后的 JSON 无法用来重建 target。
func aiJobToolSummary(j *db.AIJob) map[string]any {
	out := map[string]any{
		"id": j.ID, "name": j.Name, "cron": j.CronExpr,
		"enabled": j.Enabled, "isGlobal": j.IsGlobal,
		"targetType": j.TargetType, "allowWrite": j.AllowWrite, "retry": j.Retry,
		"lastRunAt": j.LastRunAt, "lastStatus": j.LastStatus,
	}
	steps, ok := aiJobTargetSteps(j.Target)
	if !ok {
		// 旧格式/解析失败：退回原文，由工具结果超限降级兜底
		out["target"] = j.Target
		return out
	}
	out["steps"] = steps
	out["note"] = "这里只有步骤骨架；某一步的完整参数（如 prompt 原文）用 jobId + stepId 查询"
	return out
}

// aiJobStepSkeleton 步骤骨架：id/uses/依赖/条件/重试 + with 各字段的字节数。
// 长文本（prompt、context）只给大小，正文由单步读取或局部更新处理。
func aiJobStepSkeleton(st pipeline.Step) map[string]any {
	item := map[string]any{"id": st.ID, "uses": st.Uses}
	if len(st.Needs) > 0 {
		item["needs"] = st.Needs
	}
	if st.When != "" {
		item["when"] = st.When
	}
	if st.Retry > 0 {
		item["retry"] = st.Retry
	}
	if len(st.With) > 0 {
		with := make(map[string]int, len(st.With))
		for k, v := range st.With {
			// 字符串直接给原文字节数（模型关心「prompt 多大」），其余给序列化大小
			if str, ok := v.(string); ok {
				with[k] = len(str)
				continue
			}
			with[k] = len(mustJSON(v))
		}
		item["withBytes"] = with
	}
	return item
}

// aiJobTargetSteps 解析 target 里的 Definition，产出各步骨架。
func aiJobTargetSteps(raw json.RawMessage) ([]map[string]any, bool) {
	var tgt aiJobTarget
	if len(raw) == 0 || json.Unmarshal(raw, &tgt) != nil || tgt.Definition == nil {
		return nil, false
	}
	steps := make([]map[string]any, 0, len(tgt.Definition.Steps))
	for _, st := range tgt.Definition.Steps {
		steps = append(steps, aiJobStepSkeleton(st))
	}
	return steps, true
}

// aiJobToolStep 单步完整定义（含 prompt 原文）。整条 Definition 会超限，
// 单步通常装得下（实测最长的 llm 步 prompt 2.9 KB）；单步自身仍超时降级成骨架，
// 而不是让通用超限兜底把整个结构换成一串截断原文。
func aiJobToolStep(j *db.AIJob, stepID string) (map[string]any, error) {
	var tgt aiJobTarget
	if len(j.Target) == 0 || json.Unmarshal(j.Target, &tgt) != nil || tgt.Definition == nil {
		return nil, fmt.Errorf("job %d has no pipeline definition", j.ID)
	}
	ids := make([]string, 0, len(tgt.Definition.Steps))
	for _, st := range tgt.Definition.Steps {
		ids = append(ids, st.ID)
		if st.ID != stepID {
			continue
		}
		// 转成 map 再回：与 JSON 形态一致（omitempty 生效），也便于上层按字段取
		var step map[string]any
		if err := json.Unmarshal(mustJSON(st), &step); err != nil {
			return nil, fmt.Errorf("serialize step %q: %w", stepID, err)
		}
		out := map[string]any{
			"job":  map[string]any{"id": j.ID, "name": j.Name, "cron": j.CronExpr, "enabled": j.Enabled},
			"step": step,
		}
		if b := mustJSON(out); len(b) > aiToolMaxResult {
			out["step"] = aiJobStepSkeleton(st)
			out["truncated"] = true
			out["bytes"] = len(b)
			out["note"] = "该步定义超过工具结果上限，只给骨架与字段字节数；不必读全，" +
				"改 prompt 用 update_job 的 stepId 直接改这一步"
		}
		return out, nil
	}
	return nil, fmt.Errorf("step %q not found (steps: %s)", stepID, strings.Join(ids, ","))
}

// execListAIJobs 三档读取：全部任务摘要 → 单任务步骤骨架（jobId）
// → 单步完整定义（jobId + stepId）。每档都保证不撞工具结果上限。
func execListAIJobs(s *Server, ctx iris.Context, args map[string]any) any {
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	if id := aiJobIDFromArgs(args["jobId"]); id > 0 {
		job, err := s.db.GetAIJobAny(aiToolRunCtx(ctx), id)
		if err != nil {
			return map[string]any{"error": "load job failed"}
		}
		// GetAIJobAny 不校验归属：全局任务同 org 内可读，私有任务仅归属人
		if job == nil || job.OrgID != orgID || (!job.IsGlobal && int64(job.UserID) != userID) {
			return map[string]any{"error": fmt.Sprintf("job %d not found", id)}
		}
		if stepID, _ := args["stepId"].(string); strings.TrimSpace(stepID) != "" {
			detail, serr := aiJobToolStep(&job.AIJob, strings.TrimSpace(stepID))
			if serr != nil {
				return map[string]any{"error": serr.Error()}
			}
			return detail
		}
		return map[string]any{"job": aiJobToolSummary(&job.AIJob)}
	}
	jobs, err := s.db.ListAIJobs(aiToolRunCtx(ctx), orgID, userID)
	if err != nil {
		return map[string]any{"error": "list ai jobs failed"}
	}
	items := make([]map[string]any, 0, len(jobs))
	for _, j := range jobs {
		items = append(items, map[string]any{
			"id": j.ID, "name": j.Name, "cron": j.CronExpr,
			"enabled": j.Enabled, "isGlobal": j.IsGlobal,
			"targetType": j.TargetType, "retry": j.Retry,
			"lastRunAt": j.LastRunAt, "lastStatus": j.LastStatus,
		})
	}
	return map[string]any{
		"jobs": items,
		"note": "摘要不含 pipeline 定义；某条任务的步骤骨架用 jobId 查询，单步完整参数再加 stepId",
	}
}

// ============================================================
// 事件总线工具执行器
// ============================================================

// aiJobArgsToBody 模型参数 → aiJobBody（校验统一在 saveAIJob 内做）
func aiJobArgsToBody(args map[string]any) *aiJobBody {
	b := &aiJobBody{}
	b.Name, _ = args["name"].(string)
	b.CronExpr, _ = args["cronExpr"].(string)
	b.Prompt, _ = args["prompt"].(string)
	if v, ok := args["enabled"].(bool); ok {
		b.Enabled = &v
	}
	if v, ok := args["retry"].(float64); ok {
		b.Retry = int(v)
	}
	if v, ok := args["target"].(map[string]any); ok {
		if raw, err := json.Marshal(v); err == nil {
			b.Target = raw
		}
	}
	if v, ok := args["allowWrite"].([]any); ok {
		for _, item := range v {
			if s, ok := item.(string); ok {
				b.AllowWrite = append(b.AllowWrite, s)
			}
		}
	}
	if v, ok := args["context"].(map[string]any); ok {
		if raw, err := json.Marshal(v); err == nil {
			b.Context = raw
		}
	}
	if v, ok := args["notify"].(map[string]any); ok {
		if raw, err := json.Marshal(v); err == nil {
			b.Notify = raw
		}
	}
	return b
}

// execCreateAIJob 创建定时任务（写类，审批后执行）
func execCreateAIJob(s *Server, ctx iris.Context, args map[string]any) any {
	b := aiJobArgsToBody(args)
	id, warnings, err := s.saveAIJob(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), b, 0, nil)
	if err != nil {
		return map[string]any{"error": aiJobSaveErrMsg(err)}
	}
	slog.Info("ai tool create ai job", "user", currentUserID(ctx), "job", b.Name, "cron", b.CronExpr,
		"warnings", len(warnings))
	out := map[string]any{"ok": true, "jobId": id, "name": b.Name, "cron": b.CronExpr, "note": "下一分钟生效"}
	if len(warnings) > 0 {
		out["warnings"] = warnings
		out["hint"] = "任务已保存，但上面几条值得修：可再调 update_job 调整定义后重试"
	}
	return out
}

// execUpdateAIJob 更新定时任务（写类，审批后执行）：先读现有合并，全局任务不可改
func execUpdateAIJob(s *Server, ctx iris.Context, args map[string]any) any {
	jobID, _ := args["jobId"].(float64)
	if jobID <= 0 {
		return map[string]any{"error": "jobId is required"}
	}
	cur, err := s.db.GetAIJob(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), int64(jobID))
	if err != nil {
		return map[string]any{"error": "get ai job failed"}
	}
	if cur == nil {
		return map[string]any{"error": "job not found (系统公共任务不可修改)"}
	}
	// 合并：未提供的字段沿用现值
	merged := &aiJobBody{
		Name: cur.Name, CronExpr: cur.CronExpr, Prompt: cur.Prompt,
		Target: cur.Target, AllowWrite: cur.AllowWrite, Context: cur.Context, Notify: cur.Notify,
	}
	enabled := cur.Enabled
	merged.Enabled = &enabled
	if v, ok := args["name"].(string); ok && strings.TrimSpace(v) != "" {
		merged.Name = v
	}
	if v, ok := args["cronExpr"].(string); ok && strings.TrimSpace(v) != "" {
		merged.CronExpr = v
	}
	if v, ok := args["retry"].(float64); ok {
		merged.Retry = int(v)
	}
	if v, ok := args["prompt"].(string); ok && strings.TrimSpace(v) != "" {
		merged.Prompt = v
		// pipeline 的 prompt 在 Definition 的 llm 步里：只改顶层字段会静默无效。
		// 传了 stepId 就只改那一步（第二步及以后的 llm 步同样可改），不传改第一个 llm 步。
		stepID, _ := args["stepId"].(string)
		var (
			updated json.RawMessage
			perr    error
		)
		if stepID = strings.TrimSpace(stepID); stepID != "" {
			updated, perr = applyPromptToStep(merged.Target, stepID, v)
		} else {
			updated, perr = applyPromptToDefinition(merged.Target, v)
		}
		if perr != nil {
			return map[string]any{"error": perr.Error()}
		}
		if updated != nil {
			merged.Target = updated
		}
		// jobs.prompt 是「第一个 llm 步 prompt」的历史镜像：按改后的 Definition 回填，
		// 避免改第二步时镜像与真实定义漂移
		if p, ok := firstLLMPrompt(merged.Target); ok {
			merged.Prompt = p
		}
	}
	if v, ok := args["enabled"].(bool); ok {
		merged.Enabled = &v
	}
	if v, ok := args["target"].(map[string]any); ok {
		if raw, err := json.Marshal(v); err == nil {
			merged.Target = raw
		}
	}
	if v, ok := args["allowWrite"].([]any); ok {
		list := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				list = append(list, s)
			}
		}
		merged.AllowWrite = list
	}
	if v, ok := args["context"].(map[string]any); ok {
		if raw, err := json.Marshal(v); err == nil {
			merged.Context = raw
		}
	}
	if v, ok := args["notify"].(map[string]any); ok {
		if raw, err := json.Marshal(v); err == nil {
			merged.Notify = raw
		}
	}
	_, warnings, err := s.saveAIJob(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), merged, int64(jobID), nil)
	if err != nil {
		return map[string]any{"error": aiJobSaveErrMsg(err)}
	}
	out := map[string]any{"ok": true, "jobId": int64(jobID), "name": merged.Name, "cron": merged.CronExpr}
	if len(warnings) > 0 {
		out["warnings"] = warnings
		out["hint"] = "任务已保存，但上面几条值得修：可再调 update_job 调整定义"
	}
	return out
}

// execDeleteAIJob 删除定时任务（写类，审批后执行）
func execDeleteAIJob(s *Server, ctx iris.Context, args map[string]any) any {
	jobID, _ := args["jobId"].(float64)
	if jobID <= 0 {
		return map[string]any{"error": "jobId is required"}
	}
	cur, err := s.db.GetAIJob(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), int64(jobID))
	if err != nil {
		return map[string]any{"error": "get ai job failed"}
	}
	if cur == nil {
		return map[string]any{"error": "job not found"}
	}
	if err := s.deleteAIJobTriggers(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), int64(jobID)); err != nil {
		return map[string]any{"error": "delete ai job triggers failed"}
	}
	if err := s.db.DeleteAIJob(aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), int64(jobID)); err != nil {
		return map[string]any{"error": "delete ai job failed"}
	}
	return map[string]any{"ok": true, "deleted": cur.Name}
}

// execListEvents 总线内省（只读）：KnownTopics 注册表 + 实时订阅者数。
// 让 AI 知道总线上"能触发什么、谁在听"。
func execListEvents(s *Server, ctx iris.Context, args map[string]any) any {
	if s.bus == nil {
		return map[string]any{"error": "event bus not available"}
	}
	subs := s.bus.Topics()
	events := make([]map[string]any, 0, len(schedule.KnownTopics))
	for _, kt := range schedule.KnownTopics {
		events = append(events, map[string]any{
			"topic":       kt.Topic,
			"description": kt.Desc,
			"subscribers": subs[kt.Topic],
			"publishable": kt.Topic == schedule.TopicUserNotify, // AI 当前仅可发布用户通知
		})
	}
	return map[string]any{"events": events}
}

// execNotifyUser 用户通知（写类，经审批后执行）：写站内信 + 记 notify.inbox，
// 再以 to=本人 调 sendEmail 发邮件（邮件模板与 notify.email 审计都由 sendEmail 统一负责）。
// 用户未配置邮箱时只发站内信。
func execNotifyUser(s *Server, ctx iris.Context, args map[string]any) any {
	if s.bus == nil {
		return map[string]any{"error": "event bus not available"}
	}
	subject, _ := args["subject"].(string)
	body, _ := args["body"].(string)
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return map[string]any{"error": "subject is required"}
	}
	if len(body) > 32*1024 {
		return map[string]any{"error": "body too large (max 32KB)"}
	}
	if s.db != nil {
		uid, oid := currentUserID(ctx), currentOrgID(ctx)
		if _, ierr := s.insertInboxMessage(context.Background(), db.InboxMessage{
			OrgID: oid, UserID: uid, Source: "notify_user",
			Subject: subject, Body: body, Link: "/todo",
			// 提醒类没有执行结果：状态留空，摘要取正文首段，列表不必再截正文开头
			Summary: inboxSummary(body, nil),
		}); ierr != nil {
			slog.Warn("inbox write failed (notify_user)", "user", uid, "err", ierr)
		}
		_ = s.db.InsertAuditLog(context.Background(), db.AuditLog{
			OrgID: oid, UserID: uid, Action: "notify.inbox", Category: "system",
			TargetType: "user", TargetID: fmt.Sprint(uid),
			TargetLabel: s.db.AuditTargetLabel(context.Background(), "user", fmt.Sprint(uid)),
			Status:      "ok", Channels: "inbox",
			Detail: `{"subject":` + strconv.Quote(subject) + `}`,
		})
	}
	recipient, _, err := s.sendEmail(ctx, subject, body, "", nil, "notify_user")
	if errors.Is(err, errTaskEmailDisabled) {
		return map[string]any{"ok": true, "channels": "inbox", "note": "已写站内信（任务邮件提醒已关闭，跳过邮件）"}
	}
	if errors.Is(err, errNoUserEmail) {
		return map[string]any{"ok": true, "channels": "inbox", "note": "已写站内信（用户未配置邮箱，跳过邮件）"}
	}
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"ok": true, "channels": "inbox,email", "to": recipient, "note": "已写站内信；邮件已入队（SMTP 异步投递）"}
}

// send_email 显式发邮件工具：定时任务默认不发邮件（docs/08），
// 只有在流程里写了 tool/send_email 并把 send_email 列入静态预授权才会走到这里。
// 收件人默认本人邮箱；发往他人需在 allowWrite 里精确列出 email:<地址>（参数级预授权）。
func execSendEmail(s *Server, ctx iris.Context, args map[string]any) any {
	if s.bus == nil {
		return map[string]any{"error": "event bus not available"}
	}
	subject, _ := args["subject"].(string)
	body, _ := args["body"].(string)
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return map[string]any{"error": "subject is required"}
	}
	if len(body) > 64*1024 {
		return map[string]any{"error": "body too large (max 64KB)"}
	}
	to, _ := args["to"].(string)
	recipient, ccSent, err := s.sendEmail(ctx, subject, body, to, emailCCArgs(args["cc"]), "send_email")
	if errors.Is(err, errTaskEmailDisabled) {
		return map[string]any{"ok": true, "skipped": true, "note": "任务邮件提醒已关闭，未发送邮件"}
	}
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	out := map[string]any{"ok": true, "to": recipient, "note": "邮件已入队（SMTP 异步投递）"}
	if len(ccSent) > 0 {
		out["cc"] = ccSent // 回显实际生效的抄送（归一 + 剔除本人/主收件人之后）
	}
	return out
}

// errNoUserEmail 当前用户未配置邮箱且未指定收件人
var errNoUserEmail = errors.New("当前用户未配置邮箱，无法发送邮件")

// errTaskEmailDisabled 当前用户在所属组织未开启「任务邮件提醒」功能开关（task_email）
var errTaskEmailDisabled = errors.New("任务邮件提醒未开启")

// sendEmailMaxCC 单封邮件抄送上限（与任务抄送 tasks.cc 同口径，避免变成群发通道）
const sendEmailMaxCC = 10

// sendEmail 平台唯一发信路径（send_email / notify_user 共用）：
// 收件人与每个抄送地址逐个过参数级预授权 → 发布 user.notify → 记 notify.email 审计。
// to 为空时发往本人邮箱；cc 中的地址必须逐条在 allowWrite 里列出 email:<地址>，
// 任一未授权即整封拒绝（不做"部分发出"，否则调用方以为发全了、实际漏人）。
func (s *Server) sendEmail(ctx iris.Context, subject, body, to string, cc []string, source string) (string, []string, error) {
	if s.db == nil {
		return "", nil, errors.New("database not available")
	}
	uid, oid := currentUserID(ctx), currentOrgID(ctx)
	if !s.userFeatureEnabled(ctx, uid, oid, db.FeatureTaskEmail) {
		return "", nil, errTaskEmailDisabled
	}
	own, err := s.db.GetUserEmail(ctx, uid)
	if err != nil {
		return "", nil, fmt.Errorf("get user email failed: %w", err)
	}
	var allowWrite []string
	if v, ok := ctx.Values().Get("jobAllowWrite").([]string); ok {
		allowWrite = v
	}
	to = strings.TrimSpace(to)
	if own == "" && to == "" {
		return "", nil, errNoUserEmail
	}
	if rerr := emailRecipientAllowed(to, own, allowWrite); rerr != nil {
		return "", nil, rerr
	}
	recipient := own
	if to != "" {
		recipient = to
	}
	ccAddrs, cerr := normalizeEmailCC(cc, recipient, own, allowWrite)
	if cerr != nil {
		return "", nil, cerr
	}
	// 发布事件用独立 ctx：订阅者各自 goroutine 异步执行，请求 ctx 在工具返回后即被取消。
	s.bus.Publish(context.Background(), schedule.Event{
		Topic: schedule.TopicUserNotify,
		Payload: schedule.UserNotifyEvent{
			UserID: uid, OrgID: oid, Subject: subject, Body: body, To: recipient, CC: ccAddrs,
			UserName: currentUserName(ctx), Source: "tool." + source,
		},
	})
	detail, _ := json.Marshal(map[string]any{
		"subject": subject, "to": recipient, "cc": ccAddrs, "source": source,
	})
	_ = s.db.InsertAuditLog(context.Background(), db.AuditLog{
		OrgID: oid, UserID: uid, Action: "notify.email", Category: "system",
		TargetType: "user", TargetID: fmt.Sprint(uid),
		TargetLabel: s.db.AuditTargetLabel(context.Background(), "user", fmt.Sprint(uid)),
		Status:      "ok", Channels: "email",
		Detail: string(detail),
	})
	slog.Info("ai tool send email", "source", source, "user", uid, "to", recipient,
		"cc", len(ccAddrs), "subject", subject)
	return recipient, ccAddrs, nil
}

// normalizeEmailCC 归一抄送列表：去空、去重（大小写不敏感）、剔除主收件人与本人，
// 再逐个过 email:<地址> 预授权；超过上限或任一未授权返回错误。
func normalizeEmailCC(cc []string, recipient, own string, allowWrite []string) ([]string, error) {
	seen := make(map[string]bool, len(cc))
	out := make([]string, 0, len(cc))
	for _, raw := range cc {
		addr := strings.TrimSpace(raw)
		if addr == "" {
			continue
		}
		lower := strings.ToLower(addr)
		if lower == strings.ToLower(recipient) || (own != "" && lower == strings.ToLower(own)) {
			continue // 主收件人/本人已在 To（或本来就是发给本人），不重复抄送
		}
		if seen[lower] {
			continue
		}
		if rerr := emailRecipientAllowed(addr, own, allowWrite); rerr != nil {
			return nil, fmt.Errorf("cc recipient not allowed: %w", rerr)
		}
		seen[lower] = true
		out = append(out, addr)
	}
	if len(out) > sendEmailMaxCC {
		return nil, fmt.Errorf("too many cc recipients (max %d)", sendEmailMaxCC)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// emailCCArgs 解析工具入参 cc：JSON 数组优先，同时接受逗号/分号分隔字符串
// （库里已有的编排定义是字符串写法，不必为了一个参数改写任务）。
func emailCCArgs(v any) []string {
	switch val := v.(type) {
	case nil:
		return nil
	case []string:
		return val
	case []any:
		out := make([]string, 0, len(val))
		for _, item := range val {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case string:
		s := strings.TrimSpace(val)
		// 插值后的 cc 可能是一段 JSON 数组文本（{{ steps.route.cc }} → ["a@x","b@y"]），
		// 先按 JSON 解析，失败再退回分隔符切分
		if strings.HasPrefix(s, "[") {
			var list []string
			if err := json.Unmarshal([]byte(s), &list); err == nil {
				return list
			}
		}
		return strings.FieldsFunc(val, func(r rune) bool {
			return r == ',' || r == ';' || r == '，' || r == '；' || r == '\n'
		})
	}
	return nil
}

// emailRecipientAllowed 参数级收件人预授权：空地址或本人邮箱直接放行；
// 其他地址必须在 allowWrite 中精确列出 email:<地址>（大小写不敏感）。
func emailRecipientAllowed(to, own string, allowWrite []string) error {
	to = strings.TrimSpace(to)
	if to == "" || strings.EqualFold(to, own) {
		return nil
	}
	if !strings.Contains(to, "@") {
		return fmt.Errorf("invalid email address %q", to)
	}
	for _, w := range allowWrite {
		w = strings.TrimSpace(w)
		const prefix = "email:"
		if len(w) > len(prefix) && strings.EqualFold(w[:len(prefix)], prefix) &&
			strings.EqualFold(strings.TrimSpace(w[len(prefix):]), to) {
			return nil
		}
	}
	return fmt.Errorf("recipient %q not allowed: add email:%s to allowWrite", to, to)
}

// 索引重建工具：reindex_status 只读；reindex_files 为写类，经审批后才到达这里。
// 两者共用 startReindex / ProgressOf，与 POST /api/ai/reindex 语义一致。
func execReindexStatus(s *Server, ctx iris.Context, args map[string]any) any {
	if s.rag == nil {
		return map[string]any{"error": "RAG（ai.embedding）未配置，没有重建进度"}
	}
	p := s.rag.ProgressOf(currentOrgID(ctx), currentUserID(ctx))
	if p == nil {
		return map[string]any{"running": false, "note": "尚未触发过全量重建（reindex_files）"}
	}
	return p
}

func execReindexFiles(s *Server, ctx iris.Context, args map[string]any) any {
	switch s.startReindex(ctx) {
	case reindexUnavailable:
		return map[string]any{"error": "RAG（ai.embedding）未配置，无法重建索引"}
	case reindexAlreadyRunning:
		return map[string]any{"error": "全量重建已在进行中，请用 reindex_status 查询进度"}
	default:
		return map[string]any{
			"started": true,
			"note":    "重建在后台异步执行，请用 reindex_status 查询进度",
		}
	}
}

// ============================================================
// 写类工具执行器（均需用户审批后才到达这里）
// ============================================================

// aiWriteFileMaxBytes write_file 单次写入内容上限
const aiWriteFileMaxBytes = 256 * 1024

// execWriteFile 写文件：目标路径拆父目录 + 文件名（目标可不存在，
// 不能直接 resolveUserPathSafe——EvalSymlinks 要求路径存在），
// 父目录缺失时逐级创建（ensureUserDir 沙箱内校验），已有同名文件则覆盖。
func execWriteFile(s *Server, ctx iris.Context, args map[string]any) any {
	path, _ := args["path"].(string)
	content, _ := args["content"].(string)
	result, err := s.fsWriteUnder(s.userRoot(ctx), path, content, aiWriteFileMaxBytes)
	if err != nil {
		// 保持既有错误文案：模型靠这些字判断该改路径还是改大小
		msg := err.Error()
		switch msg {
		case "path is required":
			return map[string]any{"error": "path is required"}
		case "invalid file name":
			return map[string]any{"error": "invalid file name"}
		case "invalid path":
			return map[string]any{"error": "invalid path"}
		}
		return map[string]any{"error": msg}
	}
	// RAG 索引钩子：AI 写入的文件同样进语义索引
	if s.rag != nil {
		s.rag.HandleWrite(currentOrgID(ctx), currentUserID(ctx),
			filepath.Join(s.userRoot(ctx), strings.TrimPrefix(result.Path, "/")), result.Path)
	}
	// S3 元数据影子索引：记录 artifact（失败不影响写入结果）
	s.workspaceRecordToolWrite(ctx, result.Path)
	return map[string]any{
		"ok":          true,
		"path":        result.Path,
		"overwritten": result.Overwritten,
		"bytes":       result.Bytes,
	}
}

// execUpdateTask 改任务：先读现有任务（校验归属 + 保留未提供字段——
// db.UpdateTask 是全字段覆盖写，不能只带改动字段直接写），
// 再合并模型提供的字段后写回。
func execUpdateTask(s *Server, ctx iris.Context, args map[string]any) any {
	taskID, _ := args["taskId"].(string)
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return map[string]any{"error": "taskId is required"}
	}
	rctx := aiToolRunCtx(ctx)
	orgID, userID := currentOrgID(ctx), currentUserID(ctx)
	tasks, err := s.db.GetTasks(rctx, orgID, userID)
	if err != nil {
		return map[string]any{"error": "get tasks failed"}
	}
	var cur *db.TaskItem
	for i := range tasks {
		if string(tasks[i].ID) == taskID {
			cur = &tasks[i]
			break
		}
	}
	if cur == nil {
		return map[string]any{"error": "task not found: " + taskID}
	}

	// 逐字段合并（仅采用合法取值，非法值返回错误让模型纠正）
	if v, ok := args["title"].(string); ok && strings.TrimSpace(v) != "" {
		cur.Title = strings.TrimSpace(v)
	}
	if v, ok := args["content"].(string); ok {
		cur.Content = v
	}
	if v, ok := args["status"].(string); ok {
		switch v {
		case "todo", "progress", "done":
			cur.Status = v
			if v == "done" {
				cur.Progress = 100
			}
		default:
			return map[string]any{"error": "status must be todo|progress|done"}
		}
	}
	if v, ok := args["priority"].(string); ok {
		switch v {
		case "high", "medium", "low":
			cur.Priority = v
		default:
			return map[string]any{"error": "priority must be high|medium|low"}
		}
	}
	if v, ok := args["scheduled"].(string); ok {
		if v != "" {
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return map[string]any{"error": "scheduled must be YYYY-MM-DD"}
			}
		}
		cur.Scheduled = v
	}
	if v, ok := args["due"].(string); ok {
		if v != "" {
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return map[string]any{"error": "due must be YYYY-MM-DD"}
			}
		}
		cur.Due = v
	}
	if v, ok := args["dueTime"].(string); ok {
		if !validHHMM(v) {
			return map[string]any{"error": "dueTime must be HH:mm"}
		}
		cur.DueTime = v
	}
	if v, ok := args["scheduledTime"].(string); ok {
		if !validHHMM(v) {
			return map[string]any{"error": "scheduledTime must be HH:mm"}
		}
		cur.ScheduledTime = v
	}
	if v, ok := args["progress"].(float64); ok { // JSON number 解析为 float64
		p := int(v)
		if p < 0 || p > 100 {
			return map[string]any{"error": "progress must be 0-100"}
		}
		cur.Progress = p
	}
	repeatGiven := false
	leadMax := 0
	if v, ok := args["repeat"]; ok {
		if v == nil { // 显式 null = 取消重复
			cur.Repeat = nil
		} else {
			r, ld, err := repeatRuleFromArgs(v)
			if err != nil {
				return map[string]any{"error": err.Error()}
			}
			cur.Repeat = r
			repeatGiven = true
			leadMax = ld.maxDays
			// 给了 leadDays 就整体覆盖提前档位，避免旧的多档提醒残留
			if ld.give {
				cur.Reminders = ld.reminders
			}
		}
	}
	// 抄送：显式传了就覆盖（[] = 清空），不传保留原值；与 HTTP 同一套归一/校验
	if ccIDs, ccGiven, err := taskCCFromArgs(args); err != nil {
		return map[string]any{"error": err.Error()}
	} else if ccGiven {
		ccIDs = normalizeCCIDs(ccIDs, userID)
		if err := s.validateTaskCC(rctx, orgID, userID, ccIDs); err != nil {
			return map[string]any{"error": err.Error()}
		}
		cur.CC = ccIDs
	}
	// 与前端 normalizeSpanRepeatTask 一致：跨天重复任务只留频率，
	// 提前量档位与结束条件一律清掉，避免「看不见的提醒」继续生效（改 due 变跨天的路径也会走到）。
	spanRepeat := cur.Repeat != nil && cur.Due > cur.Scheduled
	if spanRepeat {
		cur.Reminders = nil
		cur.Repeat = &db.RepeatRule{Freq: cur.Repeat.Freq, Interval: cur.Repeat.Interval}
	}
	if !spanRepeat {
		if err := validateRepeatLead(cur.Repeat, leadMax); err != nil {
			return map[string]any{"error": err.Error()}
		}
	}

	rev, err := s.db.UpdateTask(rctx, orgID, userID, *cur)
	if err != nil {
		return map[string]any{"error": "update task failed"}
	}
	out := map[string]any{
		"ok": true, "taskId": taskID, "title": cur.Title,
		"status": cur.Status, "priority": cur.Priority,
		"due": cur.Due, "progress": cur.Progress, "revision": rev,
	}
	if len(cur.CC) > 0 {
		out["cc"] = cur.CC
	}
	if cur.Repeat != nil {
		out["repeat"] = cur.Repeat
		if len(cur.Reminders) > 0 {
			out["reminders"] = cur.Reminders
			out["repeatLead"] = repeatLeadLabel(cur.Repeat.LeadDays, cur.Reminders)
		}
		label, hint := repeatOutcome(*cur)
		out["repeatEnd"] = label
		if hint != "" {
			out["repeatHint"] = hint
		}
		if repeatGiven && spanRepeat {
			out["repeatNormalized"] = "跨天重复任务只保留 freq/interval（持续期内按频率提醒），提前量与结束条件已忽略"
		}
	}
	return out
}

// execDeleteTask 删除任务：与 HTTP DELETE /api/tasks/{id}?scope= 共用 db 逻辑。
// 工具侧不传 baseRevision（AI 场景没有前端版本号），删除不可恢复，
// 审批由注册表的 NeedApproval 负责。
func execDeleteTask(s *Server, ctx iris.Context, args map[string]any) any {
	taskID, _ := args["taskId"].(string)
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return map[string]any{"error": "taskId is required"}
	}
	scope, _ := args["scope"].(string)
	scope = strings.TrimSpace(scope)
	if scope == "" {
		scope = "one"
	}
	deleted, promoted, _, err := s.db.DeleteTaskScoped(
		aiToolRunCtx(ctx), currentOrgID(ctx), currentUserID(ctx), taskID, scope)
	if errors.Is(err, db.ErrTaskNotFound) {
		return map[string]any{"error": "task not found"}
	}
	if errors.Is(err, db.ErrInvalidDeleteScope) {
		return map[string]any{"error": "scope must be one|after|series"}
	}
	if err != nil {
		return map[string]any{"error": "delete task failed"}
	}
	out := map[string]any{"ok": true, "deleted": deleted, "scope": scope}
	if promoted != "" {
		out["promotedRootId"] = promoted
		out["note"] = "系列首条已删除，计划日最早的实例已提升为新首条"
	}
	return out
}

// Package procdata 过程数据的落盘约定。
//
// 平台自己产生的过程数据（编排步骤明细、任务快照、会话镜像、技能包）统一放在
// 用户根下的 /workbench/{jobs,pipelines,sessions,skills}，编排运行明细外置在
// /runs/_pipeline/<runId>/。这些目录**不隐藏**——用户在文件树里看得见、能自己清理，
// 也不需要引入 indexable:false 之类的开关。
//
// 它们不进语义索引：RAG（写入钩子 + 全量重建）与 query_activity(files) 都跳过
// 载荷子树，只保留 memory.md——它是「这次运行留下了什么」的人工可读入口。
// 需要被 search_files 检索的成品请显式落 .md（如 /notes/<场景>/<date>/xxx.md），
// 并用 reindex_files / reindex_status 观测。
//
// 系统元数据（/.agent/ 会话镜像与记忆）仍按「点开头的文件/目录一律隐藏」处理，
// 不在这套载荷规则里单独开洞。
package procdata

import (
	"path"
	"strings"
)

const (
	// Root 过程数据根目录（用户根下）
	Root = "/workbench"
	// Jobs 定时任务的过程快照
	Jobs = Root + "/jobs"
	// Pipelines 编排运行的过程数据（每次运行一个目录）
	Pipelines = Root + "/pipelines"
	// Sessions 会话镜像
	Sessions = Root + "/sessions"
	// Skills 技能包展开目录
	Skills = Root + "/skills"
	// RunDetails 编排运行明细外置目录（steps.json 等）
	RunDetails = "/runs/_pipeline"
	// MemoryFile 载荷子树里唯一进索引的文件
	MemoryFile = "memory.md"
)

// payloadPrefixes 载荷子树前缀（带尾斜杠，按目录边界匹配）
var payloadPrefixes = []string{
	Jobs + "/", Pipelines + "/", Sessions + "/", Skills + "/", RunDetails + "/",
}

// Normalize 归一相对路径：反斜杠转斜杠、补前导斜杠（与 rag.normRel 同口径）
func Normalize(rel string) string {
	p := strings.ReplaceAll(rel, "\\", "/")
	if p != "" && !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return p
}

// InPayload 判断相对路径是否落在载荷子树里
func InPayload(rel string) bool {
	p := Normalize(rel)
	for _, prefix := range payloadPrefixes {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

// IndexableRel 该相对路径是否进语义索引：载荷子树只留 memory.md，其余（步骤 JSON、
// 日志、快照、技能包）都不进；载荷子树之外保持原有扩展名白名单规则。
func IndexableRel(rel string) bool {
	if !InPayload(rel) {
		return true
	}
	return strings.EqualFold(path.Base(Normalize(rel)), MemoryFile)
}

// RunRoots 运行目录所在的两个根（相对用户根），保留策略按它们清理
func RunRoots() []string {
	return []string{Pipelines, RunDetails}
}

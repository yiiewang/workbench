package server

// 定时任务定义的保存期检查：只产出 warning，不阻断保存。
//
// 这类问题在结构上完全合法、运行也返回 ok，只有回看邮件或输出才能发现：
//   - 同一封邮件拆成多个 tool/send_email 步骤（收件人各收一封、互相看不到）
//   - llm 步 prompt 里留着执行期不会展开的 {{占位符}}（原样交给模型）
//
// 阻断式的错误仍在 validateAIJobTarget / validateAIJobDefinition 里；
// 这里只负责把"看起来对"的定义在落库前指出来。

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/yiiewang/workbench/internal/pipeline"
)

// promptPlaceholderRE prompt 里的 {{...}}（不跨大括号，容忍两侧空白）
var promptPlaceholderRE = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

// expandablePlaceholder 执行期确实会被替换的占位符：
//   - {{params.*}}：任务 target 的 params（expandJobParams）
//   - {{run.*}}：运行期变量（date / datetime 等）
//   - {{steps.<id>.output}}：编排内的步骤引用
func expandablePlaceholder(name string) bool {
	return strings.HasPrefix(name, "params.") ||
		strings.HasPrefix(name, "run.") ||
		strings.HasPrefix(name, "steps.")
}

// definitionWarnings 汇总一个 Definition 的保存期提示（纯函数，便于单测）
func definitionWarnings(def pipeline.Definition) []string {
	out := append([]string{}, duplicateSendEmailWarnings(def)...)
	out = append(out, promptPlaceholderWarnings(def)...)
	return out
}

// sendEmailStep tool/send_email 步骤的投递要素
type sendEmailStep struct {
	id      string
	subject string
	body    string
	to      string
}

// duplicateSendEmailWarnings 多个 send_email 步骤发送同一封邮件（只差 to）：
// 这是一封群发邮件的错误拆法——应合并为一步并用 cc。
func duplicateSendEmailWarnings(def pipeline.Definition) []string {
	groups := map[string][]sendEmailStep{}
	var order []string
	for _, step := range def.Steps {
		if step.Uses != "tool/send_email" {
			continue
		}
		item := sendEmailStep{
			id:      step.ID,
			subject: strings.TrimSpace(fmt.Sprint(step.With["subject"])),
			body:    strings.TrimSpace(fmt.Sprint(step.With["body"])),
			to:      strings.TrimSpace(fmt.Sprint(step.With["to"])),
		}
		key := item.subject + "\x00" + item.body
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], item)
	}
	var out []string
	for _, key := range order {
		group := groups[key]
		if len(group) < 2 {
			continue
		}
		// 只有 to 不同才算"同一封邮件群发"；subject/body 不同属各自独立的内容
		tos := map[string]bool{}
		ids := make([]string, 0, len(group))
		for _, item := range group {
			tos[item.to] = true
			ids = append(ids, item.id)
		}
		if len(tos) < 2 {
			continue
		}
		out = append(out, fmt.Sprintf(
			"步骤 %s 发送的是同一封邮件（subject/body 相同、to 不同）：建议合并为一步并用 cc 一次投递；现在是 %d 封独立邮件、%d 条 mail_logs，收件人互相看不到抄送名单",
			strings.Join(ids, "/"), len(group), len(group)))
	}
	return out
}

// promptPlaceholderWarnings llm 步 prompt 里含无法展开的占位符：
// 执行时这些 {{...}} 会原样进入 prompt，模型可能忽略或自行编造。
func promptPlaceholderWarnings(def pipeline.Definition) []string {
	var out []string
	for _, step := range def.Steps {
		if step.Uses != "llm" {
			continue
		}
		prompt, _ := step.With["prompt"].(string)
		if strings.TrimSpace(prompt) == "" {
			continue
		}
		seen := map[string]bool{}
		var names []string
		for _, m := range promptPlaceholderRE.FindAllStringSubmatch(prompt, -1) {
			name := strings.TrimSpace(m[1])
			if name == "" || expandablePlaceholder(name) || seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, "{{"+name+"}}")
		}
		if len(names) == 0 {
			continue
		}
		sort.Strings(names) // 稳定输出，便于断言与阅读
		shown := names
		if len(shown) > 5 {
			shown = append(shown[:5:5], "…")
		}
		out = append(out, fmt.Sprintf(
			"步骤 %s 的 prompt 含 %d 个执行期不会展开的占位符（%s）：会原样交给模型，可能被忽略或自行编造；要喂数据请写进 prompt 正文，或用 {{ params.* }} / {{ steps.*.output }}",
			step.ID, len(names), strings.Join(shown, "、")))
	}
	return out
}

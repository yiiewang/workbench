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

// definitionWarnings 汇总一个 Definition 的保存期提示（纯函数，便于单测）。
// 调用方需保证 def.AllowWrite 是任务级授权清单（cc 预授权提示按它比对）。
func definitionWarnings(def pipeline.Definition) []string {
	out := append([]string{}, duplicateSendEmailWarnings(def)...)
	out = append(out, promptPlaceholderWarnings(def)...)
	out = append(out, ifRefWarnings(def)...)
	out = append(out, ccAllowWriteWarnings(def)...)
	out = append(out, pathEscapeWarnings(def)...)
	return out
}

// ifRefWarnings 步骤级 if 引用了未来 / 不存在 / 自身的步骤：
// Validate 会拒绝这类定义，但 AI 工具保存路径不跑预检（避免包初始化环），
// 模型只能靠这条提示自己改回来。
func ifRefWarnings(def pipeline.Definition) []string {
	ids := make(map[string]bool, len(def.Steps))
	for _, s := range def.Steps {
		ids[s.ID] = true
	}
	var out []string
	for _, step := range def.Steps {
		if strings.TrimSpace(step.If) == "" {
			continue
		}
		id, ok := pipeline.StepRefID(step.If)
		if !ok {
			continue // 语法问题由 Validate 报，这里只提示引用边界
		}
		switch {
		case id == step.ID:
			out = append(out, fmt.Sprintf(
				"步骤 %s 的 if 引用了自己：运行时会拒绝该定义，改成引用上游步骤的产出", step.ID))
		case !ids[id]:
			out = append(out, fmt.Sprintf(
				"步骤 %s 的 if 引用了不存在的步骤 %s：运行时会拒绝该定义，改成已存在的上游步骤 id", step.ID, id))
		case !def.NeedsClosure(step.ID)[id]:
			out = append(out, fmt.Sprintf(
				"步骤 %s 的 if 引用了未来步骤 %s（不在它的 needs 上游）：运行时会拒绝该定义，把 %s 加进 needs 或改引用已完成步骤",
				step.ID, id, id))
		}
	}
	return out
}

// ccAllowWriteWarnings send_email 的 cc 预授权提示：
// 静态地址逐个比对 allowWrite 的 email:<地址>；插值写法无法静态判定，只提示运行期规则。
func ccAllowWriteWarnings(def pipeline.Definition) []string {
	allowed := make(map[string]bool, len(def.AllowWrite))
	for _, w := range def.AllowWrite {
		w = strings.TrimSpace(w)
		if len(w) > len("email:") && strings.EqualFold(w[:len("email:")], "email:") {
			allowed[strings.ToLower(strings.TrimSpace(w[len("email:"):]))] = true
		}
	}
	var out []string
	for _, step := range def.Steps {
		if step.Uses != "tool/send_email" {
			continue
		}
		raw, ok := step.With["cc"]
		if !ok || raw == nil {
			continue
		}
		addrs := emailCCArgs(raw)
		if containsDynamicAddr(addrs) {
			out = append(out, fmt.Sprintf(
				"步骤 %s 的 cc 使用插值：运行期只投递 allowWrite 里 email:<地址> 的子集，任一地址未预授权该步会失败（不会静默丢弃），请把可能出现的地址都列进预授权",
				step.ID))
			continue
		}
		var missing []string
		for _, addr := range addrs {
			addr = strings.TrimSpace(addr)
			if addr == "" || allowed[strings.ToLower(addr)] {
				continue
			}
			missing = append(missing, addr)
		}
		if len(missing) > 0 {
			out = append(out, fmt.Sprintf(
				"步骤 %s 的 cc 有 %d 个地址不在 allowWrite 预授权里（%s）：运行期该步会失败，请补 email:<地址> 或去掉这些收件人",
				step.ID, len(missing), strings.Join(missing, "、")))
		}
	}
	return out
}

// containsDynamicAddr cc 列表里是否有运行期才确定的地址（插值占位符）
func containsDynamicAddr(addrs []string) bool {
	for _, a := range addrs {
		if strings.Contains(a, "{{") {
			return true
		}
	}
	return false
}

// pathEscapeWarnings 文件步骤的 path 含 `..` / `://` / 空白字符：执行期沙箱会直接拒绝。
// 先把 {{ ... }} 占位符剥掉再判断——占位符里面的空格是语法，不是路径内容。
func pathEscapeWarnings(def pipeline.Definition) []string {
	var out []string
	for _, step := range def.Steps {
		kind, name, ok := pipeline.ParseUses(step.Uses)
		if !ok || kind != "tool" || !pipelineFileTools[name] {
			continue
		}
		p, _ := step.With["path"].(string)
		if p == "" {
			continue
		}
		literal := promptPlaceholderRE.ReplaceAllString(p, "")
		if strings.Contains(literal, "..") || strings.Contains(literal, "://") || strings.ContainsAny(literal, " \t\r\n") {
			out = append(out, fmt.Sprintf(
				"步骤 %s 的 path %q 含 \"..\"、\"://\" 或空白字符：执行期路径沙箱会直接拒绝，该步必然失败",
				step.ID, p))
		}
	}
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

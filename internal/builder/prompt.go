package builder

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/yiiewang/workbench/internal/business"
)

const (
	maxRepairReplyBytes = 8 * 1024
	maxAttemptErrBytes  = 512
)

const exampleDefinition = `{"name":"expense_claim","fields":[{"name":"amount","type":"number","required":true,"min":0,"max":1000},{"name":"note","type":"string","maxLength":80},{"name":"approved","type":"boolean"}],"rules":[{"id":"amount_required","kind":"required","field":"amount"},{"id":"amount_range","kind":"range","field":"amount"},{"id":"note_len","kind":"max_length","field":"note"}],"lifecycle":{"initial":"draft","states":["draft","submitted","paid"],"transitions":[{"from":"draft","action":"submit","to":"submitted"},{"from":"submitted","action":"pay","to":"paid","guardField":"approved","guardValue":true}]}}`

const systemPrompt = `你是业务对象定义生成器。根据用户需求输出一个 JSON 对象，描述业务实体的字段、规则与生命周期。

输出要求：
1. 只输出一个 JSON 对象，不要 Markdown、代码围栏或任何解释文字。
2. 顶层键只能是 name、fields、rules、lifecycle，不得出现其他键（如 script、expr、code、template 等一律禁止）。
3. 所有标识符（name、字段名、规则 id、状态、动作）必须匹配 ^[a-z][a-z0-9_-]{0,63}$，且不重复。
4. fields[] 每项键只能是 name、type、required、enum、maxLength、min、max：
   - type 只能是 string、number、boolean、datetime、enum；
   - string 只可带 maxLength（>0）；number 只可带 min/max（min<=max）；enum 必须带非空且不重复的 enum 数组；boolean、datetime 不带任何选项。
5. rules[] 每项键只能是 id、kind、field，kind 只能是：
   - required：对应字段必须 required=true；
   - range：对应字段必须是 number 且同时有 min 与 max；
   - enum：对应字段必须是 enum 类型；
   - max_length：对应字段必须是 string 且 maxLength>0。
   同一字段同一 kind 只能出现一次。
6. lifecycle 键只能是 initial、states、transitions：states 非空，initial 必须在 states 中；transitions[] 每项键只能是 from、action、to、guardField、guardValue，from/to 必须在 states 中，同一 (from, action) 唯一；guardField 若出现必须是已定义字段，guardValue 类型须与该字段类型一致。

合法示例：
` + exampleDefinition

// SystemPrompt 返回固定的封闭词汇说明；不包含任何用户输入。
func SystemPrompt() string { return systemPrompt }

// UserPrompt 把不可信的用户需求放入分隔块。
func UserPrompt(requirement string) string {
	return "请为以下需求生成业务对象定义 JSON。\n\n需求：\n<<<\n" + requirement + "\n>>>"
}

// RepairPrompt 携带上次回复（截断）与校验错误，请求模型重新输出完整 JSON。
func RepairPrompt(requirement, previousReply, parseErr string) string {
	return UserPrompt(requirement) +
		"\n\n你上次的输出未通过校验。\n\n上次输出：\n<<<\n" + truncateBytes(previousReply, maxRepairReplyBytes) +
		"\n>>>\n\n校验错误：" + parseErr + "\n\n请修正后重新输出完整的 JSON 对象。"
}

// ExtractJSON 去掉代码围栏与首尾空白，要求结果是一个以 { 开头、} 结尾的文本。
func ExtractJSON(reply string) (string, error) {
	s := strings.TrimSpace(reply)
	if strings.HasPrefix(s, "```") {
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		} else {
			s = ""
		}
		s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "```"))
	}
	if len(s) > MaxReplyBytes {
		return "", business.ErrInputTooLarge
	}
	if !strings.HasPrefix(s, "{") || !strings.HasSuffix(s, "}") {
		return "", fmt.Errorf("%w: reply is not a JSON object", business.ErrInvalidDefinition)
	}
	return s, nil
}

func truncateBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

package pipeline

import (
	"encoding/json"
	"fmt"
	"strings"
)

// transform/map：把 with 求值后的结果当结构化参数字典输出（{pass, cc, subject} 等）。
//
// 只做形态归一，不做判定/分支——「按布尔决定抄送名单」用 condition/eval + 步骤级 if
// 表达，send_email 只管投递。归一规则：
//   - pass：字符串 true/false/1/0 → bool（已是 bool 原样保留）；
//   - cc：[]any / []string → []string；字符串按 JSON 数组优先、否则按逗号/分号/换行切分；
//   - 其余字段（subject / body / …）原样透传。
//
// 跑在 Runner 内置路径上：不调模型、不碰外部能力，可独立单测。
func normalizeTransformOutput(name string, args map[string]any) (map[string]any, error) {
	if name != "map" {
		return nil, fmt.Errorf("unknown transform %q (only transform/map)", name)
	}
	out := make(map[string]any, len(args))
	for k, v := range args {
		out[k] = v
	}
	if v, ok := out["pass"]; ok {
		switch val := v.(type) {
		case bool:
			// 已是布尔
		case string:
			if b, err := parseIfBool(val); err == nil {
				out["pass"] = b
			}
		}
	}
	if v, ok := out["cc"]; ok {
		if list, ok := toStringList(v); ok {
			out["cc"] = list
		}
	}
	return out, nil
}

// toStringList 把 cc 的几种写法归一成 []string
func toStringList(v any) ([]string, bool) {
	switch val := v.(type) {
	case []string:
		return val, true
	case []any:
		out := make([]string, 0, len(val))
		for _, item := range val {
			s, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, strings.TrimSpace(s))
		}
		return out, true
	case string:
		s := strings.TrimSpace(val)
		if strings.HasPrefix(s, "[") {
			var list []string
			if err := json.Unmarshal([]byte(s), &list); err == nil {
				return list, true
			}
		}
		parts := strings.FieldsFunc(s, func(r rune) bool {
			return r == ',' || r == ';' || r == '，' || r == '；' || r == '\n'
		})
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out, true
	}
	return nil, false
}

// compactJSON 日志用的紧凑 JSON（超长截断，避免把整段 prompt 刷进步骤日志）
func compactJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	s := string(b)
	const max = 240
	if len([]rune(s)) <= max {
		return s
	}
	return string([]rune(s)[:max]) + "…"
}

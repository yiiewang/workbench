package server

// 工具能力别名：让任务定义不必写死「这台机器上恰好叫什么」的工具名。
//
//	web_search → 能力 web.search（旧规则：mcp_ 前缀且名称含 search，不区分 Access/NeedApproval）
//	files      → read_file / write_file / search_files / list_dir
//	sandbox    → run_code（沙箱未启用时展开为空，模型看不到这个能力）
//
// 别名只在「解析定义」这一步展开：校验、注入工具表、allowWrite 检查都先展开，
// 因此库里仍然可以存简洁的别名，换 MCP 服务或开关沙箱都不必改任务。

import "strings"

const (
	toolAliasWebSearch = "web_search"
	toolAliasFiles     = "files"
	toolAliasSandbox   = "sandbox"
)

// expandToolAliases 把别名展开成具体工具名；保持原顺序、去重，未知名字原样保留
// （未知名字由 checkToolAllowWrite 报 unknown tool，不在这里静默吞掉）。
func (s *Server) expandToolAliases(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	ordered := s.toolCatalog().Ordered
	exists := make(map[string]bool, len(ordered))
	for i := range ordered {
		exists[ordered[i].Name] = true
	}

	out := make([]string, 0, len(names))
	seen := make(map[string]bool, len(names))
	add := func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}

	for _, name := range names {
		trimmed := strings.TrimSpace(name)
		if spec, ok := toolAliases[trimmed]; ok {
			for _, n := range spec.Names {
				if exists[n] {
					add(n)
				}
			}
			if len(spec.Capabilities) > 0 {
				for i := range ordered {
					tool := ordered[i]
					if strings.HasPrefix(tool.Name, "mcp_") {
						for _, c := range tool.Capabilities {
							if containsString(spec.Capabilities, c) {
								add(tool.Name)
								break
							}
						}
					}
				}
			}
			continue
		}
		add(trimmed)
	}
	return out
}

// allowWriteAllows allowWrite 是否放行某个具体工具（列表里可能是别名）
func (s *Server) allowWriteAllows(allow []string, name string) bool {
	return containsString(s.expandToolAliases(allow), name)
}

// hasToolAlias 判断列表里是否含能力别名（保存时用于给出「本机未启用」的提示）
func hasToolAlias(names []string, alias string) bool {
	for _, n := range names {
		if strings.TrimSpace(n) == alias {
			return true
		}
	}
	return false
}

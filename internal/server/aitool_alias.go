package server

// 工具能力别名：让任务定义不必写死「这台机器上恰好叫什么」的工具名。
//
//	web_search → 所有 mcp_* 且名字里带 search 的工具（Exa / Tavily 都算）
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

// fileToolNames files 别名覆盖的四个文件工具
var fileToolNames = []string{"read_file", "write_file", "search_files", "list_dir"}

// expandToolAliases 把别名展开成具体工具名；保持原顺序、去重，未知名字原样保留
// （未知名字由 checkToolAllowWrite 报 unknown tool，不在这里静默吞掉）。
func (s *Server) expandToolAliases(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	all := s.allTools()
	exists := make(map[string]bool, len(all))
	for i := range all {
		exists[all[i].Name] = true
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
		switch strings.TrimSpace(name) {
		case toolAliasFiles:
			for _, f := range fileToolNames {
				if exists[f] {
					add(f)
				}
			}
		case toolAliasSandbox:
			if exists["run_code"] {
				add("run_code")
			}
		case toolAliasWebSearch:
			for i := range all {
				n := all[i].Name
				if strings.HasPrefix(n, "mcp_") && strings.Contains(n, "search") {
					add(n)
				}
			}
		default:
			add(strings.TrimSpace(name))
		}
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

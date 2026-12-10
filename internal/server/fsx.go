package server

// 用户工作区的文件写入：AI 工具与任务执行共用同一套路径规则。
//
// 为什么要抽出来：`write_file`（模型调用）和 runner（任务落产物）写的是同一个工作区，
// 如果两边各写一套 path 校验，迟早出现「AI 写不进去、runner 能写到沙箱外」的偏差。
//
// 这里只做「能力」：路径归一 → 逐级建目录（每层校验真实路径在根内）→ 写文件。
// 不掺「工具外壳」：审批、工具结果形状、审计语义由调用方各自处理。

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// fsWriteResult 写入结果（两种调用方共用的最小信息）
type fsWriteResult struct {
	Path        string // 相对用户根的干净路径，如 /memory/a.md
	Bytes       int
	Overwritten bool
}

// normalizeUserPath 统一相对路径：补前导斜杠、去尾斜杠
func normalizeUserPath(p string) string {
	p = strings.TrimSpace(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return strings.TrimSuffix(p, "/")
}

// fsWriteUnder 在 root（用户根）下写文件；maxBytes <= 0 表示不限制。
// 父目录不存在会自动逐级创建（每层都校验真实路径仍在根内）。
func (s *Server) fsWriteUnder(root, relPath, content string, maxBytes int) (fsWriteResult, error) {
	var out fsWriteResult
	if root == "" {
		return out, fmt.Errorf("invalid root")
	}
	// 任务可能在用户从未登录过时执行：根目录不存在就先建出来
	if err := os.MkdirAll(root, 0755); err != nil {
		return out, fmt.Errorf("prepare user root failed: %w", err)
	}
	path := normalizeUserPath(relPath)
	if path == "" || path == "/" {
		return out, fmt.Errorf("path is required")
	}
	if maxBytes > 0 && len(content) > maxBytes {
		return out, fmt.Errorf("content too large (max %dKB)", maxBytes/1024)
	}
	idx := strings.LastIndex(path, "/")
	parent, name := path[:idx], path[idx+1:]
	if parent == "" {
		parent = "/"
	}
	if !validEntryName(name) {
		return out, fmt.Errorf("invalid file name")
	}

	parentFs, parentRel, ok := s.ensureDirUnder(root, parent)
	if !ok {
		return out, fmt.Errorf("invalid path")
	}
	dst := filepath.Join(parentFs, name)

	cleanRel := parentRel + "/" + name
	if !strings.HasPrefix(cleanRel, "/") {
		cleanRel = "/" + cleanRel
	}

	if _, err := os.Lstat(dst); err == nil {
		out.Overwritten = true
	}
	if err := os.WriteFile(dst, []byte(content), 0644); err != nil {
		return out, fmt.Errorf("write file failed: %w", err)
	}
	out.Path = cleanRel
	out.Bytes = len(content)
	return out, nil
}

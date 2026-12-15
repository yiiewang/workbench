package server

// 过程数据保留策略：载荷子树里「每次运行一个目录」的两类运行目录
//
//	/workbench/pipelines/<runId>/
//	/runs/_pipeline/<runId>/          （编排运行明细 steps.json 等外置在这里）
//
// 按数量 + 时间双阈值清理：每个用户、每个根保留最近 keepRuns 个，超过 maxAgeDays 的
// 一律删除。启动清一次 + 每天 04:40 一次（与审计保留同一套做法）。
//
// 只动这两类「跑一次产生一个」的目录：/workbench/{jobs,sessions,skills} 是任务级状态，
// 与运行次数无关，不在这里裁。符号链接目录不跟随，避免删到用户根外。

import (
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/yiiewang/workbench/internal/procdata"
)

// processDataRetentionCron 每日清理时间：错开审计保留的 04:30，避免同一分钟扫盘
const processDataRetentionCron = "40 4 * * *"

// processDataMinAge 数量阈值的新近保护：刚写入的运行目录不参与「超量即删」，
// 避免把正在跑的 run 的中间产物在扫描瞬间清掉（时间阈值不受此限制）。
const processDataMinAge = time.Hour

// purgeProcessData 清理所有用户的过程数据运行目录，返回删除的目录数。
func (s *Server) purgeProcessData(keepRuns, maxAgeDays int) int {
	if s.serDirAbs == "" || keepRuns <= 0 || maxAgeDays <= 0 {
		return 0
	}
	cutoff := time.Now().AddDate(0, 0, -maxAgeDays)
	deleted := 0
	for _, userRoot := range s.listUserRoots() {
		for _, relRoot := range procdata.RunRoots() {
			dir := filepath.Join(userRoot, filepath.FromSlash(strings.TrimPrefix(relRoot, "/")))
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue // 尚无该目录：常见情形，不算错误
			}
			type runDir struct {
				path string
				mod  time.Time
			}
			runs := make([]runDir, 0, len(entries))
			for _, e := range entries {
				if !e.IsDir() {
					continue // 目录项类型来自 lstat：符号链接不算目录，天然跳过
				}
				p := filepath.Join(dir, e.Name())
				info, ierr := os.Lstat(p)
				if ierr != nil || info.Mode()&os.ModeSymlink != 0 {
					continue
				}
				runs = append(runs, runDir{path: p, mod: info.ModTime()})
			}
			sort.Slice(runs, func(i, j int) bool { return runs[i].mod.After(runs[j].mod) })
			for i, r := range runs {
				// 前 keepRuns 个且未过期：保留；其余按时间/数量删
				if i < keepRuns && !r.mod.Before(cutoff) {
					continue
				}
				// 新近保护：可能正在跑的 run 目录留到下一轮
				if time.Since(r.mod) < processDataMinAge {
					continue
				}
				if err := os.RemoveAll(r.path); err != nil {
					slog.Warn("process data retention remove failed", "path", r.path, "err", err)
					continue
				}
				deleted++
			}
		}
	}
	if deleted > 0 {
		slog.Info("process data retention purged", "dirs", deleted, "keep", keepRuns, "max_age_days", maxAgeDays)
	}
	return deleted
}

// listUserRoots 枚举 serDirAbs 下所有「组织/用户」根：跳过 _admin 与点开头目录。
func (s *Server) listUserRoots() []string {
	orgs, err := os.ReadDir(s.serDirAbs)
	if err != nil {
		return nil
	}
	var out []string
	for _, org := range orgs {
		if !org.IsDir() || strings.HasPrefix(org.Name(), "_") || strings.HasPrefix(org.Name(), ".") {
			continue
		}
		orgDir := filepath.Join(s.serDirAbs, org.Name())
		users, uerr := os.ReadDir(orgDir)
		if uerr != nil {
			continue
		}
		for _, u := range users {
			if !u.IsDir() || strings.HasPrefix(u.Name(), ".") {
				continue
			}
			out = append(out, filepath.Join(orgDir, u.Name()))
		}
	}
	return out
}

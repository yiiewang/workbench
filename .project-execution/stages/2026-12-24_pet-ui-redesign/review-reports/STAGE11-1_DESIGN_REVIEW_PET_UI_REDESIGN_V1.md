# INDEPENDENT DESIGN REVIEW / 独立设计审查报告（Stage 11.1 桌宠 UI 重设计）

> Deliverable ID：`DEL-037`（V1）
> Stage ID：`stage11-1` / Task ID：`TASK-001`
> 审查日期：2026-12-24
> 审查对象：`DEL-034` 现状调查、`DEL-035` 设计方案、`DEL-036` 测试计划、`DEL-033` 决策记录及 Stage 11.1 Manifest
> 总体结论：**CONDITIONAL PASS（有条件通过；须完成本报告 HIGH/MEDIUM 修订并复核后方可进入用户设计批准与实施授权）**
> 状态声明：**设计尚未获用户批准，实施尚未授权。** 本报告仅完成独立设计审查，不构成用户设计批准、实施授权、验收或 Commit/Push/部署授权。

## 1. 审查元数据与独立性说明

- 执行者：独立 Agent Reviewer（独立 Agent 实例，由父 Agent 独立调用）；与 Maintainer/Designer 为不同 Agent 实例，未参与 `DEL-033`～`DEL-036` 编写。
- 执行方式：独立 Agent 静态只读核对；未运行构建、测试、服务、Vite、Chrome 或数据库；未读取 `.env`、密钥或凭据；除本报告外未写入任何文件。
- 独立性边界：本报告不代表用户批准设计、授权实施、作验收决定，亦不授权 Commit/Push/部署；发现的最终处置由用户决定。
- 审查范围：`DEL-033`（决策记录）、`DEL-034`（现状调查）、`DEL-035`（设计方案）、`DEL-036`（测试计划）、Stage 11.1 Manifest 与阶段索引；只读对照 `frontend/src/components/pet/PetLayer.vue`（HEAD `c21033c` 基线，未修改）、`frontend/src/styles/tokens/*`、`frontend/src/styles/style.css`、`frontend/package.json`、`frontend/scripts/check-ui-tokens.mjs`、`frontend/src/pet2d/components/Pet2D.vue`、`frontend/src/layouts/DefaultLayout.vue`、`frontend/src/components/ai/AiChat.vue`、`frontend/src/components/markdown/MarkdownToc.vue`、`frontend/src/styles/desktop.css`、`frontend/tests/pet/stage9_2*`（仅只读核对，未执行）、Stage 10.1 基线产物与 `BASELINE.md`（只读）。

### 1.1 重要：审查期间发生并发治理迁移（详见 MEDIUM-04）

任务下发时的基线路径为 `.project-execution/stages/stage11/stage11-1/`，但审查执行期间（15:24:21、15:26:29）工作树被并发修改：

1. 15:24:21 发生 `DEC-20261224-009`（`DEL-038`）治理迁移：原全局 `DELIVERABLE_MANIFEST.md` 拆分为阶段 Manifest；Stage 11.1 目录由 `.project-execution/stages/stage11/stage11-1/` 重命名为 `.project-execution/stages/2026-12-24_pet-ui-redesign/`；`DEL-033`/`DEL-035` 内路径引用被更新（仅路径字符串变化：旧路径 44 字节、新路径 53 字节，`DEL-033` 2 处 +18 字节、`DEL-035` 1 处 +9 字节）；新增 `STAGES.md`、`stage10/stage10-1/MANIFEST.md`、`DEL-038` 决策记录。旧 `stage11/stage11-1` 目录已不存在。
2. 15:26:29 四份文档被追加“首屏摘要（面向人）”区段（`DEL-033` 68→79 行、`DEL-034` 127→139 行、`DEL-035` 221→233 行、`DEL-036` 252→264 行；正文行号整体后移，`DEL-033` 路径段 +11 行、其余 +12 行），并同步更新 Manifest 哈希。

因此本报告以**最新（15:26:29 快照）内容**为审查对象，同时完整记录三组快照；本报告写入当前 Manifest/`DEL-033:50` 指定的新路径 `review-reports/STAGE11-1_DESIGN_REVIEW_PET_UI_REDESIGN_V1.md`（原任务路径父目录已被迁移删除，无法在不创建目录的前提下写入）。

### 1.2 输入文件实测核对（`wc -l -c` / `sha256sum`）

| 输入 | 任务下发基线（审查开始时实测） | 15:24 迁移后快照 | 15:26:29 审查快照（当前） | 当前路径（`2026-12-24_pet-ui-redesign/` 下） |
|---|---|---|---|---|
| `DEL-033` 决策记录 | 68 行 / 5262 字节 / `8fe578b5f6fa3bf7ed1792968724d79f228e8ee99a36c8d7599355fbe99c175e`（与任务一致） | 68 行 / 5280 字节 / `bd4f3314...430f91` | **79 行 / 6376 字节 / `54285a839ccb01a139ff7f5127fd065264063669933dbf17cfe04a28e840e398`** | `decisions/STAGE11-1_DECISION_RECORD_PET_UI_REDESIGN_SCOPE_V1.md` |
| `DEL-034` 现状调查 | 127 行 / 10084 字节 / `40d52d90b6974732b5c458ffbc8395aa7193500e34a4af60dfd2398587cb7538`（一致） | 同左（未变） | **139 行 / 10937 字节 / `bd190c62ea2415fffeb4d46883728f4f0f74aec92cc2e28a2b2361fcb7defc2d`** | `discovery/STAGE11-1_DISCOVERY_PET_UI_REDESIGN_V1.md` |
| `DEL-035` 设计方案 | 221 行 / 22778 字节 / `e82e1cecb0cea354dfd8acc573896a474896c9f9e18a2441d3fa5dc1055e9f95`（一致） | 221 行 / 22787 字节 / `15b8f889...3a68dcd` | **233 行 / 23936 字节 / `024f7c50087c3d54850a92cdbff5d72b4a49cb299cb32c076592d9ad5b6ab744`** | `design/STAGE11-1_DESIGN_PET_UI_REDESIGN_V1.md` |
| `DEL-036` 测试计划 | 252 行 / 27894 字节 / `eba934e531df30842fb89d215b04bd1ddd20c60059db14d7e8bed01ea31e2a7e`（一致） | 同左（未变） | **264 行 / 28951 字节 / `e0ff4baa67b8e7df0fa2e96fbf228d044dcf086cf8c198f6df0a7da27ff12b57`** | `test-plans/STAGE11-1_TEST_PLAN_PET_UI_REDESIGN_V1.md` |
| `DEL-038` 拆分决策 | 任务下发时不存在 | 47 行 / 3141 字节 / `684e53078505bf953c576a8f8559eccc7d5a73fc9d9ebea59d2d5c37c25bac3a` | **47 行 / 3141 字节 / `684e53078505bf953c576a8f8559eccc7d5a73fc9d9ebea59d2d5c37c25bac3a`** | `decisions/STAGE11-1_DECISION_RECORD_MANIFEST_SPLIT_V1.md` |
| Stage 11.1 Manifest | 原全局 Manifest 875 行 + 追加 171 行（0 删除） | 195 行 / 13739 字节 / `2a1272db...` | **202 行 / 14330 字节 / `017bb1d2d2598ef30da1a992861d28790c03040da29e46bb3b471f59e24ff423`** | `MANIFEST.md` |

- 阶段 10.1 基线产物 `.project-execution/stages/stage10/stage10-1/baseline/STAGE10-1_BASELINE_DELIVERABLES_V1.md` 实测 SHA-256 `3b0435467edb052e2a55a0e987138cf001c6032d73ff1c83eebccee8ded45938`，未修改。
- 当前 Manifest 完整性证据（`MANIFEST.md:190-194`）记录的 `DEL-033`/`DEL-034`/`DEL-035`/`DEL-036`/`DEL-038` 行数、字节、SHA-256 与本次实测全部一致。
- `DEL-033`/`DEL-035` 的 15:24 字节增量（+18/+9）与路径字符串长度差（44→53，2 处/1 处）完全吻合，且行数未变；15:26 增量仅为首屏摘要区段。审查以最新文档详细章节为准（正文内容与初读版本一致）。

## 2. 本轮实际执行的只读命令与关键输出摘要

以下均为真实只读命令（未执行任何构建/测试/服务/写操作，除最后创建本报告外）：

| 命令类别 | 实际命令（示例） | 关键输出摘要 |
|---|---|---|
| Git 基线 | `git log --oneline -3`；`git status --short --untracked-files=all`；`git diff --name-only`；`git diff --stat`；`git diff --cached --name-only`；`git diff --unified=0 DELIVERABLE_MANIFEST.md \| head -20` | 审查开始时 HEAD `c21033c`、仅 `M DELIVERABLE_MANIFEST.md` + `?? .project-execution/stages/stage11/`、`171 insertions(+), 0 deletions(-)`；之后变为迁移后 9 项 `.project-execution` 变更；`git diff --cached` 与 `git diff --name-only -- frontend CHANGELOG.md` 均为空；无业务/测试/配置改动 |
| 哈希/行数 | `wc -l -c <files>`；`sha256sum <files>`；`stat -c '%y %s %n' <files>` | 见 §1.2；mtime 显示 15:24:21 迁移与 15:26:29 摘要增量 |
| 源码只读 | `wc -l frontend/src/components/pet/PetLayer.vue`；`nl -ba PetLayer.vue \| sed -n '...'`；`grep -n ... PetLayer.vue` | `PetLayer.vue` 2567 行；常量 `:81-85`；`bounds():485-492`；`applyTransform():494-498`；`restorePosition():563-581`；`showSpeech():953-962`；拖拽 clamp `:1314-1315`；视觉副本 `:1605-1606` 与 `:1625-1626`；`onWindowResize():1780-1787`；模板 `:2112`；样式 `:2318-2567` |
| Token/门禁 | `nl -ba frontend/src/styles/tokens/scales.css`；`layout.css`；`components.css`；`contract.css`；`grep -n "padding\|margin\|gap\|间距硬编码" frontend/scripts/check-ui-tokens.mjs`；`cat frontend/package.json` | `--sp-1..4`=4/8/12/16（`scales.css:11-14`）；`--fs-1..4`=11/12/13/14；`--sh-focus` `scales.css:54`；`--z-local-1/2/3` `components.css:70-72`；`check-ui-tokens.mjs:60-62` 禁止 padding/margin/gap 硬编码 px；`package.json:9` build 先跑该脚本 |
| FAB/布局 | `nl -ba frontend/src/layouts/DefaultLayout.vue \| sed -n '419,431p'`；`sed -n '905,908p' frontend/src/styles/desktop.css`；`grep -n "order:\|width: 38px\|height: 38px" AiChat.vue MarkdownToc.vue` | `.fab-dock` `right:20px; bottom:20px`（`DefaultLayout.vue:422-423`）；`.d-shell #fab-dock { right:18px; bottom:38px }`（`desktop.css:907`）；`.ai-dock-item order:10`、`.md-toc order:20`、FAB 均 38×38（`AiChat.vue:428,470-471`；`MarkdownToc.vue:145,149-150`） |
| 测试/资产 | `find frontend/tests/pet -type f`；`grep -n "pet-menu\|pet-launcher\|\.pet\b" stage9_2...`；`grep -n "pet-speech\|visual-copy" frontend/tests/pet` | 既有 stage9_2/9_2_r4/9_2_r5/stage10_2-10_6 文件存在；未发现既有测试硬编码 44/45.5/pet-speech；stage10_6 含 `.pet-visual-copy` 触发/断言模式；未执行 |
| 治理/基线 | `nl -ba MANIFEST.md`；`cat STAGES.md`；`cat STAGE11-1_DECISION_RECORD_MANIFEST_SPLIT_V1.md`；`diff <(git show HEAD:... ) <(sed -n '1,875p' stage10/MANIFEST.md)`；`sha256sum stage10 baseline` | Stage 10.1 拆分前 875 行与 `stage10/stage10-1/MANIFEST.md` 前 875 行 `diff` 退出码 0；Stage 10.1 基线哈希未变；当前 Manifest 状态见 §11 |

## 3. 完整性检查（对照设计模板要求）

| 检查项 | 结果 | 证据/说明 |
|---|---|---|
| 目标 / 非目标 / 范围 / 禁止事项 | 通过 | `DEL-035:21-33`（首屏后 §1/§2）、`DEL-035:187-200`（§7 实施边界）；`DEL-036:34-44`（§1）；`DEL-033` 授权范围与排除项 |
| 现状与根因 | 通过 | `DEL-034:40-80`（§2）；`DEL-035:46-51`（§3） |
| 架构与兼容性 | 通过（信息性） | 单一尺寸源与布局/行为解耦见 `DEL-035:54-63`（§4）、`DEL-035:164-170`（§5.4）；持久化 key/格式兼容与测试选择器保留已说明 |
| 尺寸 / 状态 / 几何设计 | 通过（存在缺陷项） | `DEL-035:63-141`（§5.1/§5.2）；几何公式本身成立，但入口/FAB 对齐前提错误（HIGH-01），箭头 inset 见 LOW-02 |
| 边界与错误处理 | 基本通过 | `DEL-035:140` 边界语义、`DEL-035:169` 测量失败默认值；极小视口上下均不足已在 `DEL-035:219` 列为未决 |
| 并发 / 一致性 / 持久化 / 恢复 | 通过（存在遗漏项） | `DEL-035:164-170` 明确“不适用/一致性/持久化/恢复”；但视觉副本第二处 `68` 遗漏（MEDIUM-01）；恢复路径表述见 LOW-04 |
| 测试设计（目标/场景/预期/断言/证据/追溯/证明边界） | 基本通过（存在缺口） | `DEL-036:36-60` 追溯矩阵、`DEL-036:64-215` 用例、`DEL-036:217-230` 证明边界；缺口见 MEDIUM-03 / LOW-01 |
| 验收标准 | 通过（分布表述） | `DEL-035:172-185` 测试摘要 + `DEL-036:253-258` 验收标准；`DEL-035` 未设独立“验收标准”章节，但引用链完整（信息性） |
| 风险与回滚 | 通过 | `DEL-035:202-213`（§8），含风险缓解与回滚前提（需用户授权退回） |
| 未决问题与 UNKNOWN | 通过 | `DEL-035:215-221`（§9）；`DEL-034:132-138`（§6）；`DEL-036:260-264`（§8） |
| Manifest 登记与命名路径规范 | 基本通过（存在治理问题） | 当前 `MANIFEST.md:24-29,185-194` 与 `STAGES.md` 一致；但审查期间发生并发迁移与 `DEL-033` 旧 Manifest 引用残留（MEDIUM-04） |
| 明确“设计未批准、实施未授权” | 通过 | `DEL-035:9`、`DEL-036:19-20`、`DEL-033` 多处、`MANIFEST.md:181,202`；本次报告再次声明 |

## 4. 事实、行号与根因核对

### 4.1 行号/常量/CSS 属性核对（对照 HEAD `c21033c` 未修改源码）

| 引用项 | 文件引用 | 实测源码 | 结论 |
|---|---|---|---|
| 尺寸常量 | `DEL-034:40` (`PetLayer.vue:81-85`) | `PET_W = 44`、`PET_H = 45.5`、`EDGE_PAD = 10`、`TOP_SAFE = 84`、`GRAVITY = 2400`（`PetLayer.vue:81-85`） | 一致 |
| Canvas/视觉副本尺寸 | `DEL-034:41-42,43-45` | `:size="44"` 位于 `:2100`、`:2124`；`.pet` `44/45.5` `:2368-2369`；shadow `24×5` `:2386-2387`；canvas `44` `:2402-2403`；visual-copy `44` `:2408-2409,2417-2418` | 一致 |
| 边界/拖拽 | `DEL-034:47-48` | `bounds()` `:485-492`；拖拽 `:1314-1315` | 一致 |
| 视觉副本位置 | `DEL-034:49` | 初始位置 `:1605-1606` 与 `DEL-034` 一致；但 `:1625-1626` 存在第二处 `68` 未引用（见 MEDIUM-01） | 部分遗漏 |
| 气泡模板/样式 | `DEL-034:53-64` | 模板 `:2112`；`.pet-speech` `:2423-2458`；`align-left/right` `:2441-2446`；`::after` `:2447-2458`；`showSpeech` `:953-967` | 一致 |
| 其他 UI 细节 | `DEL-034:84-93` | `.pet` `:2364-2375`；visual-copy `:2406-2414`；focus `:2379-2381`；menu `:2461-2497`；settings `:2528-2557`；launcher `:2324-2345`；reduced motion `:2559-2566` | 一致（FAB 行事实错误见 HIGH-01） |
| Token 表 | `DEL-034:99-106` | `--sp-*` `scales.css:11-14`；`--r-*` `:21-24`；`--fs-*` `:32-35`；`--lh-base` `:43`；`--ctl-md` `layout.css:15`；`--z-pet` `scales.css:67`；`--z-context-menu` `:70`；`--sh-popover` `components.css:10`；`--sh-focus` `scales.css:54`；`--z-local-1/3` `components.css:70,72` | 一致 |
| `--c-focus-ring` 引用 | `DEL-035:146` 称“已在 `tokens/contract.css:37` 及主题中定义” | `contract.css:37` 是注释清单行，实际值在 `themes/aurora/light.css:42`、`themes/slate/light.css:40`、各 dark 文件 | 引用不精确（LOW-04）；结论仍成立 |
| `restorePosition()` 引用 | `DEL-035:80` 称“已有 `clampPosition()`（`:563+`）” | `restorePosition()` `:563-581` 内联执行 `clamp(saved.x, b.minX, b.maxX)`（`:570-572`）；`clampPosition()` 定义在 `:541-549` 供 `onWindowResize` `:1783` 使用 | 功能成立、措辞不精确（LOW-04） |

### 4.2 气泡固定窄条根因核对

- `frontend/src/styles/style.css:1-4` 全局 `* { margin:0; padding:0; box-sizing:border-box }`：成立。
- `.pet-speech` 为 `position:absolute; left:50%; width:auto`，包含块宽度 44px，`left:50%` 占 22px，可用宽度 22px：成立（`PetLayer.vue:2364-2375,2423-2429`）。
- 绝对定位非替换元素 shrink-to-fit 使用宽度先受可用宽度约束，再由 `min-width:56px` 生效，border-box 宽 56px；扣除 padding 16px 与 border 2px 后内容宽约 38px；11px 汉字每行约 3 字；`max-width:230px` 正常路径无法达到：推导成立。根因结论被源码证据支持（真实浏览器精确像素仍为 `UNKNOWN`，如实声明）。

### 4.3 层叠上下文与 `.pet-visual-copy` 层级核对

- `.pet` 有 `will-change: transform`（`PetLayer.vue:2374`）→ 已形成层叠上下文且原 `z-index:auto`；`.pet-visual-copy` 为 `.pet` 的后置兄弟且 `z-index: var(--z-local-1)`（`:2406-2414`）→ 视觉副本整体绘制在主桌宠（含气泡）之上：`DEL-034:88`、`DEL-035:51` 判断成立。
- 设计新增 `.pet { z-index: var(--z-local-2) }`（`DEL-035:76`）：`.pet-layer`（`z-index:--z-pet:890`，`:2357-2363`）为层叠上下文，`.pet` 子层 2 > `.pet-visual-copy` 层 1，可修复遮挡；`.pet-menu` `z-index:3000` 仍在其上；不改全局层级表：成立。
- 注意：`.pet` 形成层叠上下文后，内部 `.pet-speech` 的 `z-index: var(--z-local-3)` 仅在 `.pet` 上下文内有效，但足以高于 `.pet-visual-copy` 的外部 1 层（因 `.pet` 整体层 2 已高于 1），设计结论正确。

### 4.4 视觉副本 `68` 语义/边界核对

- 原 `:1605`：`x: clamp(pos.x + PET_W + 8, 4, Math.max(4, innerWidth - 68))`；`68 = PET_W(44) + 24`，保证副本右缘距视口 ≥24px。设计改为 `innerWidth - PET_SIZE - 24`（`DEL-035:71`）对 `:1605` 语义正确。
- **遗漏**：`:1625`（`updateVisualPlayfulness` 动画帧）同样存在 `window.innerWidth - 68`，未被 `DEL-034`/`DEL-035` 引用或替换（见 MEDIUM-01）。64px 副本下保留 68 会使最大左坐标 `innerWidth - 68`、右缘 `innerWidth - 4`（安全留白由 24px 退化为 4px），且与初始位置最大值 `innerWidth - 88` 不一致。
- `:1606`/`:1626` 的 `y` 使用 `PET_H`，设计声明“继续使用 PET_H”，随 `PET_H=64` 自动更新，成立。

### 4.5 拖拽/障碍物/持久化恢复/`restorePosition`/`onWindowResize` 同步核对

- `bounds()` `:485-492`、`intersects()` `:605-609`、`nudgeOutOfObstacles()` `:626-640`、世界移动 `:861-918`、`getAIHostSnapshot` centerX `:353` 均使用 `PET_W/PET_H`，`PET_SIZE` 单一来源被 TS 自动传播：成立（设计引用 `:606-633` 范围略短于 `nudgeOutOfObstacles` 到 `:640`，不影响结论）。
- `restorePosition()` `:563-581` 读取 `wb-pet-position` 并以 `bounds()` clamp（`:570-572`），随后 `intersects` 时 `safeTarget`：旧 44px 时代坐标会按新 64px 边界收敛，功能成立；`readSavedPosition()` `:522-539` 要求 `x` 与 `y` 均为有限 number（`:527-534`）——测试计划预设位置时需同时提供 `y`（见 MEDIUM-03）。
- `onWindowResize()` `:1780-1787` 现有 `clampPosition → refreshObstacles/nudge → applyTransform → savePositionNow`；设计需在其中插入气泡“重测 + 重算”（`DEL-035:129,137`），并复用既有 `resize` 监听/清理（注册 `:1991`、移除 `:2053`）：可行，但设计未规定 resize 内“先 clamp 位置还是先重测气泡”的顺序（见 LOW-03）。
- 位置更新路径：`applyTransform()` `:494-498` 被 `resetPosition` `:559`、`restorePosition` `:579`、拖拽 `:1316`、取消拖拽 `:1369`、主循环 `:1772`、resize `:1785`、可见性 `:1803`、路由恢复 `:1961` 调用；但 `onPointerUp` 分支 `:1348` 的 `pos.y = bounds().maxY` 未立即调用 `applyTransform()`（依赖后续 loop `:1772`）。若气泡重算仅挂在 `applyTransform()` 之外分散调用，易漏路径（见 LOW-04）。

## 5. 设计与几何公式审查（`DEL-035` §5.2/§5.3）

### 5.1 气泡 CSS 契约

- `width: max-content` 解除绝对定位 shrink-to-fit 对 64px 包含块的依赖；`min-width:48px`；`max-width: min(280px, calc(100vw - 32px))`；全局 `border-box` 下 280 含 padding 24 + border 2，内容 254px；`overflow-wrap:anywhere` + `white-space:normal` + `line-break:strict` 合理；短/中/长估算表自洽（11 字 143+26=169px；20 字达 280 折 2 行）。
- `bottom: calc(100% + var(--sp-2))` = 气泡底部距 `.pet` 顶部 8px；`is-below` `top: calc(100% + var(--sp-2))` 对称，正确。
- `transform: translateX(calc(-50% + var(--pet-speech-shift-x, 0px)))` 与 `left:50%`（= pos.x+32）组合，数学上使气泡左缘 = `centerX - bubbleW/2 + shiftX`；百分比属于元素自身宽，合法。
- 箭头 `::after` 边框方向（上方气泡用 right/bottom，下方用 left/top）与原实现一致且旋转 45° 后指向正确；`.is-below` 改 `top:-5px; bottom:auto` 正确。
- `prefers-reduced-motion` 追加 `.pet-speech { animation:none }`，与既有 media 块（`:2559-2566`）同特异性且在后，可覆盖。
- 层叠 `.pet` z-index 2：见 §4.3，成立。
- **未触发但需实现者注意**：`width: max-content` 及 `min-width:48px` 在视口 <80px 时理论上 min-width 压过 max-width（`vw-32`），当前设计未讨论但极端不现实；`100vw`/`innerWidth` 与经典滚动条宽度的亚像素差异属既有应用约定，未在此判定。

### 5.2 水平/垂直定位公式核对

输入 `centerX = pos.x + PET_W/2`、`petTop = pos.y`、`petBottom = pos.y + PET_H`、`M=12`、`G=8`：

1. `idealLeft = centerX - bubbleW/2`；`clampedLeft = clamp(idealLeft, M, max(M, innerWidth - M - bubbleW))`；`shiftX = clampedLeft - idealLeft`。左缘约束 `clampedLeft ∈ [12, iw-12-bubbleW]` → `left≥12`、`right≤iw-12`（前提 `bubbleW ≤ iw-24`）。符号正确：靠左 `shiftX>0`、靠右 `shiftX<0`。
2. `arrowX = clamp(centerX - clampedLeft, 14, max(14, bubbleW - 14))`：正常边界内 `pos.x∈[10, iw-74]` → `centerX∈[42, iw-42]`，`1` 后 `arrowX` 实际 ≥30 且 ≤bubbleW-30，不会被 14 夹到；箭头 x 语义正确（但含 1px padding-box 偏移与半宽问题，见 LOW-02）。
3. 垂直：`needAbove = bubbleH + G + M = bubbleH + 20`；上方模式气泡顶 = `pos.y - G - bubbleH`，要求 ≥M=12 ⇔ `pos.y ≥ bubbleH + 20`，公式正确。`spaceBelow = innerHeight - petBottom`；下方模式气泡底 = `petBottom + G + bubbleH`，要求 ≤`innerHeight - M` ⇔ `spaceBelow ≥ bubbleH + 20`，对称正确。
4. 翻转条件：`spaceAbove < needAbove && (spaceBelow >= needAbove || spaceBelow > spaceAbove)`；优先上方，只有上方不足且下方可容纳或下方空间更大才翻转，两侧都不足选较大空间——数学与设计描述一致。下方也不足时无垂直 clamp/截断，已在 `DEL-035:219` 列为未决（测试应标 NOT COVERED/UNKNOWN）。
5. 360 窄屏：`max-width = min(280, 100vw-32)=280`；`clampedLeft ∈ [12, 68]`；左右各 ≥12 成立。视口 <312 时 `max-width = vw-32`，仍 ≥12 边距（vw≥80 时）；公式成立。

### 5.3 入口按钮/FAB 对齐设计（见 HIGH-01）

- 设计与现状调查依据 `PetLayer.vue:2326` 注释假设 AI FAB 为 38px 且 `bottom: var(--sp-4)=16px`，据此令 `.pet-launcher` `bottom: calc(var(--sp-4) + 2px)=18px`（中心距底 18+17=35px）与 FAB（16+19=35px）对齐。
- 实际桌面布局：`DefaultLayout.vue:169` 根 `.d-shell` 包裹 `:276 #fab-dock`；基础 `.fab-dock` `right:20px; bottom:20px`（`:420-424`），桌面覆盖 `.d-shell #fab-dock { right:18px; bottom:38px }`（`desktop.css:907`）。FAB 38×38（`AiChat.vue:469-471`），AI 条目 `order:10` 在 `MarkdownToc` `order:20` 之上（`AiChat.vue:428`、`MarkdownToc.vue:145`）。
- 结论：桌面无 TOC 时 FAB 中心距底 `38+19=57px`，与 launcher 35px 差 22px；有 TOC 时 AI FAB 被顶到 `38+38+12+19=107px`；均远大于 1px；`bottom:16px` 事实也不成立。TC-006 的“FAB 中心 y 对齐误差 ≤1px”按当前设计实现必失败（**HIGH-01**）。

### 5.4 菜单/设置/入口细节

- 菜单 `.pet-menu` `min-width:172px; max-height:calc(100vh - 16px); overflow-y:auto; overscroll-behavior:contain`：合理；实测菜单含 12 个按钮（`PetLayer.vue:2143-2155`），新样式最小高度合计约 379px > 320px 视口下 `100vh-16=304px`，TC-006 的矮视口滚动场景确实可触发（正面确认）。
- `openMenu` 既有 `nextTick` 实测 rect 与 8px clamp（`PetLayer.vue:1384-1395`）在 `max-height` 下仍有效。
- `.pet-menu button` `padding: 6px var(--sp-2)`（`DEL-035:153`）违反 `check-ui-tokens.mjs:60-62` 的间距硬编码 px 门禁（**HIGH-02**）；`font-size/radius` 使用 token，其余属性未触犯该门禁。
- `.pet-menu button:focus-visible`、设置标题 13px/说明与备注 12px、`--sandbox` 已有 `.pet-row-text b` 13px/p 12px（`PetLayer.vue:2517-2527`）一致，合理。
- `.pet-launcher` 字号 13px 合理；对齐问题见 HIGH-01。

### 5.5 可访问性与动效

- `.pet:focus-visible` 增加 `outline: 2px solid var(--c-focus-ring); outline-offset:4px; border-radius:var(--r-xl)`：合理；`--c-focus-ring` 实际定义在主题文件（见 LOW-04）。
- 气泡 `role="status" aria-live="polite" aria-atomic="true"`：属性语义正确，但挂在 `v-if="speech"` 动态新建节点上存在播报可靠性问题（MEDIUM-02）。
- 动效尊重 reduced-motion：成立。

## 6. 测试计划有效性（`DEL-036`）

- 追溯覆盖：`INV-001`→TC-001/002/009；`INV-002`→TC-003；`INV-003`→TC-004/005；`INV-004`→TC-006/007；`INV-005`→TC-007/008/009；`INV-006`→TC-007；全部不变量均有映射（`DEL-036:36-58`）。
- 断言与证据可执行性：以真实浏览器 DOM/`getBoundingClientRect`/computed style 为主，CDP 能力依赖在 TC-002/006/007 特殊说明中如实声明；DOM 文本注入 + resize 的证明边界在 TC-003（`:110-113` 区段）、TC-005 与 §4（`:227`）、§8（`:260-264`）如实声明“仅证明 CSS/重测路径，不证明生产长文案路径”，未将注释当断言。
- 正面确认：既有 stage9_2/9_2_r4 测试未硬编码 44/45.5/`pet-speech`；`TC-008` 计划复用事件序列；`TC-009` 包含 build/token 与 diff 范围检查；`TC-007` 对 `focus()` 触发 `:focus-visible` 不确定性给出了 CDP 备选并禁止无证据 PASS。
- 缺口见 **MEDIUM-03**（旧位置迁移 clamp、视觉副本触发步骤、窄屏 `100vw-32` 分支、菜单按钮焦点、极小视口下方空间不足未列入未覆盖项、TC-004 夹具需含 `y`）与 **LOW-01**（TC-005 “2–3 行”阈值与单行高度估算偏差）。
- “注释/目的声称超出断言”：TC-004 “箭头中心与桌宠中心水平距离在圆角 inset 允许范围内”弱于设计“箭头指向桌宠中心”；TC-005 箭头朝上允许回退为类名/变量检查并声明限制；TC-007 只断言属性不能证明实际播报（与 MEDIUM-02 对应）。未发现伪造/宣称已执行。

## 7. 授权与范围合规

### 7.1 审查开始快照（任务下发基线）

- HEAD `c21033c`；`git status --short --untracked-files=all` 仅 `M .project-execution/project-management/DELIVERABLE_MANIFEST.md` 与 `?? .project-execution/stages/stage11/...` 4 个设计 md；`git diff --stat` `171 insertions(+), 0 deletions(-)`；`git diff --unified=0` 为行 875 后纯追加；`git diff --cached` 空。
- 四份输入文件行数/字节/SHA-256 与任务下发值完全一致（§1.2）；业务代码、测试、配置、`CHANGELOG.md`、遗留文档均未修改；Stage 10.1 基线产物未改写。

### 7.2 当前快照（并发迁移后）

- `git status --short --untracked-files=all`：`M .project-execution/project-management/DELIVERABLE_MANIFEST.md`；未跟踪 `STAGES.md`、`stages/2026-12-24_pet-ui-redesign/`（Manifest、DEL-038、DEL-033/034/035/036）、`stages/stage10/stage10-1/MANIFEST.md`。`git diff --name-only -- frontend CHANGELOG.md` 空；`git diff --cached` 空；业务/测试/配置/CHANGELOG 未修改；Stage 10.1 既有基线交付物文件未修改（仅新增拆分出的 `stage10/stage10-1/MANIFEST.md`，且其前 875 行与 HEAD 原 Manifest 逐行一致，`diff` 退出码 0）。
- 变更均位于 `.project-execution/` 治理产物范围；但相对任务下发基线与 `DEC-20261224-008` 的“仅本阶段设计产物 + Manifest 追加”描述，发生了未在任务基线中声明的结构迁移（`DEC-20261224-009`/`DEL-038` 声称用户已确认；本 Reviewer 无法从静态文件独立核实用户对话）。该迁移不修改代码/测试，但影响路径、哈希锚点与审查写入路径（MEDIUM-04）。

## 8. 治理一致性核对

- 当前 `MANIFEST.md:24-29` 状态：`DEL-033 VERIFIED`、`DEL-034 VERIFIED`、`DEL-035 UNDER_REVIEW`、`DEL-036 VERIFIED`、`DEL-037 NOT_CREATED`、`DEL-038 VERIFIED`；`MANIFEST.md:185-187` 汇总一致；任务要求的 `DEL-037 NOT_CREATED`、`DEL-035 UNDER_REVIEW`、`DEL-033/034/036 VERIFIED` 均满足。
- 当前 Manifest 路径与哈希（`:190-194`）与 §1.2 实测一致；`DEL-038` 行数/字节/哈希 `47/3141/684e...` 实测一致；`STAGES.md` 索引指向新目录与新 Manifest，一致。
- 命名规范：`STAGE11-1_DESIGN_REVIEW_PET_UI_REDESIGN_V1.md` 位于 `review-reports/`；符合阶段 10.1 既有 `STAGE10-1_DESIGN_REVIEW_*` 命名惯例与任务要求。
- 待更新项：本报告创建后，Manifest 中 `DEL-037` 仍为 `NOT_CREATED`（`MANIFEST.md:28,186`），需由 Maintainer 在本 Reviewer 之外按授权登记本报告路径、行数/字节/哈希与状态（Reviewer 不得修改 Manifest）。
- 残留不一致（MEDIUM-04）：
  - `DEL-033:49`、`DEL-033:79` 仍引用 `.project-execution/project-management/DELIVERABLE_MANIFEST.md` 追加/“Stage 11.1 区段”，该文件现为拆分指针（`DELIVERABLE_MANIFEST.md` 9 行）；
  - `DEL-033:71` 仍写“5 项登记产物”，当前 Manifest 已登记 6 项（含 `DEL-038`，`MANIFEST.md:29,185`）；
  - `DEL-033`/`DEL-035` 改动使任务下发哈希失效（当前以 Manifest 新哈希为准）。

## 9. 发现列表

### HIGH-01（设计事实/可实施性）入口按钮与 AI FAB 对齐的前提与桌面实际布局不符，验收断言无法成立

- 证据：`DEL-034:91`、`DEL-035:93`、`DEL-035:161`、`DEL-033` §2 方向 1；源码只读：`DefaultLayout.vue:169,276,420-424`、`desktop.css:907`、`AiChat.vue:428,469-471`、`MarkdownToc.vue:145,149-150`、`PetLayer.vue:2324-2328`。
- 说明：设计与现状调查采信 `PetLayer.vue:2326` 注释“38px + 16px 边距”，假设 FAB 底边 `--sp-4=16px`。实际桌面 `.d-shell #fab-dock` 为 `bottom:38px; right:18px`（基础样式为 20px，窄屏另有 68px），且 AI 条目在 TOC 上方堆叠。launcher 新 `bottom:18px`（高 34，中心距底 35px）与无 TOC 时 FAB 中心 57px 相差 22px（有 TOC 时 107px），与 `DEL-036:55,169-183` TC-006“与 FAB 中心 y 对齐误差 ≤1px”冲突，按设计实现将直接 FAIL。
- 建议：更正 `DEL-034` 事实表；重新定义入口对齐方案（基于实际 `#fab-dock` 位置/响应式断点，或改为相对 dock/共享布局令牌；若需修改 `DefaultLayout.vue`/全局布局，超出当前 `PetLayer.vue` 范围，须作为范围变更另行审查/授权），并同步修正 `DEL-035`、`DEL-036` 的预期；如暂不做精确对齐，应移除 ≤1px 断言并说明视觉验收方式。

### HIGH-02（设计正确性/构建门禁）菜单项 `padding: 6px var(--sp-2)` 违反 UI token 门禁，将导致 `npm run build` 失败

- 证据：`DEL-035:153`（`padding: 6px var(--sp-2)`）；`frontend/scripts/check-ui-tokens.mjs:60-62`（`padding|margin|gap` 值含 `[0-9.]+px` 即报错）；`frontend/package.json:9`（`build` 先执行 `node scripts/check-ui-tokens.mjs`）；`frontend/src/styles/tokens/scales.css:11-18`（间距 token 仅 4/8/12/16/20/24/32/40，无 6px）。
- 说明：实现者按设计写入 `.pet-menu button` 样式会在 `check-ui-tokens` 报“间距硬编码 px”，导致 `TC-009`/构建失败。设计 §6/§7 明确以 `npm run build` 作为门禁，但设计自身与之冲突。
- 建议：改为 token 合规值，例如 `padding: var(--sp-1) var(--sp-2)`（4px 8px）配合已规定的 `min-height: 30px; line-height: 1.4`（仍达 30px 高），或使用其他不出现裸 px 的方案；不得为 6px 新增 token（会扩大授权范围）。同步更新设计尺寸表与测试预期。

### MEDIUM-01（设计完整性/同步遗漏）视觉副本第二处硬编码 `68`（`PetLayer.vue:1625`）未被设计识别和替换

- 证据：`PetLayer.vue:1605` 与 `PetLayer.vue:1625` 均含 `window.innerWidth - 68`；`DEL-034:49` 仅引用 `:1605-1606`；`DEL-035:71` 仅提及 `:1605-1606`；`DEL-035:167` 声称“删除 44/45.5/68 等重复硬编码”；`DEL-036:50` 静态检查要求无旧 `68`。
- 说明：只改 `:1605` 时，初始视觉副本右缘留白 24px，但动画更新 `:1625` 仍按 `innerWidth - 68` 夹取，64px 副本右缘可到 `innerWidth - 4`（仅 4px 留白），且留下硬编码 `68` 与静态检查/单一来源不变量冲突。
- 建议：在设计 §5.1 明确两处（`:1605-1606` 与 `:1625-1626`）统一改为 `window.innerWidth - PET_SIZE - 24`（或提取公共 helper），并在 `DEL-034` 现状中补充第二处 `68` 证据；实现后以静态检查验证无残留 `68`。

### MEDIUM-02（可访问性设计有效性）气泡 `role=status`/`aria-live` 位于 `v-if` 动态新建节点，实际播报可靠性不足，测试仅断言属性

- 证据：`DEL-035:145`；`PetLayer.vue:2112`（`v-if="speech"`）；`DEL-036:56,169-183`（TC-007 仅断言属性）。
- 说明：live region 若在插入 DOM 时同时带内容，多数屏幕阅读器不保证播报（需容器先存在于 DOM 再变更文本）；TC-007 通过属性检查不能证明“状态播报”目标。用户确认方向包含“气泡状态播报语义”（`DEL-033` §2.3）。
- 建议：改为在 `.pet-host` 中常驻一个视觉隐藏的 live region（或保持气泡容器常驻并仅切换文本显隐），`showSpeech`/`hideSpeech` 更新其文本；测试补充 DOM 状态与可访问性树/属性证据，并在证明边界中声明属性断言不等同实际读屏播报。

### MEDIUM-03（测试计划覆盖/可执行性缺口）缺少若干关键场景与夹具说明

- 证据与缺口：
  1. **旧位置迁移 clamp 未测**：`DEL-035:80,168` 声称 `restorePosition()` 会按新尺寸 clamp，但 TC-002/TC-004 均未使用“旧 44px 合法、新 64px 越界”的坐标（如 `x = innerWidth - 54`）验证；`PetLayer.vue:570-572` 为实际路径。建议增加夹具用例。
  2. **TC-004 夹具缺少 `y`**：`DEL-036:123-126` 仅描述预设 `x`，而 `readSavedPosition()` 要求 `x`、`y` 均为有限数值（`PetLayer.vue:527-534`），否则读取返回 null、不进入预期位置；需明确完整位置与无障碍物 `y`。
  3. **视觉副本尺寸测量条件化**：TC-001（`DEL-036:66-80`）称“视觉副本（如开启）”，未给出触发步骤；视觉副本受 feature consent 与动作/节流门控、生命周期短暂（`PetLayer.vue:1595-1612`），不触发则 INV-001 的视觉副本尺寸可能无证据；可参考 `frontend/tests/pet/stage10_6/` 的触发方式。
  4. **窄屏 `100vw - 32px` 分支未实际覆盖**：TC-003（`DEL-036:108`）仅断言公式上限，未设置 `<312px` 视口触发该分支；建议增加窄视口用例。
  5. **菜单按钮焦点未测**：`DEL-035:154` 新增 `.pet-menu button:focus-visible`，但 TC-007 只测 `.pet`。
  6. **下方空间不足（上下都放不下）未列入未覆盖**：`DEL-035:219` 列为未决，但 `DEL-036:260-264` 未显式列为 `NOT COVERED/UNKNOWN`；TC-005 前置条件限定“视口高度足够”（`DEL-036:142`）。
- 建议：在 `DEL-036` 增补上述用例/夹具与未覆盖声明；保持 DOM 文本注入的证明边界说明。

### MEDIUM-04（治理/审计）审查期间并发治理迁移改变任务基线路径与哈希，且残留引用不一致

- 证据：`DELIVERABLE_MANIFEST.md` 已变为 9 行指针；新增 `STAGES.md`、`stage10/stage10-1/MANIFEST.md`、`2026-12-24_pet-ui-redesign/`、`DEL-038`（`DEC-20261224-009`）；旧目录 `.project-execution/stages/stage11/stage11-1/` 已不存在；`MANIFEST.md:190-194` 记录新哈希；`DEL-033:49,71,79` 残留旧 Manifest/5 项表述。任务下发的基线说明与四个哈希仅有 `DEL-034`/`DEL-036` 仍匹配（`DEL-033`/`DEL-035` 因路径与摘要已变化）。
- 说明：迁移仅涉及 `.project-execution/` 治理产物，未触碰业务代码/测试/配置/CHANGELOG/Stage 10.1 基线交付物内容；`DEC-20261224-009` 记录称用户已确认，但独立 Reviewer 仅做静态只读，不能核实用户对话原始记录。该并发变更也导致原指定报告路径被删除，本报告按当前 Manifest/`DEL-033:50` 指向的新规范路径创建。
- 建议：由 Maintainer/用户确认 `DEC-20261224-009`/`DEL-038` 的授权与迁移范围；更新 `DEL-033` 引用（旧 Manifest 行 49/79、5 项行 71）到新 Manifest 与 6 项表述（属文档修订，应由 Maintainer 按其授权处理）；后续以当前 Manifest 哈希为基线进行 V 版本登记；本报告创建后更新 `DEL-037` 条目。

### LOW-01（测试精度）TC-005 行数与单行高度估算偏差

- 证据：`DEL-036:139`（“制造 2–3 行，高度 > 上方可用空间”）；`DEL-036:108`（单行高 ≈40–42px）；`DEL-035:130-134`（M=12、G=8、needAbove=bubbleH+20）。
- 说明：`y=84`（TOP_SAFE）时翻转阈值 `bubbleH > 64px`；2 行高度约 `2×20.8+16+2=59.6px < 64`，不触发翻转，需 ≥3 行（≈80.4px）；单行实际约 `20.8+18=38.8px`，非 40–42px。断言未直接引用 40–42，但计划描述需校正。
- 建议：明确 TC-005 注入文案产生 `height > 64px`（或 ≥3 行）；将估算改为约 39px 并保留实测容差。

### LOW-02（几何细节）箭头 `ARROW=14` 只约束中心，未计入 8×8 旋转箭头半宽及 1px border/padding-box 偏移

- 证据：`DEL-035:70`（`SPEECH_ARROW_INSET=14`“箭头不进入圆角区”）、`DEL-035:103`（`::after` 8×8、`rotate(45deg)`、`left: var(--pet-speech-arrow-x)`）、`DEL-035:132`（`arrowX = clamp(centerX - clampedLeft, 14, bubbleW-14)`）、`PetLayer.vue:2430-2432`（radius 10 当前）、设计 `radius 14` 与 `border 1px`。
- 说明：`rotate(45deg)` 后 8×8 方块半对角线 ≈5.66px；中心钳在 14px 时箭头几何横跨约 8.3–19.7px，进入 14px 圆角区（若要求整个箭头不进入，应使用约 20px inset）。另外绝对定位伪元素的 `left` 相对 padding box（border 内 1px），而 `centerX - clampedLeft` 相对 border-box，存在约 1px 偏差。正常边界内 `arrowX≥30` 不触发该夹取，仅当拖拽越界（`:1314-1315` 允许 `-20..iw-64+20`）时可能触发；测试允许 ≤1px 误差，故为 LOW。
- 建议：若坚持“不进入圆角区”，改为 `ARROW = 14 + 6 = 20`（并验证 min-width 48 下上下界仍成立）；箭头坐标或测试容差显式吸收 1px border 偏移。

### LOW-03（测量精度/竞态）`offsetWidth/offsetHeight` 整数取整与异步测量边界未处理

- 证据：`DEL-035:129`（`offsetWidth/offsetHeight`）、`DEL-035:132`（用 bubbleW 计算 clamp）、`DEL-036:124`（`left>=12`/`right<=iw-12` 无容差）；`showSpeech` timer 与 `nextTick` 异步。
- 说明：`offsetWidth` 返回取整像素，而气泡 border-box 实际为小数宽；在最左/右边缘 clamp 后实际 rect 可能比 12px 少约 0.2–0.5px，严格 `>=12` 断言可能偶发失败。`showSpeech` 若在 `nextTick` 前被 `hideSpeech` 或新文案覆盖，异步回调需避免使用过期 `speech` 状态/旧 `speechLayout` 造成闪烁。
- 建议：改用 `getBoundingClientRect().width/height`（小数）或测量后取 `Math.ceil`，并在断言中允许 ≤1px 容差；`nextTick` 回调内校验 `speech.value` 仍为对应文本，并在每次 `showSpeech` 前重置 `speechLayout`；明确 `onWindowResize` 内 clamp 与重测顺序。

### LOW-04（实现路径/引用精度）位置更新单一 hook 未强制，另有引用与坐标命名细节

- 证据：`DEL-035:138`（“`applyTransform` 同路径或位置更新后调用”）、`DEL-035:80`（`restorePosition()` 称使用 `clampPosition()`）、`DEL-035:146`（`--c-focus-ring` 引 `contract.css:37`）；`PetLayer.vue:494-498,563-581,1348,1772`；`tokens/contract.css:37` 为注释，`themes/*/light.css` 定义值。
- 说明：若实现者选择“位置更新后分散调用”而非统一挂在 `applyTransform()`，易遗漏路径（如 `PetLayer.vue:1348` 的 `pos.y` 赋值为下一次 loop 才应用）；`restorePosition()` 实际是内联 clamp（`:570-572`）而非调用 `clampPosition()`；`contract.css:37` 是 token 契约注释而非取值定义。功能结论不受影响，但精确性建议修正。
- 建议：在设计中明确“气泡纯算术重算统一挂在 `applyTransform()` 中（或所有位置写入的唯一后置点）”，并核对 `:1348` 等路径；修正两处引用文字。

## 10. 总体结论

**CONDITIONAL PASS（有条件通过）**

理由：

- 设计覆盖较完整（目标/非目标/根因/尺寸与几何/错误处理/持久化/测试/风险/回滚/UNKNOWN 齐全），明确标注设计未批准、实施未授权；范围保持 `PetLayer.vue` 与配套测试/文档，未发现代码/测试/配置/CHANGELOG 违规修改；Stage 10.1 基线交付物未被改写。
- 核心根因推导（44px 容器 + `left:50%` + shrink-to-fit + `min-width:56px` + 全局 border-box）成立；气泡 CSS 解法的数学/符号/边界（水平收拢、垂直翻转条件、箭头方向、层叠 `z-local-2`、视觉副本 y/第一处 x 的 24px 留白、拖拽/障碍/持久化依赖 `PET_W/PET_H`）经静态推导成立；测试计划的 DOM 注入证明边界声明诚实，未将未执行结果冒充 PASS。
- 但存在 **2 项 HIGH**：入口/FAB 对齐事实前提错误导致验收断言必失败；菜单项 padding 违反既有 UI token 门禁导致构建失败；另有 **4 项 MEDIUM**（视觉副本 `1625` 的 `68` 遗漏、live region 可靠性、测试关键场景缺口、并发治理迁移与残留引用）及若干 LOW。

**进入用户设计批准/实施授权前必须满足的条件：**

1. 修订 HIGH-01：修正 `DEL-034` FAB 事实，按真实 `#fab-dock` 布局重新设计/表述入口对齐（如超出 `PetLayer.vue` 范围须单独范围评审），同步更新 `DEL-035` 与 `DEL-036` TC-006。
2. 修订 HIGH-02：将 `padding: 6px var(--sp-2)` 改为 token 合规写法，确保 `check-ui-tokens`/`TC-009` 可通过。
3. 修订 MEDIUM-01：将 `PetLayer.vue:1625` 的第二处 `68` 纳入替换范围，并更新现状/设计/静态检查说明。
4. 处理 MEDIUM-02、MEDIUM-03 或由用户明确接受其风险：改进气泡状态播报实现方案；补齐旧位置 clamp、夹具 `y`、视觉副本触发、窄屏、菜单焦点与下方空间不足未覆盖声明。
5. 处理治理事项 MEDIUM-04：确认/记录 `DEC-20261224-009` 授权与路径迁移；修复 `DEL-033` 残留旧 Manifest/5 项引用；由 Maintainer 按授权登记本报告并更新 `DEL-037` 状态/哈希。
6. 由于上述修订会改变 `DEL-034`/`DEL-035`/`DEL-036`（至少 `DEL-034`/`DEL-035`），须更新相应 V 版本/变更记录与 Manifest 哈希，并在用户设计批准前复核受影响章节；本报告的 CONDITIONAL PASS 仅在条件闭合后成立。

## 11. 强制声明

- 本审查为**静态只读核对**，未执行构建、测试、服务启动、浏览器/数据库验证；所有运行时断言与像素结果仍需实施授权后由真实浏览器验证，相关项目前为 `UNKNOWN`。
- 本报告的独立设计审查结论（含 CONDITIONAL PASS）**不等于**用户设计批准、实施授权、验收、基线冻结或 Commit/Push/部署授权；设计尚未获用户批准，实施尚未授权。
- 除本报告文件外，本次审查未修改任何设计/现状/测试计划/决策记录/Manifest/代码/测试/配置/遗留文档；`DEL-037` 的 Manifest 条目与状态更新由 Maintainer 按其授权另行处理。
- 本报告依据的审查快照为 2026-12-24 15:26:29（见 §1.2 当前哈希）；若后续文档再次变更，需重新核对差异与受影响发现。

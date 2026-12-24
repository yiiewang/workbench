# INDEPENDENT DESIGN DELTA REVIEW / 独立设计增量复核报告（Stage 11.1 桌宠 UI 重设计 V2）

> Deliverable ID：`DEL-040`（V1）
> Stage ID：`stage11-1` / Task ID：`TASK-001`
> 复核日期：2026-12-24
> 复核轮次：同阶段第 2 轮设计审查（增量复核，仅复核变更点及影响面）
> 复核对象：`DEL-033` V2、`DEL-034` V2、`DEL-035` V2、`DEL-036` V2；对照 `DEL-037` V1（历史快照）、Stage 11.1 `MANIFEST.md` 与治理/源码只读基线
> 总体结论：**PASS（增量复核通过；无 BLOCKING 项，遗留 NON-BLOCKING 观察项交用户决定）**
> 状态声明：**设计尚未获用户批准，实施尚未授权。** 本报告仅完成独立设计增量复核，不构成用户设计批准、实施授权、验收、基线冻结或 Commit/Push/部署授权。

## 1. 复核元数据与独立性说明

- 执行者：独立 Agent Reviewer（独立 Agent 实例，由父 Agent 独立调用）；与编写 `DEL-033`～`DEL-036` 的 Maintainer/Designer 为不同 Agent 实例，未参与这些文档的编写或修订。
- 执行方式：独立 Agent 静态只读核对；仅使用只读命令读取文件、计算行数/字节/哈希、grep/nl/cat；未运行构建、测试、服务、Vite、Chrome 或数据库；未读取 `.env`、密钥或凭据；除创建本报告外未写入任何文件。
- 独立性边界：本报告不代表用户批准设计、授权实施、作验收决定，亦不授权 Commit/Push/部署；非阻断项的最终处置由用户决定。
- 复核范围（增量）：`DEL-037`（V1，277 行 / 42442 字节 / SHA-256 `6e20bb5f…3cc7c`）列出的 `HIGH-01`、`HIGH-02`、`MEDIUM-01`～`MEDIUM-04`、`LOW-01`～`LOW-04` 及 `INFO`（验收标准补充）在 `DEL-033`～`DEL-036` V2 中的闭合情况；V2 变更引入的一致性/新问题、测试断言可执行性、治理与范围合规。
- 只读对照基线：HEAD `c21033c`，`git diff --name-only -- frontend CHANGELOG.md` 为空、`git diff --cached --name-only` 为空；业务代码/测试/配置/`CHANGELOG.md` 未修改。
- 历史快照对照：`DEL-037` V1 未修改（哈希与任务下发一致，仍保留迁移前旧路径，见 `DEL-039:10,53`）；`DEL-038` V1 未修改（47 行 / 3141 字节 / `684e5307…bac3a`）。

### 1.1 输入文件实测核对（`wc -l -c` / `sha256sum`）

| 输入 | 实测行数 / 字节 | 实测 SHA-256 | 与任务下发值 | Manifest 记录 | 结论 |
|---|---|---|---|---|---|
| `DEL-033` 决策记录 V2：`.project-execution/stages/2026-12-24_pet-ui-redesign/decisions/STAGE11-1_DECISION_RECORD_PET_UI_REDESIGN_SCOPE_V1.md` | 84 / 6975 | `f9dde7c9673c94e933fcc755cdb215d03c85bfa0cf900471afcc401e3c02e2ae` | 一致 | `MANIFEST.md:240` 一致 | 通过 |
| `DEL-034` 现状调查 V2：`.project-execution/stages/2026-12-24_pet-ui-redesign/discovery/STAGE11-1_DISCOVERY_PET_UI_REDESIGN_V1.md` | 145 / 12168 | `cb24d059edc00e02024c607f99db99d5279d0a4d168ccb155193661129a3e0df` | 一致 | `MANIFEST.md:241` 一致 | 通过 |
| `DEL-035` 设计方案 V2：`.project-execution/stages/2026-12-24_pet-ui-redesign/design/STAGE11-1_DESIGN_PET_UI_REDESIGN_V1.md` | 242 / 27843 | `f433b8bad4de604754c68d8a54a31bb8c91a399b7a557d99a37b0c6f60623375` | 一致 | `MANIFEST.md:242` 一致 | 通过 |
| `DEL-036` 测试计划 V2：`.project-execution/stages/2026-12-24_pet-ui-redesign/test-plans/STAGE11-1_TEST_PLAN_PET_UI_REDESIGN_V1.md` | 273 / 34217 | `b2609c99eb7c9aac741d0d1c66c4e5646f4d09845140432d5384a5f2a3af5913` | 一致 | `MANIFEST.md:243` 一致 | 通过 |
| `DEL-037` 前轮审查报告 V1：`.project-execution/stages/2026-12-24_pet-ui-redesign/review-reports/STAGE11-1_DESIGN_REVIEW_PET_UI_REDESIGN_V1.md` | 277 / 42442 | `6e20bb5feef9d3f3e116bb04f3efc9d0f5c87668d5b10749071453bd46c3cc7c` | 一致 | `MANIFEST.md:246` 一致 | 历史快照未改 |
| Stage 11.1 `MANIFEST.md` | 254 / 18703 | `cc286205d18ef8caf443b37b3462832a711b170895f76d26d070ad0b8112a54f` | 只读对照 | — | 当前 `DEL-040` 为 `NOT_CREATED`（`MANIFEST.md:31,217`） |
| `DEL-038` V1：`decisions/STAGE11-1_DECISION_RECORD_MANIFEST_SPLIT_V1.md` | 47 / 3141 | `684e53078505bf953c576a8f8559eccc7d5a73fc9d9ebea59d2d5c37c25bac3a` | 未改 | `MANIFEST.md:244` 一致 | 通过 |
| `DEL-039` V1：`decisions/STAGE11-1_DECISION_RECORD_ARCHIVE_RENAME_V1.md` | 67 / 4644 | `111c6bba07829ef13f06011c9c7e48920beaf48d6eae075a24a4c4781c1a42e0` | 未改 | `MANIFEST.md:245` 一致 | 通过 |
| 迁移后 Stage 10.1 `MANIFEST.md`：`.project-execution/stages/2026-12-23_pet-e2e-governance/MANIFEST.md` | 879 / 67917 | `5bb405d657f8e356424252cdf7e3f9ff7b9ec01d3e0bcfedd3d002f901b48f8c` | 只读核对 | 32 项证据复算 32/32 一致 | 通过 |
| `BASELINE.md` / `STAGES.md` / 指针 `DELIVERABLE_MANIFEST.md` | 32/2234、17/1681、9 行 | `8cf2ab43…455cd` / 已读 / 已读 | 只读核对 | `BASELINE.md` 哈希与 Stage 10.1 `DEL-030` 锚点一致 | 通过 |

- 实测文件修改时间：`DEL-035` 15:42:15、`DEL-036` 15:42:42、`DEL-033` 15:43（Manifest 15:43）、`DEL-037` 15:28:26；复核期间未观察到并发改动。本报告以当前快照（与任务下发及 Manifest 一致的哈希）为审查对象。

### 1.2 复核范围声明

本轮为同阶段第 2 轮独立设计审查（增量复核），按新版 project-execution 规范仅复核 `DEL-037` 发现闭合情况、V2 变更点及影响面；不重新做全量首次设计审查，不对历史 `DEL-037`/`DEL-038` 快照内容做改写，不修改任何设计/现状/测试计划/决策记录/Manifest/代码/测试/配置。

## 2. 实际执行的只读命令与关键输出摘要

以下均为本轮真实执行的只读命令（未运行任何构建/测试/服务/浏览器；除创建本报告外无写操作）：

| 类别 | 实际命令（示例） | 关键输出摘要（实测） |
|---|---|---|
| 基线/范围 | `git status --short`；`git log -1 --oneline`；`git diff --name-only -- frontend CHANGELOG.md`；`git diff --cached --name-only`；`git status --short --untracked-files=all` | HEAD `c21033c docs(governance): record no-remediation decision`；工作树仅 `.project-execution/` 治理文件变更（Stage 10.1 目录迁移 `D`/`??`、BASELINE/指针 `M`、STAGES/Stage 11.1 产物 `??`）；`frontend`/`CHANGELOG.md` diff 为空；cached 为空 |
| 哈希/行数 | `wc -l -c <6 份输入>`；`sha256sum <6 份输入>`；`stat -c '%y %s %n' <3 份 V2 文档>`；对 `DEL-038/039`、`BASELINE.md`、Stage 10.1 Manifest 复算 | 见 §1.1，全部与任务下发及 Manifest 一致 |
| 源码只读 | `nl -ba frontend/src/components/pet/PetLayer.vue \| sed -n '75,95p;...'`；`grep -nE "44px\|45\.5\|:size=\"44\"\|innerWidth - 68" PetLayer.vue`；`grep -n "shouldLoop\|showSpeech(\|clampPosition\|nudgeOutOfObstacles" PetLayer.vue` | `PetLayer.vue` 2567 行；常量 `:81-85`；`applyTransform():494-498`、`clampPosition():541-549`、`restorePosition():563-581`、`showSpeech/hideSpeech():953-968`、拖拽 clamp `:1314-1315`、`onPointerUp():1320-1356`（`:1348` 赋值、无 x clamp）、视觉副本两处 `68` `:1605,1625`；`:size="44"` `:2100,2124`；CSS 44/45.5 仅 `:2368-2369,2402-2403,2408-2409,2417-2418`；`.pet-host` `v-if="hostVisible"` `:2060`；`hostVisible` `:162-165`；`refreshObstacles` 采集 `.ai-panel, #fab-dock` `:594`；`shouldLoop()` `:1547-1549`；`loop()` 持续调用 `applyTransform()` `:1772`；`triggerVisualPlayfulness` 调用 `:1077,1246` |
| 布局/FAB | `nl -ba frontend/src/layouts/DefaultLayout.vue \| sed -n '160,180p;265,290p;410,435p'`；`nl -ba frontend/src/styles/desktop.css \| sed -n '895,915p'`；`nl -ba frontend/src/components/ai/AiChat.vue \| sed -n '284,310p;420,480p'`；`nl -ba frontend/src/components/markdown/MarkdownToc.vue \| sed -n '86,112p;140,170p'` | `.d-shell` 包裹 `#fab-dock`（`DefaultLayout.vue:169,276`）；基础 `.fab-dock { right:20px; bottom:20px }`（`:420-430`），≤900px `right:12px; bottom:calc(68px + env(...))`（`:432-435`）；桌面 `.d-shell #fab-dock { right:18px; bottom:38px }`（`desktop.css:907`）；`.ai-dock-item{order:10}`、`.ai-fab{width:38px;height:38px}`（`AiChat.vue:426-429,469-471`）；`.md-toc{order:20}`、`.md-toc-fab{width:38px;height:38px}`（`MarkdownToc.vue:143-150`）；因此 dock 宽 38px、桌面 `dock.left = innerWidth-56`，`.pet-launcher` `right: calc(var(--sp-4)+var(--sp-7)+var(--sp-3))`（`PetLayer.vue:2327`，`--sp-4=16`,`--sp-7=32`,`--sp-3=12`，`scales.css:11-17`）→ `launcher.right = innerWidth-60 <= dock.left`，成立（间隙 4px；基础布局 2px；≤900px 10px） |
| Token/门禁 | `nl -ba frontend/scripts/check-ui-tokens.mjs`；`nl -ba frontend/src/styles/tokens/scales.css`、`layout.css`、`components.css`；`grep -n "c-focus-ring" -r frontend/src/styles/`；`nl -ba frontend/package.json \| sed -n '1,20p'`；`nl -ba frontend/src/styles/style.css \| sed -n '1,8p'` | 门禁规则（`check-ui-tokens.mjs:48-72`）：字号 px、字重数字、`border-radius` px、`font` 简写 px、`padding/margin/gap(+后缀)` 含 px（`:60-62`）、裸 `z-index`、`!important`、硬编码 `font-family`/颜色；`package.json:9` build 先跑该脚本；`--sp-1..8`=4..40px、`--fs-3`=13px、`--r-xl`=14px、`--dur-fast`=150ms、`--ease-out`、`--sh-focus`=`0 0 0 2px var(--c-focus-ring)`、`--z-local-2/3`=2/3（`scales.css:11-60,67,70`；`components.css:10,54,70-72`）；`--c-focus-ring` 契约注释 `contract.css:37`，值定义于 `themes/slate/light.css:40` 等主题文件；全局 `*{margin:0;padding:0;box-sizing:border-box}`（`style.css:1-4`） |
| 测试资产只读 | `find frontend/tests/pet -maxdepth 2 -type f \| sort`；`nl -ba frontend/tests/pet/stage10_6/test_stage10_6_visual_interaction_core.py \| sed -n '100,200p'`；`grep -nE "min-width\|font-size\|158\|pet-speech\|45\.5" stage9_2* stage10_2` | 视觉副本测试使用 `window.__petRuntime.setFeatureFlag('visualPlayfulness', true)` + 两次 `pointerdown/up` 触发（`stage10_6...py:124-145`），受 reduced-motion 阻断（`:166-180`）；`PetLayer.vue:1243-1255` `happyJump()` 调用 `triggerVisualPlayfulness('celebrate')`；既有 stage9_2* UI 测试未发现硬编码 44/45.5/pet-speech/158 的样式断言（仅只读 grep，未执行）；未执行任何测试 |
| 治理/清单 | `cat`/`nl` 读取 `STAGES.md`、`BASELINE.md`、`DELIVERABLE_MANIFEST.md`、Stage 10.1 Manifest、`DEL-038`、`DEL-039`；`grep -rn "stage10/stage10-1\|DELIVERABLE_MANIFEST" .project-execution/...`；Python 只读脚本按 Manifest 文本解析 32/7 条锚点并逐文件复算 `sha256/字节/行数` | Stage 10.1 Manifest 32/32 条锚点一致；Stage 11.1 Manifest 7/7 条锚点一致（`DEL-040` 尚未创建，未列入）；`STAGES.md`、`BASELINE.md`、指针文件均指向新目录/新 Manifest；旧路径残留仅见历史快照（`DEL-037`、`DEL-038`）、`DEL-039` 迁移映射与 `docs/stages/...` 历史源路径，以及 Stage 10.1 文档中保留的全局 Manifest 指针引用（指针文件存在） |

## 3. DEL-037 发现逐项闭合核对

| DEL-037 发现 | 闭合结论 | 复核证据与核对说明 |
|---|---|---|
| `HIGH-01` 入口按钮与 AI FAB 对齐前提/断言错误 | **闭合** | `DEL-034:91` 更正为真实桌面布局（`.fab-dock` 基础 `right:20px; bottom:20px`、桌面 `.d-shell #fab-dock { right:18px; bottom:38px }`、AI `order:10` 在 TOC `order:20` 上方、38×38、随 TOC 动态变化），引用 `DefaultLayout.vue:276,420-430`、`desktop.css:907`、`AiChat.vue:428,469-471`、`MarkdownToc.vue:145,149-150`，经源码核对全部一致；`DEL-035:93,160-162` 彻底移除“与 FAB 中心对齐”设计（保持 `bottom: var(--sp-4)` 与既有 right 偏移 `calc(var(--sp-4)+var(--sp-7)+var(--sp-3))`，并明确实施时修正 `PetLayer.vue:2326` 过时注释）；`DEL-036:55,156-163,268` 改为 `font-size:13px`、`bottom`/避让偏移与 `launcher.right <= dock.left` 不重叠断言，不再要求中心 y 对齐。几何验证：`PetLayer.vue:2327` right 偏移 60px，桌面 dock `right:18px`+38px → `dock.left = iw-56`，`iw-60 <= iw-56` 成立（4px 间隙；基础布局 2px；≤900px 10px）。`DEL-033:37`、`DEL-035:11,28,93` 与 `DEL-036:55,268` 无残留旧前提或新矛盾 |
| `HIGH-02` 菜单项 padding 违反 UI token 门禁 | **闭合** | `DEL-035:91,153` 改为 `padding: var(--sp-1) var(--sp-2)`（4px 8px），`DEL-036:55-56,158` 断言 computed padding 4px 8px 并标注验证 HIGH-02；`check-ui-tokens.mjs:60-62` 只匹配 `padding/margin/gap(+后缀)` 值含裸 px，该写法合规。逐项复核设计新增 CSS 属性：`min-width:48px`/`max-width:min(280px, calc(100vw-32px))`/`min-height:30px`/`height:6px`/`outline-offset:4px`/`top:calc(100% + var(--sp-2))`/`max-height:calc(100vh - 16px)` 均不匹配 `:60-62`（且不匹配字号/圆角/z-index/颜色等其它门禁）；`border-radius:var(--r-xl)`、`font-size:var(--fs-3)`、`z-index:var(--z-local-2/3)`、颜色均使用 token；无 `!important`、无硬编码颜色。仅提示 `.pet-live-region` 隐藏样式需避免 `margin:-1px` 等门禁触发写法（见 §4 N-05，非阻断） |
| `MEDIUM-01` 视觉副本第二处 `68` 遗漏 | **闭合** | `DEL-034:49` 明确记录 `:1605-1606` 与 `:1625-1626` 两处 `innerWidth - 68`；`DEL-035:71` 要求两处统一改为 `PET_SIZE + 24`（建议 `visualCopyMaxX()` 公共函数/常量），`DEL-035:79,168` 再次列入同步范围；`DEL-036:50,76,273` 静态检查覆盖两处 `68`。全文件精确 grep：`44/45.5/68` 硬编码仅位于 `PetLayer.vue:81-82`（常量）、`:1605,:1625`（两处 68）、`:2100,:2124`（`:size="44"`）、`:2368-2369,:2402-2403,:2408-2409,:2417-2418`（CSS 尺寸），设计 §5.1（`DEL-035:67-80`）均有对应替换方案，无其他遗漏 |
| `MEDIUM-02` live region 位于 `v-if` 动态节点 | **闭合** | `DEL-035:145` 改为 `.pet-host` 内常驻视觉隐藏 `.pet-live-region`（`role="status" aria-live="polite" aria-atomic="true"`），`showSpeech` 更新文本、`hideSpeech`/超时清空；视觉气泡增加 `aria-hidden="true"`、保留 `pointer-events:none`。结构核验：`.pet-host` 为根节点 `v-if="hostVisible"`（`PetLayer.vue:2060`，`hostVisible` 计算 `:162-165`），不随 `speech` 销毁；原气泡 `v-if="speech"` 在 `:2112`；`showSpeech/hideSpeech` 在 `:953-968`。不改变点击/拖拽命中（`DEL-035:145` 明确）。`DEL-036:56,176-184` TC-007 断言常驻元素属性 + 文本随 `showSpeech` 更新、超时/hideSpeech 清空（可通过菜单“睡觉”`PetLayer.vue:1167-1168` 或等待 3200ms 验证）、`.pet-speech` `aria-hidden`，并在 `DEL-036:184,230` 与 `DEL-035:186` 如实声明“属性/DOM 文本断言不等同真实读屏播报”。仅建议补充隐藏样式 `pointer-events:none` 及避免门禁触发（见 §4 N-05，非阻断） |
| `MEDIUM-03` 测试计划覆盖/可执行性缺口 | **闭合（含非阻断细化建议）** | 逐项核对：① 旧 44px 夹具：`DEL-036:88-89,92` TC-002 使用 `{version:1,x:innerWidth-54,y:320}`（`x/y` 均有限），新 maxX=`iw-74`，断言 `pos.x<=iw-74`、`right<=iw-10`，且 `readSavedPosition()` 要求 x/y 有限（`PetLayer.vue:522-539`），可执行；② TC-004 夹具：`DEL-036:124` 左右边缘均提供完整 `{x,y}`；③ 视觉副本：`DEL-036:75-76,80` 给出 feature flag `visualPlayfulness` + 设定 `visualPlayfulnessIntensity:"low"` + 触发动作（引用 `stage10_6/test_stage10_6_visual_interaction_core.py` 的 `setFeatureFlag` 与触发方式；实测该测试用两次 `pointerdown/up` 触发、`PetLayer.vue:1243-1255` `happyJump()` 调用 `triggerVisualPlayfulness('celebrate')`），不可触发时标 `NOT COVERED`；具体动作未逐字写出，见 N-07（非阻断）；④ 窄视口 `100vw-32`：`DEL-036:108-109,116` 用 CDP `Emulation.setDeviceMetricsOverride` 设 280px，断言 max-width=248px 与左右 ≥12px（几何推导：`clampedLeft∈[12,20]`，right≤268），不可用标 `NOT COVERED`；⑤ 菜单按钮 focus-visible：`DEL-036:176-177,182` 已断言 `box-shadow` 非 none；⑥ 下方空间不足未覆盖：`DEL-036:148,231,266` 三处列明。新断言无新矛盾：TC-006 `launcher.right <= dock.left` 几何成立（见 HIGH-01）；TC-004 箭头公式经代入验证（`arrowX = clamp(centerX-clampedLeft-1, 20, max(20, bubbleW-2-20))`）在正常边界 `pos.x∈[10, iw-74]` 内不会被夹取、误差 0px；CDP 280px 视口可行且已有降级声明 |
| `MEDIUM-04` 并发治理迁移与残留引用 | **闭合（含非阻断文档同步观察）** | `DEL-033:49,79` 已指向 Stage 11.1 独立 `MANIFEST.md`；`DEL-033:71` 已改为 `DEL-033`～`DEL-037` + 后续 `DEL-038`/`DEL-039` 表述，无“5 项”残留；`DEL-039:10,53` 与 `MANIFEST.md:201` 明确历史快照（`DEL-037`/`DEL-038`）旧路径保留不改写，二者哈希未变；`STAGES.md` 指向 `2026-12-23_pet-e2e-governance/` 与 `2026-12-24_pet-ui-redesign/`；`BASELINE.md` 哈希 `8cf2ab43…455cd` 与 Stage 10.1 Manifest `DEL-030` 锚点一致；Stage 10.1 Manifest 32 项锚点复算 32/32 一致；Stage 11.1 Manifest 7 项锚点复算 7/7 一致。残留非阻断项：`DEL-033:50` 授权文本仅写 `STAGE11-1_DESIGN_REVIEW_PET_UI_REDESIGN_V1.md`，未含本轮 `..._DELTA_V1.md`（但 `MANIFEST.md:31,212` 已登记 `DEL-040` 且本轮由用户明确授权）；`DEL-033:6,12` 首屏状态措辞未同步 V2/增量复核；`MANIFEST.md:237` “修订与复核未完成”措辞略滞后；Stage 10.1 文档仍保留全局 Manifest 指针引用（指针文件 `DELIVERABLE_MANIFEST.md` 存在且可解析）。均不影响设计与治理有效性，见 N-01/N-02 |
| `LOW-01` TC-005 阈值/高度估算 | **闭合** | `DEL-036:140` 修正为 `needAbove = bubbleH + 20`、`pos.y=84` 时需 `bubbleH > 64px`，2 行约 59.6px 不触发、≥3 行约 80px 才翻转；`DEL-036:109` 单行高改为 `13×1.6 + 16 + 2 ≈ 38.8px`（允许 1–2px 误差）；与设计 `G=8,M=12`（`DEL-035:130-133`）一致 |
| `LOW-02` 箭头 inset 未计半宽与 1px 边框偏移 | **闭合** | `DEL-035:70` `SPEECH_ARROW_INSET=20`；`DEL-035:132` 公式 `centerX - clampedLeft - 1` 与上界 `bubbleW - 2 - ARROW`；`DEL-035:140` 说明 14px 圆角 + 8×8 旋转半对角线 ≈6px；`DEL-036:125` TC-004 断言“补偿 1px 边框后误差 ≤1px，箭头中心落在左右 `ARROW=20px` inset 内”。数学核对：未夹取时 `arrow center = clampedLeft + 1 + arrowX = centerX`（误差 0）；左边缘夹取时 `clampedLeft=12`、`centerX≥42`（pet x≥10）且 `centerX<12+bubbleW/2`，故 raw 值 `centerX-13≥29≥20`，上限方面 `12+w/2-1 ≤ w-22 ⇔ w≥42`（而 `bubbleW≥48`）故上限不触发；右边缘夹取时 `clampedLeft=iw-12-w`、`centerX≤iw-42`，raw 值 `centerX-iw+w+11 ≤ w-31`（≤ 上限 `w-22`），且夹取条件 `centerX>iw-12-w/2` 保证 raw `> w/2-1 ≥ 23 ≥ 20`，误差 ≤1px 成立 |
| `LOW-03` 整数测量/异步竞态/顺序 | **闭合** | `DEL-035:129` 改为 `getBoundingClientRect()` 浮点宽高（或 `Math.ceil`）、异步回调校验 `speech.value` 仍为对应文案、每次 `showSpeech` 前重置 `speechLayout`、resize 先 `clampPosition()` 再清空/重测重算；`DEL-036:77,109,113` 容差（0.5px / 1–2px）与滚动宽度断言相应调整 |
| `LOW-04` 单一 hook 与引用精度 | **闭合** | `DEL-035:138` 明确 `applyTransform()` 作为所有位置写入的唯一后置点并点名核对 `PetLayer.vue:1348`；实测 `shouldLoop()` 在启用且页面可见时持续为真（`:1547-1549`），`loop()` 每帧调用 `applyTransform()`（`:1772`），该分支可保持同步（建议实施时显式补调用或注释，见 N-05 之外不阻断）；`DEL-035:80` 已更正为 `restorePosition()` 内联 `clamp(saved.x/y)`（`:563-581`）与 `onWindowResize` 复用 `clampPosition()`（`:1780-1787`）；`DEL-035:146` 已更正 `--c-focus-ring` 契约 `tokens/contract.css:37`、取值 `themes/slate/light.css:40`，经核对一致 |
| `INFO` 验收标准补充 | **已处理（与非阻断阈值观察）** | `DEL-035:188-193` 新增“验收标准（用户验收条件）”：授权文件范围、`npm run build` 通过、TC-001～TC-009 真实证据、INV-001～INV-004 真实浏览器验证、1280×800 视觉条件、人工视觉验收；与 `DEL-036:257-262` 验收/完成条件一致。观察：`DEL-035:192` 最长本地文案“不窄于约 160px”vs `DEL-036:109` 仅断言 `width > 56`，建议对齐阈值（N-06，非阻断） |

**闭合统计：** `DEL-037` 11 项（2 HIGH + 4 MEDIUM + 4 LOW + 1 INFO）全部闭合/已处理；未发现未闭合的阻断项。

## 4. 新发现（本轮，全部为 NON-BLOCKING）

未发现 `BLOCKING` 新问题（无正确性/可执行性阻断、无授权或治理违规、无范围越权）。以下为非阻断观察项，交用户决定是否在实施前顺手处理：

### N-01（NON-BLOCKING｜治理文档同步）`DEL-033` 授权文本/首屏状态与本轮 `DEL-040` 增量复核未完全同步

- 证据：`DEL-033:50` 仅允许 Reviewer 新建 `STAGE11-1_DESIGN_REVIEW_PET_UI_REDESIGN_V1.md`；`MANIFEST.md:31,212` 已登记 `DEL-040` 路径 `..._DELTA_V1.md` 且本轮由用户明确授权，写入有据；`DEL-033:6,12` 首屏仍写“已产出并完成独立设计审查…设计仍需独立审查确认边界与测试可验证性”，未体现 V2 修订与增量复核状态（`DEL-033:22,84` 元数据/变更记录为 V2）；`MANIFEST.md:237` “设计 V2 修订与复核未完成”措辞略滞后（修订已完成，待复核）；`DEL-036:19` 文档状态 `IN_PROGRESS` 与 `MANIFEST.md:121` `UNDER_REVIEW` 不同；`MANIFEST.md:98,122` 的 `Depends On` 仍为 V1（按历史依赖基线可接受）。
- 建议：由 Maintainer 在登记本报告时顺带更新首屏状态/措辞（是否修订 `DEL-033` 至 V3 或加注由用户决定）；不构成授权缺口（本轮任务与 Manifest 已明确登记）。

### N-02（NON-BLOCKING｜治理文档精度）Stage 10.1 文档中全局 Manifest 指针引用保留与 `DEL-039` 表述

- 证据：`DEL-039:59,66` 称阶段内文档旧路径引用已替换（除历史快照与 `docs/stages/...` 外无残留）；实测 `2026-12-23_pet-e2e-governance/` 内 `baseline/STAGE10-1_BASELINE_DELIVERABLES_V1.md:20` 及若干 `decisions/*` 的 `Related Deliverables` 仍引用 `.project-execution/project-management/DELIVERABLE_MANIFEST.md`。该引用指向拆分后保留的指针文件（`DELIVERABLE_MANIFEST.md:1-9`），可正常解析，且 `DEL-039:47`/`DEL-038` 明确保留指针避免断链；硬编码旧目录路径（`stage10/stage10-1`）的残留实测仅位于 `STAGE10-1_DECISION_RECORD_ARTIFACT_MIGRATION_V1.md`（历史迁移表 `docs/stages/...`）、Stage 10.1 Manifest 迁移说明与历史快照。
- 建议：如需绝对精确，可在 `DEL-039` 后续版本补充“指向全局 Manifest 指针文件的引用按指针设计保留”；不影响 32/32 哈希一致性与基线有效性。

### N-03（NON-BLOCKING｜测试边界澄清）TC-002 拖拽至边缘后的严格边界断言与既有拖拽越界/慢速释放行为存在歧义

- 证据：`DEL-036:88-89,92` 要求拖拽到视口边缘释放后“稳定后”满足 `left>=10`、`right<=innerWidth-10`；源码 `PetLayer.vue:1314-1315` 拖拽允许横向 `-20 .. innerWidth-PET_W+20`（既有越界余量）；`onPointerUp()` `:1337-1353` 在速度 ≤260 且落在地面时仅置 `pos.y = bounds().maxY`，不重新 clamp x；x 仅在 thrown 分支（`:1665-1677`）或 `#fab-dock` 障碍避让（`:594,1727`）时收敛。若测试以慢速分步拖拽至左边缘后释放，x 可停在 `-20`，该断言可能失败；若以高速度/抛掷释放（自动化常见）则进入 thrown 分支可通过。
- 建议：在 TC-002 执行步骤明确“以高速度释放触发 thrown”或“先在释放后触发一次 resize/等待 thrown 收敛再断言”，或说明该既有拖拽越界行为不在本轮范围、仅对 resize/抛掷后断言严格边界。属测试编写澄清，不改变设计与不变量。

### N-04（NON-BLOCKING｜文档估算/测试文案精度）气泡文案字数估算与随机文案选择

- 证据：`DEL-035:114` 将 `喵——！` 列为“1–2 字（约 13–26px + padding/border = 39–52px）”，但该示例为 4 个全角字符（喵/—/—/！），按 13px 估算约 52+26=78px；`DEL-036:105` 将 `在的在的，我一直在这儿。` 称为“约 11 字”（实际 12 个字符）；TC-003 点击触发的 `TOUCH_LINES` 为 `pick()` 随机选择（`PetLayer.vue:95-101,1182`）。
- 说明：实测 5 条 `TOUCH_LINES` 均为 10–12 个字符，估算宽约 156–182px，均满足 `width > 56` 且单行，因此 TC-003 断言不受随机选择影响；仅为文档估算/措辞精度问题。
- 建议：修正 `DEL-035:114` 示例或估值；TC-003 明确读取实际渲染文案并对其测量（不假定固定某条），`约 11 字` 改为“约 10–12 字”。

### N-05（NON-BLOCKING｜实现提示）live region 隐藏样式、动画关键帧与少量非 token 字面值

- 证据：`DEL-035:145` 仅称 `.pet-live-region`“样式视觉隐藏不占布局”，未给出具体 CSS；`check-ui-tokens.mjs:60-62` 会拦截间距属性中的裸 px（常见 sr-only 写法 `margin:-1px`/`padding:1px` 会触发门禁）；`DEL-035:145` 要求点击/拖拽命中不变，但未写明隐藏元素 `pointer-events:none`；`DEL-035:108` 使用 `animation: pet-speech-fade …` 未列出 `@keyframes` 定义；`DEL-035:153` `line-height: 1.4` 非现有 token（`--lh-tight:1.35`/`--lh-base:1.6`），该属性不在门禁扫描项内故不阻断；`DEL-035:138` 对 `PetLayer.vue:1348` 仍给出“补调用或依赖既有 loop”二选一措辞（实测 `loop()` 持续运行，`:1547-1549,1772`）。
- 建议：设计或实施说明补充：sr-only 采用 `position:absolute; width:1px; height:1px; overflow:hidden; clip-path:inset(50%); white-space:nowrap; border:0; pointer-events:none;`（避免 `margin/padding` 裸 px）；补 `@keyframes pet-speech-fade { from{opacity:0} to{opacity:1} }`；`line-height` 可选用现有 token 或注明理由；`onPointerUp` 落地分支可显式调用一次 `applyTransform()` 以消除歧义。

### N-06（NON-BLOCKING｜验收与测试阈值对齐）最长本地文案宽度验收阈值 vs TC-003 断言

- 证据：`DEL-035:192` 验收标准要求“当前最长本地文案单行不窄于约 160px”；`DEL-036:109,113` TC-003 仅断言中等文案 `width > 56`、单行；`DEL-035:178` 摘要写“宽约 160–180px，>56px 且 <280”。
- 建议：在 TC-003 增加实测阈值（如 `width >= 150px` 或 `width > 140px`，允许字体差异），或明确该数值由人工视觉验收覆盖，避免“自动化通过但验收标准无对应证据”。

### N-07（NON-BLOCKING｜测试步骤具体度）视觉副本子用例未写出具体触发动作

- 证据：`DEL-036:75` 写“并触发可播放动作/事件，可沿用该测试的触发方式”，引用 `stage10_6/test_stage10_6_visual_interaction_core.py`；实测该测试（`:124-145`）通过 `window.__petRuntime.setFeatureFlag('visualPlayfulness', true)` 后派发两次 `pointerdown/pointerup` 触发 `happyJump()`（`PetLayer.vue:1243-1255` → `triggerVisualPlayfulness('celebrate')`），且 reduced-motion 下不触发（`stage10_6...py:166-180`，`PetLayer.vue:1583-1593`）。
- 建议：在 TC-001 执行步骤中直接写明该动作序列（或明确沿用该测试的函数/步骤），降低实施歧义；已有 `NOT COVERED` 降级声明（`DEL-036:76,80`）充足。

## 5. 一致性、版本与范围合规核对

- **版本/变更记录一致**：`DEL-033` 元数据 V2 + 变更记录（`:22,81-84`）；`DEL-034` V2 + 变更记录（`:15,142-145`）；`DEL-035` 标题/元数据 V2 + 变更记录（`:1,15,239-242`）；`DEL-036` 标题/元数据 V2 + 变更记录（`:1,15,26,270-273`）；`DEL-037` 保持 V1 未改（哈希一致）；`DEL-038`/`DEL-039` V1；`MANIFEST.md:24-31` 汇总与详情一致，`DEL-040` 为 V1 `NOT_CREATED`（待本报告创建后由 Maintainer 登记）。
- **首屏摘要**：四份 V2 文档均含首屏摘要，核心方向（64px、气泡自适应、不强行对齐 FAB、菜单/设置/入口字号、未批准/未授权）与正文一致；`DEL-033:6,12` 状态措辞滞后见 N-01（非阻断）。
- **与源码事实一致**：`DEL-034:49,91-92`、`DEL-035:67-80,129-140,146,153,161-162,168`、`DEL-036:88-89,109,124-125,140-148,158-163,176-184` 的源码行号/常量/CSS 规则经逐项对照 HEAD `c21033c` 实测成立（详见 §2、§3）；未发现与源码不符的事实性错误（仅 N-04 估算精度）。
- **测试计划未暗示已执行**：`DEL-036:6,19,61,259`、`MANIFEST.md:129,231` 均明确“未执行任何测试”；所有用例状态 `PLANNED`；未发现虚构命令/结果。
- **范围合规**：`git diff --name-only -- frontend CHANGELOG.md` 为空、`git diff --cached --name-only` 为空；工作树改动全部位于 `.project-execution/` 治理产物（Stage 10.1 目录迁移 + Stage 11.1 文档/Manifest/BASELINE/STAGES/指针）；业务代码/测试/配置/`CHANGELOG.md` 未修改；本 Reviewer 仅新建本报告文件。
- **设计未批准/实施未授权声明**：`DEL-035:6,19,225`、`DEL-036:6,19,262`、`DEL-033:6,60`、`MANIFEST.md:7-8,231,237` 均明确标注；本报告再次声明。

## 6. 总体结论

**PASS（增量复核通过）**

理由：

1. `DEL-037` 全部阻断/非阻断发现已闭合：`HIGH-01`（FAB 事实与入口按钮方案/测试断言）、`HIGH-02`（菜单 padding token 合规及新增 CSS 属性门禁安全）、`MEDIUM-01`（两处 `68` 统一替换与静态检查）、`MEDIUM-02`（常驻 live region + 视觉气泡 `aria-hidden` 与证明边界）、`MEDIUM-03`（旧位置夹具、完整 `x/y`、视觉副本触发与降级、窄视口 `100vw-32px`、菜单按钮焦点、下方空间不足未覆盖）、`MEDIUM-04`（`DEL-033` 引用、历史快照保留、跨阶段哈希/索引一致）均经证据核对成立；`LOW-01`～`LOW-04` 与 `INFO` 亦已处理。
2. V2 变更未引入新的 `BLOCKING` 缺陷：核心几何公式（水平收拢、箭头 1px 边框补偿与 20px inset、垂直翻转 `bubbleH>64px`、箭头误差 ≤1px）经代入与边界推导成立；TC-006 `launcher.right <= dock.left` 在桌面/基础/窄屏三套 `.fab-dock` 规则下均成立；Token 门禁下设计新增 CSS 属性均不会触发检查；治理哈希/路径/版本一致，范围限于治理产物。
3. 仅剩 7 项 `NON-BLOCKING` 观察项（N-01～N-07：治理/文档状态同步、估算精度、测试边界澄清、隐藏样式/关键帧提示、验收阈值对齐、视觉副本触发步骤具体度），均不影响设计可实施性与阻断判定，按新版规范交用户决定是否在实施前顺手处理，不进入下一轮无限复核循环。

**本结论仅表示 `DEL-040` 增量设计复核通过，不表示设计已获用户批准或实施已获授权；是否批准设计并授权实施由用户决定。**

## 7. 强制声明

- 本复核为**静态只读核对**，未执行构建、测试、服务启动、浏览器/数据库验证；所有运行时尺寸、像素、读屏播报等运行时结论仍为 `UNKNOWN`，需实施授权后由真实浏览器验证。
- 本报告的 `PASS`（增量复核通过）**不等于**用户设计批准、实施授权、验收、基线冻结或 Commit/Push/部署授权；设计尚未获用户批准，实施尚未授权。
- 除本报告文件 `review-reports/STAGE11-1_DESIGN_REVIEW_PET_UI_REDESIGN_DELTA_V1.md` 外，本次复核未修改任何设计/现状/测试计划/决策记录/Manifest/历史文档/代码/测试/配置；`DEL-040` 的 Manifest 条目状态、路径、行数/字节/哈希更新由 Maintainer 按其授权另行登记。
- 本报告依据的审查快照为 2026-12-24 当前工作树文件（哈希见 §1.1）；若后续文档再次变更，需重新核对差异与受影响项。

# INDEPENDENT IMPLEMENTATION REVIEW / 独立实施审查报告（Stage 11.1 桌宠 UI 重设计）

> Deliverable ID：`DEL-044`（V2）
> Stage ID：`stage11-1` / Task ID：`TASK-001`
> 审查日期：2026-12-24（V2 第 2 轮独立增量复审；V1 初始审查快照保留于 §1～§9）
> 审查对象：Stage 11.1 桌宠 UI 重设计实施改动（`PetLayer.vue`、新增 UI 测试、`CHANGELOG.md`）及对应设计/测试计划/授权/实施报告/测试报告/Manifest
> 授权依据：`DEL-041`（`DEC-20261224-011`，设计 V2 批准与实施授权）及任务书明确的独立实施审查/增量复审覆盖
> 总体结论（V2 复审后）：**PASS（通过；V1 唯一阻断项 `B-01` 已闭合，N-01/N-04/N-05/N-06/N-07 已闭合，N-08 docstring 已修复；无新阻断；残余非阻断项见 §10）**
> 状态声明：本报告为**静态只读独立实施审查/增量复审**，未执行任何测试/构建；`DEL-043` V2 的 26/26、52/52 与构建 PASS 为 Maintainer 自验证记录，非独立验证；本结论不构成用户验收、设计批准、整改批准、基线冻结或 Commit/Push/部署授权。
>
> 版本说明：§1～§9 为 V1（CONDITIONAL PASS）审查发现记录，按要求原样保留；V2 第 2 轮增量复审的输入核对、B-01/N 项闭合结论与新发现见 §10，最终结论以顶部 V2 元数据与 §10 为准。

## 1. 审查元数据、独立性与范围

- 执行者：独立 Agent Reviewer（独立 Agent 实例，由父 Agent 独立调用）；与编写 `DEL-033`～`DEL-043` 的 Maintainer/Designer/Implementer 为不同 Agent 实例，未参与任何设计、实施、测试脚本或报告编写。
- 执行方式：独立静态只读核对；仅使用只读命令（`git status/log/diff/show/numstat`、`wc`、`sha256sum`、`find`、`grep`、`nl`、`sed` 及文件读取）核对文件、哈希、源码、diff、测试脚本与治理产物；未运行构建、测试、Vite、Chrome 或数据库，未读取 `.env`、密钥或凭据；除新建本报告文件外未写入任何文件。
- 独立性边界：本报告的 `CONDITIONAL PASS` 仅表示独立实施审查结论，不代表用户验收、设计批准、整改批准或 Commit/Push/部署授权；`B-01` 与各非阻断项的处置由用户/Maintainer 按治理流程决定。
- 审查范围：对照 `DEL-035` V2 与 `DEL-041` 授权范围，核对 `PetLayer.vue` 实际改动、新增测试 `stage11_1/test_stage11_1_pet_ui.py`、`CHANGELOG.md`、工作树范围与治理产物（`DEL-036` V3、`DEL-040`、`DEL-041`、`DEL-042`、`DEL-043`、Stage 11.1 `MANIFEST.md`、基线治理迁移的只读对照）。

### 1.1 输入文件实测核对（`wc -l -c` / `sha256sum`）

| 输入 | 实测行数 / 字节 | 实测 SHA-256 | 对照结论 |
|---|---|---|---|
| `DEL-035` V2 设计：`.project-execution/stages/2026-12-24_pet-ui-redesign/design/STAGE11-1_DESIGN_PET_UI_REDESIGN_V1.md` | 242 / 27843 | `f433b8bad4de604754c68d8a54a31bb8c91a399b7a557d99a37b0c6f60623375` | 与任务下发及 `MANIFEST.md:342` 一致 |
| `DEL-036` V3 测试计划：`.../test-plans/STAGE11-1_TEST_PLAN_PET_UI_REDESIGN_V1.md` | 274 / 35465 | `707fd71940d4a39da15a79463c09b0060fa8fd848041bbcdd125ffb9ca7b4209` | 与任务下发及 `MANIFEST.md:343` 一致 |
| `DEL-040` V1 增量设计复核：`.../review-reports/STAGE11-1_DESIGN_REVIEW_PET_UI_REDESIGN_DELTA_V1.md` | 139 / 32041 | `146cefe7d3d6fade51cc1d68712104ff0002733630ac009cab7fc79b3f4f744d` | 与 `MANIFEST.md:346` 一致 |
| `DEL-041` V1 实施授权：`.../decisions/STAGE11-1_DECISION_RECORD_IMPLEMENTATION_AUTHORIZATION_V1.md` | 52 / 3662 | `a250c27298915202acfbd999315cb2ae698293c94efe1752fb322d286e734047` | 与任务下发及 `MANIFEST.md:349` 一致 |
| `DEL-042` V1 实施报告：`.../implementation-reports/STAGE11-1_IMPLEMENTATION_REPORT_PET_UI_REDESIGN_V1.md` | 93 / 8905 | `c5b6b176ab6cbbd8917685cc1b9c1b9cc1946a1717bfe0a0a14fbba786d139a2` | 与任务下发及 `MANIFEST.md:348` 一致 |
| `DEL-043` V1 测试报告：`.../test-reports/STAGE11-1_TEST_REPORT_PET_UI_REDESIGN_V1.md` | 103 / 8891 | `b40e14e4ebb0a635d9f4907fb8813fd179ba89cd7862ecabc654a45311972bbf` | 与任务下发及 `MANIFEST.md:347` 一致 |
| `PetLayer.vue`：`frontend/src/components/pet/PetLayer.vue` | 2698 / 90046 | `282027009a71c8e9c83ffeedd33f55050f97fc71ba43706f31552ad6e028324b` | 与任务下发、`DEL-042:28`、`DEL-043:21` 一致 |
| 新增测试：`frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py` | 567 / 37373 | `53cfbfd228d887498ab729810e69fa7c6008c8c8dedcc56b17c45e86072073e9` | 与任务下发、`DEL-042:29`、`DEL-043:30` 一致 |
| `CHANGELOG.md` | 5961 / 1065632 | `053bbfd417a3d2c289092a53a20ae258001efec4c9adb7818cadeab1f449cfb3` | 与任务下发及 `DEL-042:30` 一致 |
| Stage 11.1 `MANIFEST.md`（本报告创建前只读快照） | 358 / 26470 | `b6354038c7a0be578dab274fc6e0a86258f9b051b63b722da21252d7497194b3` | `DEL-044` 为 `NOT_CREATED`（`:35,317`）；`DEL-033`～`DEL-043` 登记状态/路径见 §6 |
| 其他 Manifest 锚点复核：`DEL-033` / `DEL-034` / `DEL-037` / `DEL-038` / `DEL-039` | 84/6975、145/12168、277/42442、47/3141、67/4644 | `f9dde7c9…02e2ae`、`cb24d059…3e0df`、`6e20bb5f…3cc7c`、`684e5307…bac3a`、`111c6bba…42e0` | 与 `MANIFEST.md:340-350` 全部一致 |

- 工作树盘点：`git status --porcelain=v1` 业务跟踪改动仅 `M frontend/src/components/pet/PetLayer.vue`、`M CHANGELOG.md`；未跟踪业务文件仅 `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`；其余为 `.project-execution/` 治理迁移（Stage 10.1 目录重命名/迁移、`BASELINE.md`/指针更新、`STAGES.md`、Stage 11.1 产物）与既有任务授权一致。

## 2. 本轮实际执行的只读命令与关键输出摘要

| 类别 | 实际命令（示例） | 关键输出摘要（实测） |
|---|---|---|
| Git 基线/范围 | `git status --porcelain=v1`；`git log --oneline -3`；`git rev-parse --abbrev-ref HEAD; git rev-parse HEAD`；`git diff --stat`；`git diff --name-only -- frontend CHANGELOG.md`；`git diff --cached --name-only`；`git diff --numstat -- frontend/src/components/pet/PetLayer.vue CHANGELOG.md` | 分支 `main`；HEAD `c21033c4cc221bb9d84fc08913131179e8ca1f97`（`docs(governance): record no-remediation decision`）；业务 diff 仅 `PetLayer.vue`（+174/-43）与 `CHANGELOG.md`（+8/-0）；未跟踪新增测试 1 个；cached 为空；既有测试无 M/D |
| 哈希/行数 | `for f in <10 份输入>; do wc -l < "$f"; wc -c < "$f"; sha256sum "$f"; done`；`find frontend/tests/pet -maxdepth 3 -type f` | 见 §1.1，全部与任务下发/Manifest 一致；`stage11_1/test_stage11_1_pet_ui.py` 为唯一新增测试 |
| 源码 diff/只读 | `git diff -- frontend/src/components/pet/PetLayer.vue`；`nl -ba PetLayer.vue \| sed -n '70,110p;470,620p;940,1060p;1115,1118p;1238,1335p;1380,1450p;1650,1730p;1840,1880p;2125,2270p;2395,2470p;2555,2698p'`；`grep -nE "44\|45\.5\|innerWidth - 68\|align-left\|align-right\|\.cls\b\|cls:" PetLayer.vue`；`grep -n visualCopyMaxX PetLayer.vue` | 旧 `44/45.5/68/align-left/align-right/cls` 无残留；`PET_SIZE=64`/`PET_W=PET_SIZE`/`PET_H=PET_SIZE`（`:81-83`）；`visualCopyMaxX()` 定义 `:1668` + 两处使用 `:1682,1702`；`applyTransform` `:509-514`；`showSpeech/hideSpeech` `:1018-1040`；`onPointerUp` `:1419-1426`；`onWindowResize` `:1857-1865`；模板 live region `:2140`、气泡 `:2192-2198`、Pet2D `:2180,2210`；CSS `:2405-2697` |
| 测试脚本只读 | `Read` 全文 567 行；`grep -nE "check\(\|trigger_speech\|inject_text_and_resize\|set_metrics\|moodAfterDouble\|sleep\(" test_stage11_1_pet_ui.py`；`grep -c "^\s*check("` | 22 个静态 `check()` 调用点（TC-004 循环执行 2 次 → 运行时 23 断言）；真实临时 Vite（`FRONTEND/node_modules/.bin/vite`）+ 无头 Chrome CDP + websockets；mock 仅 `MOCK` 中登录/设置/位置/feature flag localStorage 与 `/api/*` fetch 夹具 |
| 既有测试/资产 | `grep -rnE "align-left\|align-right\|pet-speech\|158px\|45\.5\|:size=\"44\"\|--fs-1" frontend/tests/pet --include="*.py" --include="*.js"`；`sed -n '40,100p' frontend/tests/pet/run_pet_tests.py`；`grep -c "TestCase(" frontend/tests/pet/run_pet_tests.py` | 既有测试中无旧尺寸/对齐类断言依赖；`run_pet_tests.py` 既有 23 个 TestCase，未登记 `stage11_1`（新增测试为独立脚本，报告已如实以独立命令记录） |
| Token/构建配置只读 | `grep -n "check-ui-tokens\|vue-tsc\|vite build\|\"build\"" frontend/package.json`；`sed -n '45,80p' frontend/scripts/check-ui-tokens.mjs` | `package.json:9` build = token 门禁 + `vue-tsc --noEmit` + `vite build`；新增 CSS 未命中门禁规则（间距/字号/圆角/裸 z-index/!important） |
| 治理/清单只读 | `Read` `DEL-035/036/040/041/042/043`、`MANIFEST.md`；`grep -n "尚未登记\|当前仅处于设计阶段\|不包含修改\|实施未授权\|待用户设计批准\|待登记\|实施改动待授权\|增量复核待执行" MANIFEST.md test-plan` | Manifest 哈希/路径一致；发现 stale 措辞见 §6 与 `N-09` |

- 本轮**未执行**任何构建/测试命令（`npm run build`、`python3 frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`、`run_pet_tests.py` 均未运行），未启动/停止 Vite、Chrome、服务或数据库。

## 3. 实现与设计/授权符合性核对（`DEL-035` V2 / `DEL-041`）

| 设计要求 | 实测实现证据 | 结论 |
|---|---|---|
| `PET_SIZE=64` 单一尺寸源；`PET_W/PET_H=PET_SIZE`；`EDGE_PAD/TOP_SAFE/GRAVITY` 不变 | `PetLayer.vue:81-91`；`bounds():500-507`；`onPointerMove` `:1386-1387`；无 44/45.5/68 残留（全文件 grep 为空） | 符合 |
| `--pet-size` 注入 `.pet-host`；`.pet`/`.pet-canvas`/视觉副本/副本 Canvas/`Pet2D` 两处 `:size` 同步；阴影 32×6 | `petHostStyle` `:189`、模板 `:2139`；CSS `:2464-2519`；模板 `:2180,2210` | 符合 |
| 视觉副本两处 `68` 统一为 `PET_SIZE+24`（`visualCopyMaxX()`） | `:84` `VISUAL_COPY_RIGHT_MARGIN=24`；`:1668-1670`；`:1682,1702` 两处调用；静态 grep count=3（定义+2 处） | 符合 |
| 气泡样式契约：`max-content`、`min-width:48px`、`max-width:min(280px, calc(100vw - 32px))`、`height:auto`、padding 8×12、13px/1.6、`overflow-wrap:anywhere`、`word-break:normal`、`line-break:strict`、14px 圆角、`pointer-events:none`、z-local-3、translateX+shift 变量、`pet-speech-fade` 150ms 淡入 | `:2526-2579`；与 `DEL-035:99-108` 逐项一致 | 符合 |
| 翻转态 `.is-below`：`bottom:auto; top:calc(100% + var(--sp-2))`；箭头 `::after` 8×8、`left:var(--pet-speech-arrow-x,50%)`、下方态改为上/左边框；移除 `.align-left/.align-right` 与 `speech.cls` | `:182`（`speech` 类型 `{text}`）、`:2192-2198`、CSS `:2526-2575`；grep 无 align/cls 残留 | 符合 |
| `reduced-motion` 下 `.pet-speech { animation: none }` | `:2689-2697` | 符合 |
| 布局测量：`getBoundingClientRect()` 浮点宽高、`nextTick` 后测量、`speechLayoutRequest` 与当前文案双重过期校验、`showSpeech` 前重置 layout/metrics | `:343-347`、`:969-1016`、`:1018-1030`；`hideSpeech` 递增 request 并清空 `:1033-1040`；unmount 递增 `:2121` | 符合（测量失败 fallback 见 `N-01`） |
| 定位公式：`shiftX`（`M=12` clamp）、`arrowX`（`SPEECH_ARROW_INSET=20`、`-1` 边框补偿、上界 `bubbleW-2-20`）、垂直翻转 `needAbove=bubbleH+8+12` 与 `below` 条件 | `:85-88`、`:975-998`；与 `DEL-035:130-140` 公式逐项一致（含极小视口选空间较大侧） | 符合 |
| `applyTransform()` 为唯一位置后置点，用缓存尺寸纯算术重算；`onPointerUp` 落地分支补调用；`onWindowResize` 先 `clampPosition()` 后重测 | `:509-514`、`:1419-1426`、`:1857-1865`；`loop()` `:1849` 持续调用（`shouldLoop()::1547-1549` 既有） | 符合（resize 瞬时旧尺寸见 `N-03`） |
| 常驻 live region（`.pet-host` 内 `role=status aria-live=polite aria-atomic=true`，视觉隐藏不占布局，无裸 px 间距）；视觉气泡 `aria-hidden=true`；`showSpeech` 更新、`hideSpeech`/超时清空 | `:2140`、`:1023-1029,1037-1038`、CSS `:2410-2421`（`clip-path: inset(50%)`、`pointer-events:none`、无 margin/padding 裸 px） | 符合（同文案重复播报见 `N-04`） |
| `.pet:focus-visible` 可见焦点（outline `--c-focus-ring` 2px、offset 4px、radius `--r-xl`）；菜单按钮 focus-visible `box-shadow: var(--sh-focus)` | `:2479-2483`、`:2616-2619` | 符合 |
| 菜单 13px、min-width 172px、padding `var(--sp-1) var(--sp-2)`、min-height 30px、max-height `calc(100vh - 16px)`、`overflow-y:auto`、`overscroll-behavior:contain` | `:2582-2619` | 符合（`line-height` 用 `--lh-tight` 替代设计字面 1.4，见 `N-10`） |
| 设置分组标题 13px、说明/备注 12px；420px 弹窗与既有控件/文案语义不变 | `:2666-2687`；模板设置区块未改动 | 符合 |
| 入口按钮 13px、`height: var(--ctl-md)`、`bottom: var(--sp-4)`、原右侧避让偏移不变、不对齐动态 FAB；修正旧注释 | `:2424-2454`（`font-size: var(--fs-3)`、注释已更新） | 符合 |
| `.pet` 提升 `--z-local-2` 高于视觉副本 `--z-local-1`；不改 `--z-pet`/`--z-context-menu` | `:2471`；`.pet-layer` `:2458-2461`；`.pet-visual-copy` `:2512`；`.pet-menu` `:2584` 未改 | 符合 |
| 不改变既有交互/事件/AI/隐私/行为/物理参数（`GRAVITY` 等）、持久化 key/格式、Pet2D、后端/配置/依赖 | diff 仅 `PetLayer.vue` 上述 UI/几何/可访问性改动与 `CHANGELOG.md`；`GRAVITY` `:91` 与事件/物理代码未改；无 `pet2d`/配置/`package.json`/lockfile diff | 符合 |

- 设计→实现未发现功能遗漏或越权改动；实现与 `DEL-035` V2 核心契约一致，非阻断偏差/边界项见 §7。

## 4. 测试资产有效性核对（静态审查，未执行）

### 4.1 测试载体与真实浏览器证据能力

- 测试脚本 `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py` 在 `main()` 中真实启动 `FRONTEND/node_modules/.bin/vite --host 127.0.0.1 --port <随机> --strictPort`，等待 HTTP 后启动无头 Chrome（`--headless=new --remote-debugging-port`，独立临时 `--user-data-dir`），通过 websockets 连接 CDP（`Runtime/Page/Emulation/Input`），真实加载 `/`；退出时终止进程并清理临时目录（`:527-563`）。非 mock UI 组件、非 jsdom 替代。
- `MOCK` 仅注入测试登录/设置/位置/feature flag localStorage 与 `window.fetch` 的 `/api/*` 夹具（userinfo/tree/tasks/share 等，`:37-67`），副作用仅收集 `__unhandled`；不替换 Vue/Pet2D/PetLayer 逻辑或 DOM 断言。
- 证明边界声明：`DEL-043:79-90` 与测试注释如实说明 DOM 文本注入仅验证 CSS 布局与 resize 重测、280px Emulation 在桌面路由加载后切换（避免 ≤900px reload 进入移动 `/m`）、CDP Tab 建立键盘模态、live region 属性/DOM 文本不等同真实读屏播报；`DEL-036` V3 澄清 N-03/N-06/N-07 在脚本中均有对应步骤（见 §6）。

### 4.2 TC-001～TC-009 断言核对

| 用例 | 脚本断言/证据（静态核对） | 有效性判断 |
|---|---|---|
| TC-001 | 源码静态检查（`:235-247`）：`PET_SIZE=64`、`PET_W/H=PET_SIZE`、无 `:size="44"`/`width:44px`/`height:45.5px`/`innerWidth - 68`/`align-left/right`、`visualCopyMaxX()` count≥3；`.pet`/Canvas 64×64、阴影 32×6±0.6、pointer/z；视觉副本通过 roam+flag+双击序列触发后 64×64、pointer none、z=1 | 有效；真实 DOM/CSS 断言，非恒真 |
| TC-002 | 旧 44px 坐标 `x=innerWidth-54` 加载后 `right` 落入 `[iw-12, iw-9]`；拖出左边界后派发 resize，断言四边安全边界 | 有效；严格边界在 resize 后断言，与 N-03 澄清一致 |
| TC-003 | 中等本地文案（键盘 Enter 触发 `touch()`）`width>56` 且 `>=150`、13px、padding 8/12、`aria-hidden`；短文本更窄；注入长文本+resize 宽度接近 `min(280, vw-32)`、高度增 >10、无横向溢出；280px Emulation 下 `max-width=iw-32` 与 12px 边距 | 有效（注入边界已如实声明）；不断言中等文案单行高度，属覆盖细化 |
| TC-004 | 左/右边缘位置 reload + 触发气泡；断言 `left/right` 12px 内收拢、`shiftX` 符号、箭头中心（`left+1+arrowX`）与 pet 中心差 ≤1.5px、`arrowX` 在 20px inset 内 | 有效；左右各 1 次 check，构成 23 中的 2 项 |
| TC-005 | `y=84` + 注入长文案+resize：`is-below` 为真、`height>64`、`top >= pet.bottom+8-1.5`、`bottom <= innerHeight-12+1.5`、箭头 `borderTopStyle=solid`/`borderRightStyle=none`；`y=400` 无 `is-below` 且在上方 | 基本有效；箭头仅断言上实线/右无线，未断言左边框与底边框（见 `N-06`） |
| TC-006 | 菜单按钮 13px/4×8 padding/min-height 30、menu min-width 172、overflow-y ∈ {auto,visible}；设置标题 13px、说明与 note 12px；1000×320 矮视口菜单高度 ≤ ih-16 且 overflow-y=auto；入口 13px、bottom 16px、`#fab-dock` 存在时不重叠 | 基本有效；矮视口未断言 `scrollable`；首项 overflow-y 放宽至 `visible`（见 `N-06`） |
| TC-007 | 常驻 live region 属性与 pet focus-visible outline/offset；触发语音后 live 文本与气泡一致、`aria-hidden`、pointer none；菜单按钮 focus-visible box-shadow；`Emulation.setEmulatedMedia(reduce)` 下气泡 `animationName=none` | 部分覆盖：未断言 hideSpeech/超时清空（`N-05`）；reduced-motion 触发可能被前序 busy 拦截但 CSS 断言仍生效（`N-07`）；未显式断言 `petFocusVisible`（隐含于 outline/offset） |
| TC-008 | 单击产生气泡且 pointer none；双击后 `data-mood=happy`；右键菜单打开、“关闭宠物”生效、launcher 出现；muted 不显示气泡；`__unhandled` 为空 | **存在阻断性缺陷 `B-01`**：双击断言被前序单击 `touch()` 置 `mood=happy` 混淆，且双击时 `busy=true` 使 `happyJump→playAction` 早退；不能证明双击路径；其余子项有效 |
| TC-009 | CDP 收集 `Runtime.exceptionThrown`/console error 与 `__unhandled` 为空 | 有效（按当前脚本可收集范围） |

- 静态核对运行断言数为 23（22 个 `check()` 调用点 + TC-004 循环两次），与 `DEL-043` 的 `total=23` 一致；脚本以退出码 0/1 与 `RESULT PASS/FAIL` 汇报。
- `DEL-043` 中的 `23/23`、既有回归 `52/52`（`9.2:ui` 24、`9.2R4:ui` 19、`10.6:core` 9，测试注册表对应总数 23/19/9 与 `run_pet_tests.py:66-91` 一致）、`npm run build` 均为 **Maintainer 自验证记录**；本 Reviewer 未执行，不能独立确认其运行结果，仅确认脚本结构、命令、断言与报告描述在静态层面大体对应（除 `B-01`/`N-05`～`N-07` 所述偏差）。
- `DEL-043:56-58` 对 TC-007/TC-008 的描述存在“声称超出断言”的瑕疵：双击 `mood=happy`（`B-01`）、菜单“可滚动”（`N-06`）、箭头“上/左”（`N-06`）、常驻 live region 清空（`N-05` 未写入报告声称，但与测试计划期望有缺口）。

## 5. 差异与范围/授权合规

- 授权文件覆盖（`DEL-041:33-39`）：`frontend/src/components/pet/PetLayer.vue`（M，+174/-43，哈希与 `DEL-042` 一致）、新增 `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`（唯一新增测试资产，同目录无其他文件）、`CHANGELOG.md`（+8 行 `[Unreleased] ### Changed` 条目）、`.project-execution/stages/2026-12-24_pet-ui-redesign/` 治理产物（DEL-036 V3、DEL-041/042/043、Manifest 等）。
- 未修改排除项：后端/数据库/配置/`package.json`/lockfile/`frontend/src/pet2d/**`/遗留文档均无 diff；`git status` 中无其他业务文件改动；既有测试无删除/合并/修改/弱化（L3 未动）；未执行 Commit/Push/部署。
- `CHANGELOG.md` 条目（`:5-15`）与实现一致：64px 单一来源/阴影 32×6/两处 `68` 清理、气泡 max-content 与 max-width、翻转与箭头补偿、`applyTransform` 后置、层级/焦点/live region/150ms reduced-motion、菜单/设置/入口/焦点、测试与构建结果记录；结果复述与 `DEL-043` 自验证一致，未发现虚构功能描述。
- 治理迁移（Stage 10.1 目录重命名、`DELIVERABLE_MANIFEST.md` 指针、`BASELINE.md`/`STAGES.md`）属既有 `DEC-20261224-009`/`DEL-038`/`DEL-039` 范围，非本次实施越权；本轮只读核对未发现业务改动混入。

## 6. 治理一致性核对

- `DEL-036` V3 对 N-03/N-06/N-07 的澄清（`:88-89,113,75-76,274`）与实现/测试一致：TC-002 在拖拽后 resize 断言（脚本 `:293-307`）、TC-003 中等文案 `width>=150`（脚本 `:322`）、TC-001 视觉副本 roam=true+feature flag+两次 pointerdown/up+low+120ms（脚本 `:260-281`）；N-05 实现提示落在代码（live region 无裸 px 间距、`@keyframes pet-speech-fade` `:2576-2579`、`onPointerUp` 显式 `applyTransform()` `:1421`）。
- `DEL-041` 授权范围与决策元数据一致；`DEL-042` 的文件/行数/字节/哈希/命令/环境/未覆盖项与实测及 `DEL-043` 一致（PetLayer +174/-43 与 `git diff --numstat` 一致；`DEL-042:41` 引用的 `:1605/:1625` 为修改前原行号，当前对应 `:1682/:1702`，表述无误）。
- `MANIFEST.md`：`DEL-033`～`DEL-043` 的状态/路径/条目存在且哈希锚点 11/11 与实测一致；`DEL-044` 在本报告创建前为 `NOT_CREATED`（`:35,317`）与任务一致；`DEL-041` 列为 VERIFIED、`DEL-035` ACCEPTED、`DEL-036` V3 VERIFIED，与当前阶段状态总体一致。
- **非阻断治理同步问题（`N-09`）**：Manifest 存在若干滞后/自相矛盾措辞——`:329` 称实施/测试报告“尚未登记…当前仅处于设计阶段”与已登记 `DEL-042`/`DEL-043`（`:6,33-34,335-337`）矛盾；`:109` `DEL-035` Notes 仍写“实施未授权…7 项非阻断项待用户决定”与 `DEL-041` 实际授权/已处理 N-03/05/06/07 不一致；`:104,128` Acceptance Reference 仍为“待用户设计批准”；`:356` 使用规则 3 仍写当前授权仅覆盖设计阶段且不包含修改 `frontend/`/`CHANGELOG.md`，与 `DEL-041` 不一致。`DEL-036` 内部状态也有滞后：`:6` “待登记”、`:13` “测试环境可运行性 UNKNOWN…增量复核待执行”、`:19` 状态 `IN_PROGRESS`（Manifest 已 `VERIFIED`）、`:29` “实施改动待授权”。不影响实施合法性/哈希一致性，但建议 Maintainer 在登记 `DEL-044` 时同步修正。

## 7. 分级发现

### BLOCKING（1 项）

#### B-01（BLOCKING｜测试证据正确性）TC-008 双击 `mood=happy` 断言被前序单击 `touch()` 混淆，报告声称超出实际证明

- 证据：
  - 测试脚本 `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py:480-506`：先派发一次 pointerdown/up（单击），等待 350ms；此时 `onPointerUp` 的 220ms `clickTimer` 触发 `touch()`；`touch()`（`PetLayer.vue:1243-1265`）立即 `setMood('happy')` 并启动 `actionTimer`（`actionDurationFor('paw', 1000)` 最小 400ms，`PetLayer.vue:1115-1118`，即 mood 保持 happy 至至少单击后约 620ms，而测试在约 430ms 读取 `data-mood`）。随后脚本立即派发两次 pointerdown/up 作为“双击”，`onPointerUp` 调用 `happyJump()`（`:1315-1327`）→ `playAction('jump', ...)`，但 `playAction` 在 `:1269` 因 `busy=true`（前序 `touch()` 尚未结束）直接 `return`，根本不会修改 mood。
  - 因此即使双击路径完全失效（`happyJump` 被移除/破坏），断言 `moodAfterDouble == "happy"` 仍会因单击 `touch()` 的残留状态通过；该断言不能隔离/证明“双击 → happy”。
  - `DEL-043:58` 表格将其记为“双击 mood=happy”回归证据，且 `DEL-043:34-60` 以 23/23 作为 TC-008 通过依据，存在“报告声称超出断言/实际执行”的测试缺陷。
- 建议：在触发双击前重新加载页面或等待 `busy`/action 计时结束并让 mood 回落 `neutral`（或先断言初始 `data-mood=neutral`），再派发双击并断言可区分的结果（如 `data-mood=happy` 且 `data-state=jump`/气泡文案/动作状态），避免前序 `touch()` 干扰；同步修正 `DEL-043` 描述并由 Maintainer 重跑自验证。该问题属测试资产/报告证据，不改变产品实现本身（双击逻辑代码未被本轮 diff 修改）。

### NON-BLOCKING（10 项）

#### N-01（NON-BLOCKING｜实现边界/设计 §5.4 偏离）测量失败时箭头默认值未按设计回退 `bubbleW/2`

- 证据：`DEL-035:170` 要求“测量失败（元素不存在/尺寸 0）时使用安全默认值（`shiftX=0, arrowX=bubbleW/2, below=false`）”。实现 `resetSpeechLayout()` 将 `arrowX` 置 0（`PetLayer.vue:969-973`），`updateSpeechLayout()` 在 `bubbleW<=0 || bubbleH<=0` 时直接返回（`:975-979`），且 `speechStyle` 始终写入 `--pet-speech-arrow-x: 0px`（`:185-188`），使 `.pet-speech::after { left: var(--pet-speech-arrow-x, 50%) }`（`:2559`）的 50% 回退永不生效。
- 触发场景：`showSpeech` 后 `.pet-speech` 元素缺失/rect 为 0（例如桌宠 DOM 未渲染/隐藏或测量异常）时，气泡箭头固定在 `left:0` 而非居中安全值；正常路径（实测测量成功）不受影响，`showSpeech` 重置到测量的短暂窗口通常在绘制前被 nextTick 更新修正。
- 建议：在 `speechStyle` 中仅在已测得 metrics 时输出 `--pet-speech-arrow-x`，或让重置/失败默认值为 `'50%'`/`bubbleW/2`，与设计 §5.4 对齐。

#### N-02（NON-BLOCKING｜运行时性能风险）气泡显示期间 `applyTransform()` 每帧写入响应式 `speechLayout`

- 证据：`loop()` 每帧调用 `applyTransform()`（`PetLayer.vue:1849`），`applyTransform()` 在 `speech.value` 存在时调用 `updateSpeechLayout()`（`:509-514`），后者无条件 `speechLayout.value = { shiftX, arrowX, below }`（`:997`）。气泡可见的 3.2s 内即使桌宠静止也会以 rAF 频率（约 60 次/秒）触发响应式更新/组件重渲染；虽未每帧 `getBoundingClientRect`、无正确性错误，但属设计 §8 已列“每帧更新气泡 CSS 变量”性能风险，且测试计划 §4 标注未做 benchmark。
- 建议：仅在计算值变化时赋值（比较 shiftX/arrowX/below 或 pos/window 签名），或使用非响应式 CSS 变量直接更新元素样式；不影响本轮功能判定。

#### N-03（NON-BLOCKING｜resize 瞬时顺序）`onWindowResize` 在异步重测前先用旧 metrics 重算一次布局

- 证据：`onWindowResize()` 顺序为 `clampPosition()` → 障碍避让 → `applyTransform()`（内部用旧 `speechMetrics` 调 `updateSpeechLayout`）→ `scheduleSpeechMeasure()`（`PetLayer.vue:1857-1865`、`:1000-1016`）。设计 `DEL-035:129` 表述“resize 时先执行现有 clampPosition() 再清空/重测并重算”；实现未先清空/跳过旧 metrics，窗口缩放且气泡存在时可能有一帧基于旧 bubbleW/H 的 shift/arrow 中间态，随后 nextTick 校正。
- 建议：resize 时可先清空 metrics 或延后 `updateSpeechLayout` 至测量完成；当前属短暂视觉中间态，不影响最终正确性。

#### N-04（NON-BLOCKING｜可访问性/清理细节）同文案重复触发 live region 不产生 DOM 变化；超时分支未递增计量令牌

- 证据：`showSpeech` 对 `speechLiveText.value = text`（`PetLayer.vue:1024`），若连续两次相同文案（`TOUCH_LINES` 随机可重复）字符串值不变，Vue 不更新 DOM，读屏可能不重复播报；超时回调（`:1026-1030`）仅清空 `speech.value`/`speechLiveText`，未像 `hideSpeech`（`:1036-1039`）递增 `speechLayoutRequest`/重置 layout/metrics（因气泡卸载且下次 `showSpeech` 会重置，无功能错误）。属性/DOM 断言不能证明真实读屏播报，属低影响细节。
- 建议：如需确保重复播报可先清空再下一 tick 写入或附带序号；超时路径同步重置布局状态以保持一致。

#### N-05（NON-BLOCKING｜测试覆盖缺口）TC-007 未断言 `hideSpeech`/超时清空 live region

- 证据：`DEL-036` V3 `:177` 预期“`showSpeech` 后文本等于当前文案、`hideSpeech`/超时后清空”；测试脚本 `:434-448` 仅断言常驻属性与 `showSpeech` 后文本跟随，未检查隐藏/超时后 `liveText === ''`。实现已正确清空（`PetLayer.vue:1026-1030,1033-1040`），故为测试覆盖缺口而非实现缺陷；`DEL-043` 未声称已验证清空，但计划期望未闭合。
- 建议：在测试中调用 `hideSpeech` 路径（如关闭宠物/切换静音/等待超时）后断言 `.pet-live-region` 文本为空。

#### N-06（NON-BLOCKING｜测试精度/报告措辞）TC-006 滚动与 TC-005 箭头断言弱于报告描述

- 证据：TC-006 矮视口快照计算了 `scrollable: menu.scrollHeight > menu.clientHeight`（脚本 `:413`）但断言（`:415`）只检查高度上限与 `overflowY == "auto"`，未断言 `scrollable`，而 `DEL-043:52` 写“且可滚动”；同用例 `:388` 对菜单 `overflowY` 接受 `("auto","visible")`，弱于 CSS `auto`。TC-005 箭头翻转断言（`:366`）只断言 `borderTopStyle == "solid"` 且 `borderRightStyle == "none"`，未断言 `borderLeftStyle == "solid"`/`borderBottomStyle == "none"`，而 `DEL-043:48` 写“箭头边框改为上/左”。CSS 实现本身正确（`PetLayer.vue:2568-2575`），但断言未完全覆盖声称。
- 建议：断言 `scrollable is True`、`overflowY == "auto"`；TC-005 同时断言 `borderLeftStyle == "solid"`、`borderBottomStyle == "none"`，使断言与报告一致。

#### N-07（NON-BLOCKING｜测试时序/精度）TC-007 reduced-motion 前的 `trigger_speech()` 可能被 busy 拦截；`:focus-visible` 未显式断言匹配布尔值

- 证据：TC-007 在 `:441` 调用 `trigger_speech()`（`touch()` 置 `busy=true` 至少 400ms）后，经菜单焦点等步骤于 `:472` 再次调用 `trigger_speech()` 触发 reduced-motion 气泡检查；若仍在 busy 窗口内 `touch()` 早退，该次触发可能为 no-op，断言仅作用于仍存活的先前气泡（当前检查 `animationName` 仍有效验证 `@media` 规则，但未真正证明该次触发路径）。`DEL-043:54` 称“`.pet.focus()` 命中 `:focus-visible`”，脚本 `:438` 返回 `petFocusVisible` 但断言 `:440` 未直接校验该字段（仅靠 `outline`/`offset` 间接证明自定义规则生效）。
- 建议：reduced-motion 前等待 busy 结束或重新加载/先隐藏旧气泡；显式断言 `petFocusVisible is True`。

#### N-08（NON-BLOCKING｜测试注释/资产登记）测试文档注释引用 V2；新测试未登记入既有 runner

- 证据：测试脚本模块 docstring `:4` 写“详见 DEL-036 V2 测试计划”，实际当前为 V3；`frontend/tests/pet/run_pet_tests.py` 注册表仍为既有 23 个 TestCase，未包含 `stage11_1`（`grep "stage11"` 无结果），新测试以独立命令执行（`DEL-043:31,64-67` 已如实记录命令与“其余 20 个宠物测试 NOT RUN”，未虚构全量覆盖）。未修改 runner 符合 `DEL-041` 仅允许新增同目录测试资产的授权边界，但后续全量测试默认不会包含本用例。
- 建议：修正 docstring 为 V3；如后续需纳入统一 runner，另行取得治理授权后登记（不作为本轮阻断）。

#### N-09（NON-BLOCKING｜治理文档同步）Manifest 与 DEL-036 存在滞后/自相矛盾措辞

- 证据：见 §6：`MANIFEST.md:329`（声称实施/测试报告未登记、当前仅设计阶段，与 `:6,33-34,335-337` 及实际文件矛盾）、`:109`（DEL-035 Notes 仍称实施未授权）、`:104,128`（Acceptance Reference 待设计批准）、`:356`（使用规则 3 权限描述滞后于 `DEL-041`）；`DEL-036:6,13,19,29`（“待登记”“UNKNOWN/增量复核待执行”“IN_PROGRESS”“实施改动待授权”与 V3 已执行/Manifest VERIFIED 不一致）。哈希/路径/登记状态主体一致，`DEL-044` 的 `NOT_CREATED` 在创建本报告前正确。
- 建议：Maintainer 登记 `DEL-044` 时同步更新 Manifest 状态/版本/哈希/完整性清单及上述 stale 措辞，并视需要更新 `DEL-036` 内部状态字段（是否升版由用户决定）；不构成本轮授权或范围违规。

#### N-10（NON-BLOCKING｜已声明实现偏离）菜单按钮 `line-height` 使用 token 1.35 而非设计字面 1.4

- 证据：`DEL-035:153` 写 `.pet-menu button` `line-height: 1.4`（非现有 token），`DEL-040` N-05 建议“可选用现有 token 或注明理由”；实现使用 `var(--lh-tight)`（`PetLayer.vue:2609`，1.35），`DEL-042:86` §6 已如实披露偏离理由并保留 `min-height: 30px` 目标行高；`DEL-043:50` 断言 `min-height 30px` 与字号/内边距，未冲突。
- 建议：无需改动；若用户要求严格字面 1.4 可按设计复核后调整并重跑测试（属非阻断已声明偏离）。

## 8. 总体结论（V1 快照，V2 复审已更新为 PASS，见 §10）

**CONDITIONAL PASS（有条件通过，V1 结论；`B-01` 已在 V2 闭合后更新为 PASS）**

理由：

1. **实现符合性通过**：`PetLayer.vue` 实际改动实现了 `DEL-035` V2 与 `DEL-041` 授权范围的绝大部分核心契约——64px 单一尺寸源、44/45.5/68（含视觉副本两处）清理、气泡自适应样式/测量/公式/翻转/箭头/动效、`applyTransform` 单后置点与 `onPointerUp` 补调用、常驻 live region 与视觉气泡 `aria-hidden`、焦点可见、菜单/设置/入口/层叠与注释修正；未发现破坏既有事件/AI/隐私/行为/物理参数或越权修改。仅有 `N-01`～`N-04`/`N-10` 等非阻断边界、性能、瞬时现象与已披露偏离。
2. **范围与授权合规通过**：业务改动仅限授权文件与 `CHANGELOG.md`，新增测试在授权目录内；后端/配置/依赖/`pet2d`/遗留文档与既有测试资产均未改动；既有测试无删除/合并/弱化；`CHANGELOG` 与实现对应。
3. **测试资产静态有效性基本成立，但存在 1 项阻断性测试证据缺陷**：新增脚本真实启动 Vite + 无头 Chrome CDP，TC-001～TC-009 大部分断言有效且如实声明证明边界；但 `B-01`（TC-008 双击 `mood=happy` 被前序单击 `touch()` 混淆，且双击时 `busy` 使 `playAction` 早退）使该子断言在双击失效时仍会通过，且 `DEL-043:58` 超出实际断言声称。须修正测试断言与报告表述并由 Maintainer 重跑自验证后，方可进入用户验收。
4. **治理一致性主体通过**：`DEL-033`～`DEL-043` 文件/哈希/行数/字节与 Manifest 锚点全部一致，`DEL-036` V3 澄清 N-03/N-06/N-07 与实现/测试对应，`DEL-044` 待本报告创建后由 Maintainer 登记；存在 `N-09` 的 Manifest/计划 stale 措辞需同步（非阻断）。

**本审查为静态只读核对，未执行测试/构建/Vite/Chrome；`DEL-043` 的 23/23、52/52、构建 PASS 为 Maintainer 自验证记录，未经本 Reviewer 独立复现；本报告结论不构成用户验收、设计批准、整改批准、基线冻结或 Git Commit/Push/部署授权。**

## 9. 强制声明与未覆盖/局限

- 本次审查仅使用只读命令及文件读取，除创建本报告 `review-reports/STAGE11-1_IMPLEMENTATION_REVIEW_PET_UI_REDESIGN_V1.md` 外未修改任何代码、测试、配置、`CHANGELOG.md`、设计/计划/报告/决策/Manifest/历史文档；未执行 `git add/commit/push/stash/checkout/reset`；未启动服务/Vite/Chrome/数据库；未读取 `.env`、真实密钥或凭据。
- 未覆盖/局限：未运行构建/测试，运行结果以 `DEL-043` Maintainer 自验证记录形式引用而非独立验证；未独立验证视觉美观/比例舒适度、真实屏幕阅读器播报、跨浏览器/真机、生产后端/部署、全量宠物测试；未重新逐文件审计 Stage 10.1 治理迁移全部 32 项哈希（本轮仅复核 Stage 11.1 Manifest 锚点及与任务相关的治理引用）。
- 报告基于 2026-12-24 当前工作树快照（哈希见 §1.1；`MANIFEST.md` 快照哈希 `b6354038…`，`DEL-044` 状态更新由 Maintainer 另行登记）；若后续文件变更，需重新核对差异。

## 10. 复审记录（V2）

### 10.1 复审元数据与独立性

- 复审轮次：第 2 轮独立增量复审（仅针对 `DEL-044` V1 的 `B-01`、已修 N 项、影响面与治理/范围一致性）。
- 复审日期：2026-12-24。
- 执行者：上一轮独立实施审查 Reviewer（独立 Agent 实例 `agent-f587e382-8e3e-4f06-9298-7ebff68d9f55`）；与 Maintainer/Implementer 为不同 Agent 实例，未参与本轮修正。
- 执行方式：静态只读核对；仅使用只读命令与文件读取核验哈希、diff、源码、测试脚本与报告；未执行测试/构建/服务/Vite/Chrome/数据库；未读取 `.env`/密钥；唯一写入为本报告文件的原地更新（V2）。
- 复审总体结论：**PASS（通过；`B-01` 已闭合，N-01/N-04/N-05/N-06/N-07 已闭合，N-08 docstring 已修复；无新阻断；残余非阻断项见 §10.6）**。
- 独立性/授权声明：本结论不构成用户验收、设计批准、整改批准、基线冻结或 Commit/Push/部署授权；`DEL-043` V2 的 26/26、52/52 与构建 PASS 为 Maintainer 自验证记录，本 Reviewer 未独立执行复现。

### 10.2 V2 输入实测核对（`wc -l -c` / `sha256sum`）

| 输入 | 实测行数 / 字节 | 实测 SHA-256 | 对照结论 |
|---|---|---|---|
| `PetLayer.vue`：`frontend/src/components/pet/PetLayer.vue` | 2704 / 90330 | `6e539edc6029682f535a6d817b1313118eddb1f58e1ad9b442210c1a5cabef8a` | 与任务下发、`DEL-042` V2、`DEL-043` V2 一致；diff +180/-43 |
| 新增测试：`frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py` | 590 / 39507 | `92a4c56750d8a0d0c353015445b85e9d3bf8200af9707612b31a3937cea2bdb2` | 与任务下发、`DEL-042` V2、`DEL-043` V2 一致；运行时 26 断言（25 个静态 `check()` 调用点 + TC-004 循环 2 次） |
| `DEL-042` 实施报告 V2：`.../implementation-reports/STAGE11-1_IMPLEMENTATION_REPORT_PET_UI_REDESIGN_V1.md` | 99 / 10032 | `d86726fa67aca33ccd1c57db11ee7d084800894e7babd2841e29b0b2c9503728` | 与任务下发一致；版本 V2 |
| `DEL-043` 测试报告 V2：`.../test-reports/STAGE11-1_TEST_REPORT_PET_UI_REDESIGN_V1.md` | 120 / 11093 | `4a8dd09867c7e4cbe490c76841cf9010a7d21d0b1ceaff6317fe9ed584a94d9b` | 与任务下发一致；版本 V2 |
| `CHANGELOG.md` | 5961 / 1065632 | `053bbfd417a3d2c289092a53a20ae258001efec4c9adb7818cadeab1f449cfb3` | 与任务下发一致（未变；内容仍写 23/23，见 R2-01） |
| Stage 11.1 `MANIFEST.md`（只读快照） | 358 / 26470 | `b6354038c7a0be578dab274fc6e0a86258f9b051b63b722da21252d7497194b3` | 未变；仍登记 `DEL-042`/`DEL-043` V1 旧锚点与 `DEL-044` V1 `NOT_CREATED`（见 N-09/R2-01） |
| 未变基准：`DEL-035` V2 / `DEL-036` V3 / `DEL-040` V1 / `DEL-041` V1 | 242/27843、274/35465、139/32041、52/3662 | `f433b8ba…623375`、`707fd719…b4209`、`146cefe7…f744d`、`a250c272…34147` | 与 V1 审查快照一致，未修改 |
| 本报告 V1 快照（复审前） | 195 / 35567 | `567bcd927b5ea31b3396a0f518e47f65c01a17deb81c964bb14de0200b2a6cf2` | 复审前基线；本轮原地更新为 V2（保留 V1 发现记录） |

### 10.3 本轮实际执行的只读命令摘要

- `git status --porcelain=v1`；`git rev-parse HEAD`；`git diff --numstat -- frontend/src/components/pet/PetLayer.vue CHANGELOG.md`；`git diff --name-only -- frontend CHANGELOG.md`；`git status --porcelain --untracked-files=all | grep -E "frontend|CHANGELOG|\.env"`：HEAD `c21033c` 未变；业务 diff 仍仅 `PetLayer.vue`（+180/-43）与 `CHANGELOG.md`（+8/-0，未变）；新增测试仍为 `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`；无后端/配置/依赖/`pet2d`/遗留文档/既有测试改动。
- 哈希/行数：`wc -l`、`wc -c`、`sha256sum` 核对 §10.2 全部输入及未变基准；结果一致。
- 源码只读：`git diff -- frontend/src/components/pet/PetLayer.vue`；`nl -ba PetLayer.vue | sed -n '178,200p;505,518p;966,1060p;1860,1875p'`；`grep -nE "44|45\\.5|innerWidth - 68|align-left|align-right|\\.cls\\b|cls:" PetLayer.vue`（无残留）；`grep -n ...` 关键定位行号。
- 测试脚本只读：全文读取 `test_stage11_1_pet_ui.py`（590 行）；`grep -nE "^[[:space:]]+check\\(" | wc -l` = 25 个调用点（TC-004 循环 2 次 → 运行时 26 断言）；核对 reload 重试、TC-005/006/007/008 新断言与断言逻辑。
- 报告/治理只读：读取 `DEL-042` V2、`DEL-043` V2、`MANIFEST.md`；`grep -n "23\|DEL-042\|DEL-043\|DEL-044\|尚未登记\|当前仅处于设计阶段\|实施未授权" ...` 定位 stale 项。
- 未运行任何构建/测试（`npm run build`、新增测试脚本、`run_pet_tests.py` 均未执行）。

### 10.4 B-01 闭合核对

**结论：B-01 已闭合（CLOSED）。**

- 证据：新测试脚本 `test_stage11_1_pet_ui.py:489-517` 将 TC-008 拆分为独立用例：`:490-501` 单独验证单击显示非阻塞气泡；`:502-503` 执行 `reload(position={version:1,x:480,y:360})`（全新页面，默认 settings 为 enabled=true、muted=false、roam=false，无前序 `touch()` 的 busy/mood 残留）；`:504-516` 在同一 fresh 页面读取 `initialMood`/`initialBusyState`，同步派发两次 `pointerdown` + `pointerup`（pointerId 6），等待 80ms 后读取 `data-mood` 与 `data-state`；`:517` 断言 `initialMood == "neutral"`、`moodAfterDouble == "happy"` 且 `stateAfterDouble == "jump"`。
- 隔离性分析：fresh mount 后 `busy=false`、`mood=neutral`；第一次 pointerup 仅创建 220ms `clickTimer`；第二次 pointerup 检测到 `clickTimer` 后清除并调用 `happyJump()`（`PetLayer.vue:1315-1327`），`playAction('jump', ...)` 因 `busy=false` 正常执行（`PetLayer.vue:1268-1292`），80ms 内 `actionTimer`（最小 400ms，`:1115-1118`）不会到期，故 `state="jump"`、`mood="happy"` 保持。若双击识别/`happyJump` 失效：第一次单击的 `clickTimer` 220ms 尚未触发（等待仅 80ms），即使触发也只会使 `state="paw"`、`mood="happy"`，无法同时满足 `state="jump"`；故现断言可区分并真正证明双击路径，不再受前序单击 `touch()` 混淆。
- 报告一致性：`DEL-043` V2 `:59-60` 准确描述“单击单独断言”“fresh reload 后初始 mood=neutral，独立双击后 data-mood=happy 且 data-state=jump”，未声称未断言字段（`initialBusyState` 仅采集未断言，不被报告当作证据），不再超出断言证明范围。
- 备注：`ready = await reload(...)` 未在断言中显式检查，但若重载失败页面无 `.pet`，后续 JS 读取会抛错或得到 null 导致断言失败，不会静默通过；`moodAfterDouble == happy && stateAfterDouble == jump` 已足够区分。

### 10.5 N-01～N-10 闭合/状态核对

| 发现 | 复审结论 | 证据与说明 |
|---|---|---|
| N-01 测量失败箭头默认值 | **闭合** | `PetLayer.vue:185-188` `speechStyle` 在 `speechMetrics.width > 0` 时输出 `arrowX px`，否则输出 `'50%'`；`resetSpeechLayout():969-973` 先置 metrics=0；测量成功 `:1012-1014` 设宽度并触发 `updateSpeechLayout()` 更新 `speechLayout.value`，computed 重新求值输出 px；未测量/失败时 `left: var(--pet-speech-arrow-x, 50%)` 得到 50% 居中安全值，符合设计 §5.4。`speechMetrics` 虽声明在 computed 之后（`:346-347`），computed getter 惰性执行、模板渲染前已初始化，无 TDZ 问题。未引入新问题。 |
| N-02 每帧响应式写入 | **未修改，仍为非阻断** | `PetLayer.vue:509-514` 仍在 `applyTransform()` 中每帧调用 `updateSpeechLayout()`，后者每次新对象赋值（`:997`）；性能风险仍在，不影响正确性；仍按原建议保留为性能观察项。 |
| N-03 resize 旧 metrics 瞬时 | **未修改，仍为非阻断** | `PetLayer.vue:1863-1870` 仍为 `clampPosition → applyTransform（旧 metrics）→ scheduleSpeechMeasure`；最终 nextTick 重测校正，属短暂中间态。 |
| N-04 live region 重复播报/超时重置 | **闭合** | `PetLayer.vue:1024-1028` `showSpeech` 先置 `speechLiveText=''`，`nextTick` 且 `speech.value?.text === text` 才写回，同文案再次触发仍产生 DOM 变化且被 `hideSpeech`/新文案保护；超时回调 `:1030-1036` 清空 `speechLiveText` 并递增 `speechLayoutRequest`、`resetSpeechLayout()`；`hideSpeech`:1039-1046 保持清理；测量异步双重校验 `:1000-1016` 未破坏。未引入新问题。 |
| N-05 live region 清空断言 | **闭合** | 测试 `:447-458` 触发语音并验证文本一致后，等待 3.35s（>3200ms 超时）断言 `liveText == ""` 且 `.pet-speech` 消失；覆盖设计/计划清空期望。 |
| N-06 菜单滚动/箭头边框断言 | **闭合** | 测试 `:394` 菜单 `overflowY == "auto"`（不再允许 `visible`）；`:421` 矮视口断言 `scrollable is True` 且高度约束；`:372` TC-005 同时断言 `borderTopStyle=="solid"`、`borderLeftStyle=="solid"`、`borderRightStyle=="none"`、`borderBottomStyle=="none"`；与 `DEL-043` V2 `:49,51,53` 描述一致。 |
| N-07 焦点显式断言/reduced-motion fresh reload | **闭合** | 测试 `:446` 显式断言 `petFocusVisible is True` 且 outline/offset 非默认；`:479-487` 先 `Emulation.setEmulatedMedia(reduce)` 再 fresh `reload` 后 `trigger_speech()`，避免前序 touch busy 拦截，断言 `animationName=="none"` 并复位媒体；与 `DEL-043` V2 `:55,58` 一致。 |
| N-08 docstring / runner 登记 | **部分闭合（docstring 闭合；runner 观察项保留，非阻断）** | 测试 docstring `:4` 已更新为 `DEL-036 V3 测试计划`；`run_pet_tests.py` 仍为既有 23 个 TestCase、未登记 `stage11_1`（独立脚本执行；`DEL-043` V2 `:86` 的“23 个宠物测试”指 runner 既有总数，未虚构全量覆盖）；修改 runner 仍不在 `DEL-041` 授权范围，保留为非阻断观察项。 |
| N-09 Manifest/文档同步 | **仍未处理（非阻断残余；Maintainer 声明登记复审时处理）** | `MANIFEST.md` 哈希未变（`b6354038…`）：`:33-34` 仍标 `DEL-042`/`DEL-043` V1，`:347-348` 锚点仍为旧 103/8891/`b40e14…` 与 93/8905/`c5b6b1…`，`:35` `DEL-044` V1 `NOT_CREATED`，`:6` 仍写 23/23，`:109,329,331,356` stale 措辞仍在；`DEL-042` V2 `:99` 已载明“N-09 Manifest/文档同步在登记复审时处理”。须在登记本报告 V2 时同步更新 Manifest（V2 哈希/行数/版本/状态、26/26、DEL-044 V2 及 stale 措辞）；不影响本轮代码/测试有效性。 |
| N-10 菜单 line-height 已披露偏离 | **未修改，仍为非阻断** | `PetLayer.vue:2615` 仍为 `line-height: var(--lh-tight)`（1.35 vs 设计字面 1.4），`DEL-042` V2 `:87` §6 继续披露并由 `min-height: 30px` 保持目标行高；维持非阻断已声明偏离。 |

### 10.6 复审新发现（均为 NON-BLOCKING，无新增 BLOCKING）

#### R2-01（NON-BLOCKING｜报告/变更日志内部 stale 数值与措辞）

- 证据：`DEL-043` V2 在 `:5,33,110` 已写 26/26，但 `:79` 仍写“本报告 T-01 23 项断言 → 实际执行结果 PASS”、`:114` 仍写“新 UI 目标断言 23/23 PASS”，同文件自相矛盾；`:108` 写“reload 增加最多 2 次重试”，而测试 `:194` 为 `for attempt in range(2)`（最多 2 次尝试/1 次重试）。`DEL-042` V2 `:81` 仍写“尚无独立实施审查或用户验收”、`:92` 待办仍写“独立实施审查（待执行）”，未反映 V1 审查已完成/B-01 修正后待复审的现状。`CHANGELOG.md` 哈希未变，`:14` 仍记录新增测试“23/23 PASS”，与当前 26 项断言不一致（作为历史自验证数字已过时）。
- 影响：不影响实现、范围或 B-01 闭合判定，但登记/验收文档存在数字与状态不一致。
- 建议：Maintainer 在登记复审时一并修正 `DEL-043`（23→26 两处、重试措辞）、`DEL-042` 待办/状态措辞，并视需要更新 `CHANGELOG.md` 校验数字为 26/26（或注明 V1 23→V2 26）；无需改动业务代码，也不构成本轮阻断。

#### 10.7 范围、哈希与测试资产复核结论

- **范围合规**：`git status` 与 `git diff` 核对确认业务跟踪改动仍仅 `frontend/src/components/pet/PetLayer.vue`（+180/-43）与 `CHANGELOG.md`（+8/-0，未变）；新增测试仅授权路径 `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`；无后端、数据库、配置、`package.json`/lockfile、`frontend/src/pet2d/**`、遗留文档或既有测试改动；无 Commit/Push/部署。
- **实现改动复核**：相对 V1，`PetLayer.vue` 仅新增 N-01（`speechStyle` 50% 默认，`:185-188`）与 N-04（`showSpeech` 清空+nextTick 写回、超时重置，`:1024-1036`）；其余设计符合性、旧 44/45.5/68/align 清理、气泡公式/样式/翻转/箭头、`applyTransform`/`onPointerUp`/`onWindowResize`、焦点/菜单/设置/入口/层叠均保持 V1 已核对状态；未引入新硬编码或授权外逻辑。
- **测试资产复核**：脚本仍真实启动临时 Vite + 无头 Chrome CDP（`main()` `:550-586`）；mock 仍仅登录/设置/位置/feature flag 夹具（`MOCK` `:37-67`）；`reload` 增加最多 2 次尝试的重试（`:191-205`），仍以 `.pet[data-ready=true]`/`.pet-launcher` 为成功条件，不降低断言强度；运行时断言数 26（25 静态调用点 + TC-004 循环 2 次）与 `DEL-043` V2 标题/摘要/T-01 的 26/26 一致（除 `:79/:114` stale 文字见 R2-01）；B-01 与 N-05/N-06/N-07/N-08 修正均有效、非空转。
- **测试结果声明**：`DEL-043` V2 自验证记录为新增 UI 断言 26/26 PASS、既有回归子集 52/52 PASS（`9.2:ui` 24、`9.2R4:ui` 19、`10.6:core` 9）、`npm run build` PASS（14.32s）；本 Reviewer **未执行**上述命令，仅作 Maintainer 自验证记录引用，不表述为独立验证。
- **治理一致性**：`DEL-035` V2、`DEL-036` V3、`DEL-040` V1、`DEL-041` V1 哈希未变；`DEL-042` V2、`DEL-043` V2、`PetLayer.vue`、测试脚本、`CHANGELOG.md` 实测哈希与任务下发一致；`MANIFEST.md` 尚未同步 V2（见 N-09/R2-01），待 Maintainer 登记复审时更新，属非阻断治理同步项。

### 10.8 复审总体结论

**PASS（通过）**

- `B-01` 已真正闭合：TC-008 在 fresh reload 隔离下显式断言初始 `data-mood=neutral`、独立双击后 `data-mood=happy` 且 `data-state=jump`，不再被前序单击 `touch()`/busy 混淆；`DEL-043` V2 对 TC-008 的描述与实际断言一致。
- N-01、N-04（实现）与 N-05、N-06、N-07、N-08 docstring（测试/文档）修正有效且未引入新阻断；N-02、N-03、N-10 未修改并仍为非阻断；N-09 与新增 R2-01 为报告/Manifest/CHANGELOG 文档同步残余非阻断项。
- 范围与授权合规、实现与设计/授权一致；无新 BLOCKING 项。

**强制声明：本复审为静态只读，未执行测试/构建/Vite/Chrome；`DEL-043` V2 的 26/26、52/52 与构建结果仍为 Maintainer 自验证记录，未经本 Reviewer 独立复现；本复审结论不构成用户验收、设计批准、整改批准、基线冻结或 Commit/Push/部署授权。**

## 变更记录

- V1（2026-12-24）：初始独立实施审查；输入为 `PetLayer.vue` 2698/90046/`28202700…`、新增测试 567/37373/`53cfbfd2…`、`DEL-042` V1、`DEL-043` V1；结论 `CONDITIONAL PASS`（1 BLOCKING `B-01` + 10 NON-BLOCKING `N-01`～`N-10`）。
- V2（2026-12-24）：第 2 轮独立增量复审；输入更新为 `PetLayer.vue` 2704/90330/`6e539edc…`、新增测试 590/39507/`92a4c567…`、`DEL-042` V2 99/10032/`d86726fa…`、`DEL-043` V2 120/11093/`4a8dd098…`；确认 `B-01` 闭合，`N-01`/`N-04`/`N-05`/`N-06`/`N-07` 闭合，`N-08` docstring 闭合（runner 登记仍为非阻断观察项），`N-02`/`N-03`/`N-09`/`N-10` 仍为非阻断，新增 `R2-01`（`DEL-043` V2 `:79/:114` 等 stale 数值/措辞）为非阻断；保留 V1 发现记录；总体结论更新为 `PASS`。

# STAGE11-1 Implementation Report：桌宠 UI 重设计实施报告

## 首屏摘要（面向人）

- **一句话结论**：按批准的设计 V2 完成 `PetLayer.vue` 比例重排、气泡自适应/定位/翻转、菜单/设置/入口/焦点/动效优化，并补齐真实浏览器 UI 测试与 `CHANGELOG.md`；已按独立实施审查 B-01 与部分非阻断项修正测试/实现细节。
- **当前状态**：实施与自验证完成（26/26 新 UI 断言 + 52/52 既有回归断言 + 构建通过），已按独立实施审查 V1 修正 B-01 等并获复审 `PASS`（`DEL-044` V2）；待用户验收；未 Commit/Push/部署。
- **需要你做什么**：查看测试报告与后续独立实施审查结论后决定验收。
- **关键要点**：
  1. 桌宠统一 64px 单一尺寸源，修复视觉副本两处 `68` 硬编码；气泡改为 `max-content` + `min(280px, 100vw - 32px)` 自适应并按实测宽高做水平收拢/顶部翻转/箭头指向；
  2. live region 改为 `.pet-host` 常驻视觉隐藏节点；`applyTransform()` 作为位置更新唯一后置点重算气泡位置；`onPointerUp` 落地分支补 `applyTransform()`；
  3. 菜单/设置/入口按其 token 与字号规范更新，菜单 padding 使用 `var(--sp-1) var(--sp-2)` 通过 UI token 门禁；仅修改授权文件。
- **未决问题 / 风险**：极小视口上下均放不下气泡的 fallback、真实读屏播报、跨浏览器/真机、既有全量宠物测试未全部执行，作为已知边界/未覆盖项记录。

## 文档元数据

- Deliverable ID：`DEL-042`
- Stage ID：`stage11-1` / Task ID：`TASK-001`
- Owner Role：Implementer（Maintainer 兼任）
- 日期：2026-12-24
- Version：`V2`（按独立实施审查修正后更新）
- 关联设计：`DEL-035` V2；测试计划：`DEL-036` V3；授权：`DEL-041`（`DEC-20261224-011`）
- 实施前基线：`main` / `c21033c`（未修改业务代码）
- 状态：独立实施审查 V2 `PASS`（无阻断，残余非阻断项见 `DEL-044`）；待用户验收

## 1. 改动文件与范围核对

| 文件 | 变更 | 行数/字节/SHA-256 |
|---|---|---|
| `frontend/src/components/pet/PetLayer.vue` | 修改（UI 样式/脚本/模板，含审查后修正 N-01/N-04） | 2704 行 / 90330 字节 / `6e539edc6029682f535a6d817b1313118eddb1f58e1ad9b442210c1a5cabef8a` |
| `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py` | 新增真实 Vite + 无头 Chrome UI 测试（26 断言；含 B-01/N-05/N-06/N-07 修正） | 590 行 / 39507 字节 / `92a4c56750d8a0d0c353015445b85e9d3bf8200af9707612b31a3937cea2bdb2` |
| `CHANGELOG.md` | `[Unreleased]` 新增 `### Changed` 桌宠 UI 重设计条目 | 5961 行 / 1065632 字节 / `a83df941b891a6cdeea6971880b349bf3d855c7423493274c76602f75876f084` |
| `.project-execution/stages/2026-12-24_pet-ui-redesign/test-plans/STAGE11-1_TEST_PLAN_PET_UI_REDESIGN_V1.md` | V2→V3 测试澄清（N-03/N-06/N-07） | 见 Manifest |
| `.project-execution/stages/2026-12-24_pet-ui-redesign/` 治理文档 | 决策/实施/测试报告与 Manifest | 见 Manifest |

未修改：后端 Go 代码、配置、`package.json`/lockfile、`frontend/src/pet2d/**`、遗留 `docs/` 与 `frontend/src/pet2d/docs/`、既有测试资产（均未删除/合并/改语义）。工作树业务 diff 仅 `PetLayer.vue` 与 `CHANGELOG.md` 两个跟踪文件 + 新增测试目录。

## 2. 主要实现内容

### 2.1 比例与单一尺寸源

- 新增 `PET_SIZE = 64`、`PET_W/PET_H = PET_SIZE`、`VISUAL_COPY_RIGHT_MARGIN = 24`；`.pet-host` 内联注入 `--pet-size: 64px`，`.pet`/`.pet-canvas`/`.pet-visual-copy`/`.pet-visual-copy-canvas` 使用 `var(--pet-size)`；`Pet2D` 两处 `:size="PET_SIZE"`；阴影改为 `calc(var(--pet-size) * .5)`（32px）×`6px`。
- 删除旧 44/45.5 与两处 `innerWidth - 68`；新增 `visualCopyMaxX()`（`innerWidth - PET_SIZE - 24`），同时用于初始位置（`PetLayer.vue:1605` 原逻辑）与动画帧（`:1625` 原逻辑）。
- `.pet` 增加 `z-index: var(--z-local-2)` 置于视觉副本（`--z-local-1`）之上；`bounds()`/拖拽/障碍避让自动按 64px 计算；`restorePosition()` 既有内联 clamp 使旧 44px 坐标加载后按新边界收敛。

### 2.2 气泡自适应与定位

- 样式：`width: max-content; min-width: 48px; max-width: min(280px, calc(100vw - 32px)); height: auto; padding: var(--sp-2) var(--sp-3); border-radius: var(--r-xl); font-size: var(--fs-3); line-height: var(--lh-base); white-space: normal; overflow-wrap: anywhere; line-break: strict; transform: translateX(calc(-50% + var(--pet-speech-shift-x, 0px))); animation: pet-speech-fade var(--dur-fast) var(--ease-out)`。
- 新增 `speechLayout`、`speechMetrics`、`speechLayoutRequest`；`scheduleSpeechMeasure()` 在 `nextTick` 后以 `getBoundingClientRect()` 浮点宽高测量，校验 requestId 与当前文案防止过期回调；`resetSpeechLayout()` 在 `showSpeech` 前重置；尚未测量/测量失败时 `--pet-speech-arrow-x` 输出 `50%` 对齐设计 §5.4 安全默认值（N-01）。
- `updateSpeechLayout()` 按设计 V2 公式计算：`shiftX` 水平收拢（12px 视口边距）、`arrowX` 使用 `SPEECH_ARROW_INSET=20` 并补偿 1px 边框/padding-box 偏移、垂直翻转阈值 `needAbove = bubbleH + 8 + 12`；`applyTransform()` 作为位置更新唯一后置点调用 `updateSpeechLayout()`；`onWindowResize()` 先 `clampPosition` 再 `scheduleSpeechMeasure()`；`onPointerUp` 落地分支显式调用 `applyTransform()`。
- 翻转态 `.pet-speech.is-below` 改为位于宠物下方、箭头朝上；移除 `.align-left/.align-right` 与 `cls` 字段。
- 常驻 live region：`.pet-host` 顶层 `.pet-live-region[role=status][aria-live=polite][aria-atomic=true]`，视觉隐藏（`clip-path: inset(50%)`、`pointer-events:none`、无间距裸 px），`showSpeech` 先清空再于 nextTick 写回（同文案再次触发也会产生 DOM 变化）、`hideSpeech`/超时清空并重置布局；视觉气泡加 `aria-hidden="true"`。

### 2.3 可访问性、菜单、设置、入口

- `.pet:focus-visible` 增加 `outline: 2px solid var(--c-focus-ring); outline-offset: 4px; border-radius: var(--r-xl)`；`prefers-reduced-motion` 块追加 `.pet-speech { animation: none; }`。
- 菜单：`min-width: 172px; max-height: calc(100vh - 16px); overflow-y: auto; overscroll-behavior: contain`；按钮 `font-size: var(--fs-3); padding: var(--sp-1) var(--sp-2); min-height: 30px; line-height: var(--lh-tight)`；新增 `:focus-visible { outline: none; box-shadow: var(--sh-focus) }`（符合 `check-ui-tokens` 间距门禁）。
- 设置：分组标题 13px，分组说明与 `.pet-note` 12px；入口按钮字号 13px，保持 `bottom: var(--sp-4)` 与原右侧避让偏移，不强行对齐动态 `#fab-dock`；同步修正 `PetLayer.vue:2326` 过时注释。

## 3. 测试资产变更

- 新增 `frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`：自带临时 Vite + 无头 Chrome CDP 的独立可重复测试（不安装依赖），覆盖测试计划 TC-001～TC-009（26 断言），每项断言包含具体 DOM/几何/computed style/变量证据；mock 仅用于登录/设置/API 夹具，不替代被测 UI 行为。
- 未修改/删除/合并任何既有测试；既有回归测试按原样运行（见测试报告）。
- 测试计划 V3 澄清记录于 `DEL-036` 变更记录：N-03 拖拽边界断言在 resize/thrown 后执行；N-06 中等本地文案 `width >= 150` 断言；N-07 视觉副本具体触发步骤（`roam:true`、flag、两次 pointerdown/up、低强度、120ms 内测量）。N-05 实现提示已在代码中落实（live region 无裸 px 隐藏样式、`@keyframes pet-speech-fade`、`onPointerUp` 显式 `applyTransform()`）。

## 4. 自验证摘要（详版见 `DEL-043`）

| 命令 | 结果 |
|---|---|
| `cd frontend && npm run build`（token 门禁 + `vue-tsc --noEmit` + `vite build`） | 退出码 0，构建成功（14.32s；仅既有 chunk 体积告警） |
| `python3 frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py` | 26/26 断言 PASS（最终重跑） |
| `python3 frontend/tests/pet/run_pet_tests.py --only 9.2:ui,9.2R4:ui,10.6:core --timeout 180` | PASS=3 FAIL=0 UNKNOWN=0，52/52 断言 PASS |

环境：Node v22.18.0、npm 11.12.1、Python 3.11.13、Google Chrome 146.0.7680.80；时间 2026-12-24。

## 5. 已知边界与未覆盖项

- 极小视口上下两侧均放不下气泡时的 fallback（按较大空间一侧）未在本次自动化中覆盖；
- live region 属性/DOM 文本更新已测，但真实屏幕阅读器播报未验证；
- 未执行全量宠物测试（23 个测试中只执行 3 个回归子集）；跨浏览器/真机、深色/浅色人工视觉验收未执行；
- 视口 <80px 的 min/max-width 极端冲突未覆盖；`#fab-dock` 只断言不重叠，不要求中心对齐；
- 仅自验证，尚无独立实施审查或用户验收；未 Commit/Push/部署。

## 6. 与设计 V2 的一致性说明

实现与 `DEL-035` V2 一致；两处非阻断偏离/补充：

1. 菜单按钮 `line-height` 使用现有 token `var(--lh-tight)`（1.35）而非设计字面 `1.4`（N-05 允许采用现有 token），`min-height: 30px` 保持目标行高；
2. 测试计划 V3 按用户授权对 N-03/N-06/N-07 做澄清（`DEL-036` V3），设计/测试含义未变。

## 7. 待办

- 独立实施审查：已完成（`DEL-044` V2 `PASS`，无阻断）；
- 用户验收（待用户决定）；
- 验收后 Commit/Push/部署需另行单独授权。

## 变更记录

- V1（2026-12-24）：初始实施报告（23 项 UI 断言、52 项回归断言、构建通过）。
- V2（2026-12-24）：按独立实施审查 `DEL-044` 修正：`B-01` TC-008 双击验证改为 fresh reload 隔离并显式断言初始 neutral → 双击 jump/happy；`N-01` 未测量/测量失败时箭头默认 50%；`N-04` live region 同文案重复触发先清空再 nextTick 写回、超时分支同步重置布局；`N-05`/`N-06`/`N-07` 测试补齐 live region 超时清空/严格滚动与箭头边框断言/焦点显式断言与 reduced-motion fresh reload；`N-08` 测试 docstring 更新 V3；`N-09` Manifest/文档同步在登记复审时处理。审查状态：待复审。

# STAGE11-1 Test Report：桌宠 UI 重设计测试报告

## 首屏摘要（面向人）

- **一句话结论**：新增 26 项真实浏览器断言全部通过；既有桌宠回归子集 52/52 断言通过；前端构建（token 门禁、类型检查、打包）通过。
- **当前状态**：实现自验证完成，独立实施审查 V2 `PASS`（无阻断，残余非阻断项见 `DEL-044`）；待用户验收；测试结果不等于验收。
- **需要你做什么**：查看本报告与 `DEL-044` 独立实施审查结论，决定验收；当前无需操作。
- **关键要点**：
  1. 尺寸/气泡自适应/边界收拢/顶部翻转/箭头/菜单/设置/入口/焦点/live region/reduced-motion/交互回归均有真实 Chrome 断言证据；
  2. 既有回归执行 `9.2:ui`（24/24）、`9.2R4:ui`（19/19）、`10.6:core`（9/9）；未运行全量宠物测试；
  3. 未覆盖：极小视口上下不足 fallback、真实读屏播报、跨浏览器/真机、深色/浅色人工视觉验收。
- **未决问题 / 风险**：测试环境临时 Vite + 无头 Chrome；既有全部测试未全跑；实现者自验证非独立验证。

## 文档元数据

- Deliverable ID：`DEL-043`
- Stage ID：`stage11-1` / Task ID：`TASK-001`
- 日期：2026-12-24
- 关联设计/计划：`DEL-035` V2、`DEL-036` V3
- Version：`V2`（按独立实施审查修正后更新）
- 关联实施报告：`DEL-042` V2
- 被执行实现：`frontend/src/components/pet/PetLayer.vue`（SHA-256 `6e539edc6029682f535a6d817b1313118eddb1f58e1ad9b442210c1a5cabef8a`，2704 行 / 90330 字节）
- 环境：Node v22.18.0、npm 11.12.1、Python 3.11.13、Google Chrome 146.0.7680.80（Linux）
- 执行角色：Maintainer（自验证，非独立审查/非独立测试）
- 状态：待独立实施审查与用户验收

## 1. 执行记录与结果

### T-01 新 Stage 11.1 桌宠 UI 测试

- 文件：`frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`（590 行 / 39507 字节 / SHA-256 `92a4c56750d8a0d0c353015445b85e9d3bf8200af9707612b31a3937cea2bdb2`）
- 命令：`python3 frontend/tests/pet/stage11_1/test_stage11_1_pet_ui.py`（自带临时 Vite 随机端口 + 独立无头 Chrome CDP）
- 退出码：0；结果：`RESULT PASS total=26 failed=0`（初次运行 23 项时 B-01 缺陷被独立审查识别，修正并补齐 3 项断言后最终结果 26/26）
- 环境/方式：Vite 真实前端 + 无头 Chrome 加载 `/`；`fetch` mock 仅提供 `/api/userinfo`、`/api/tree`、`/api/tasks` 等测试夹具，不 mock 被测 UI 行为；localStorage 设置/位置夹具驱动场景。
- 断言明细（均 PASS）：

| 用例 | 实际断言/证据 |
|---|---|
| TC-001 | 源码静态检查：`PET_SIZE = 64`/`PET_W/PET_H = PET_SIZE`、两处 `visualCopyMaxX()`、无旧 44/45.5/`innerWidth - 68`/align 类；`PetLayer.vue` 作为被测源码 |
| TC-001 | `.pet` 64×64、`.pet-canvas` 64×64、阴影约 32×6、`pointer-events` auto/none、`.pet` computed z-index=2 |
| TC-001 | 视觉副本（roam=true、`visualPlayfulness` flag、双击触发）`.pet-visual-copy` 与 Canvas 64×64、pointer-events none、z-index=1 |
| TC-002 | 旧 44px 合法右缘坐标 `x=innerWidth-54` 加载后 pet.right ≤ innerWidth-10 |
| TC-002 | 拖出左边界后触发 resize，pet 收敛回 `left>=10`、`right<=innerWidth-10`、`top>=84`、`bottom<=innerHeight-10` |
| TC-003 | 中等本地文案气泡 width >56 且 ≥150px、font-size 13px、padding 8px/12px、aria-hidden=true |
| TC-003 | 短文案（喵！）更窄；超长文案宽 ≤ max-width（约 280px）、高度显著增加、无横向溢出 |
| TC-003 | Emulation 280px 宽视口下气泡 max-width=innerWidth-32（248px），left/right 保留 ≥12px 边距 |
| TC-004 | 左边缘：left≥12、right≤innerWidth-12、shiftX>0、箭头中心与 pet 中心差 ≤1.5px、arrowX 在 20px inset 内 |
| TC-004 | 右边缘：同上，shiftX<0、箭头中心误差 ≤1.5px |
| TC-005 | `y=84` + 长文案（高度>64px）：`.is-below` 存在、bubble.top ≥ pet.bottom+8、bubble 在视口内、箭头 borderTop/Left=solid 且 Right/Bottom=none => 朝上 |
| TC-005 | `y=400` 中部：无 `.is-below`，气泡在宠物上方且 top≥12 |
| TC-006 | 菜单按钮 font-size 13px、padding 4px/8px、min-height 30px、`.pet-menu` min-width 172px、overflow-y 严格为 auto |
| TC-006 | 设置分组标题 13px、说明与底部 note 12px |
| TC-006 | 320px 矮视口下菜单高度 ≤ innerHeight-16、overflow-y=auto 且 `scrollHeight > clientHeight`（确实可滚动） |
| TC-006 | 入口按钮 font-size 13px、computed bottom 16px、`#fab-dock` 存在时 `launcher.right <= dock.left`（不重叠） |
| TC-007 | `.pet-live-region` 常驻且 role=status/aria-live=polite/aria-atomic=true；真实 CDP Tab 键盘模态后 `.pet.focus()` 命中 `:focus-visible`（显式断言匹配布尔值），outline 非 none 且 offset 非 0 |
| TC-007 | showSpeech 后 live region 文本与气泡文案一致；视觉气泡 aria-hidden=true、pointer-events none；等待 3200ms 超时后 live region 文本清空且气泡消失 |
| TC-007 | 菜单按钮 focus-visible（经 CDP Tab 键盘模态）box-shadow 非 none |
| TC-007 | CDP `Emulation.setEmulatedMedia(prefers-reduced-motion: reduce)` + fresh reload 后触发气泡，`.pet-speech` animation-name = none |
| TC-008 | 单击显示气泡（pointer-events none，无 unhandled） |
| TC-008 | fresh reload 后初始 mood=neutral，独立双击（两次 pointerdown/up）后 `data-mood=happy` 且 `data-state=jump`（与单击 touch 隔离）；右键菜单打开、关闭宠物后 `.pet` 消失且 `.pet-launcher` 出现、无 unhandled |
| TC-008 | muted=true 时触发交互不显示 `.pet-speech` |
| TC-009 | 无异常、无 console error、无未处理 Promise rejection |

### T-02 既有桌宠回归测试子集

- 命令：`python3 frontend/tests/pet/run_pet_tests.py --only 9.2:ui,9.2R4:ui,10.6:core --timeout 180`（代码修正后重跑）
- 退出码：0；摘要：`PASS=3 FAIL=0 UNKNOWN=0 NOT_RUN=20 | assertions=52/52`
- 结果：`9.2:ui` 24/24、`9.2R4:ui` 19/19、`10.6:core` 9/9 全部 PASS（使用原测试文件，未修改断言）。
- 未执行：其余 20 个宠物测试（`NOT RUN`），未宣称全量通过。

### T-03 前端构建与静态门禁

- 命令：`cd frontend && npm run build`（`check-ui-tokens.mjs` + `vue-tsc --noEmit` + `vite build`）
- 退出码：0；输出摘要：`UI 设计系统门禁通过`；`✓ built in 14.32s`；仅有既有 chunk 体积 >500kB 提示。
- 静态核对：`PetLayer.vue` 中 `44`/`45.5`/`innerWidth - 68`/`align-left`/`align-right`/`speech.cls` 无残留；`visualCopyMaxX()` 定义 + 两处使用共 3 处。

## 2. 测试意图追溯与证明边界

- 追溯链：`DEL-035` §6 不变量 `INV-001`～`INV-006` → `DEL-036` V3 `TC-001`～`TC-009` → 本报告 T-01 26 项断言 → 实际执行结果 `PASS`。
- 已证明：真实浏览器 DOM 尺寸/computed style/几何 rect/CSS 变量/交互事件/键盘焦点/媒体模拟；既有 3 组回归测试选择器与核心行为；token 门禁与类型检查/构建。
- 未证明/未覆盖：
  1. 极小视口上下两侧均放不下气泡的 fallback 呈现（按设计选择空间较大一侧，未自动化）；
  2. 真实屏幕阅读器播报（仅验证 live region 属性与 DOM 文本更新）；
  3. 跨浏览器（Firefox/Safari）与真机移动端（窄视口测试在 280px 桌面路由下通过 Emulation 验证，未重载进入移动 `/m` 路由）；
  4. 视口 <80px 的 min-width/max-width 极端冲突；
  5. 全部 23 个宠物测试（仅运行 3 个回归子集，52 项断言）；
  6. 深色/浅色主题人工视觉比例验收、低端设备性能/长跑；
  7. 真实生产后端/部署环境（测试使用 API mock 夹具，非 Go/SQLite 后端集成）。
- 证明方式说明：
  - TC-003/005 通过替换 `.pet-speech` DOM 文本并触发 `resize` 验证 CSS 宽度/换行与重测路径，证明范围是 CSS 布局与 resize 重测，不证明真实业务存在超长文案路径（当前本地文案均为 10–12 字符）。
  - TC-002 严格边界断言在拖拽后 `resize` 节点执行（既有拖拽允许临时越界 `[-20, iWidth-PET_W+20]`，属既有行为不在本轮范围）。
  - 焦点测试使用 CDP `Input.dispatchKeyEvent` Tab 建立键盘模态后再 `focus()`，使 Chrome 命中 `:focus-visible`；已在测试脚本中注释并记录。

## 3. 发现与缺陷

- 测试执行中发现并修正的测试脚本问题（非产品实现缺陷）：
  1. 视觉副本触发需 `settings.roam=true` 与 `visualPlayfulness` flag（`canPlayVisualPlayfulness()` 门控），测试夹具已修正为独立 roam=true 场景；
  2. 在 <=900px 视口直接 reload 会进入移动 `/m` 路由导致桌面 PetLayer 不渲染；窄视口分支改为桌面路由加载后通过 CDP `Emulation.setDeviceMetricsOverride` 设为 280px，保持 PetLayer 挂载再验证 CSS `100vw - 32px` 分支（已在报告中声明边界）；
  3. `:focus-visible` 需键盘模态，使用 CDP Tab 键事件后聚焦验证，未降低断言。
- 未发现未修复的产品实现失败项；无测试被删除/合并/弱化。

## 4. 独立实施审查后的修正与重跑（V2）

- 独立实施审查（`DEL-044` V1）结论 `CONDITIONAL PASS`，唯一阻断项 `B-01`：原 TC-008 “双击 mood=happy”断言受前序单击 `touch()` 残留影响，未隔离证明双击路径；`DEL-043` V1 报告措辞超出断言证明范围。
- 修正：
  1. TC-008 拆分为独立用例：单击气泡用例 + fresh reload 后初始 `neutral` 的独立双击用例（断言 `mood=happy` 且 `state=jump`），并新增右键菜单/关闭宠物独立断言；
  2. `PetLayer.vue` 处理 `N-01`（未测量/失败时箭头默认 `50%`）与 `N-04`（同文案 live region 先清空再 nextTick 写回；超时分支重置布局）；
  3. 测试补齐 `N-05`（live region 超时清空）、`N-06`（菜单严格 `overflow-y:auto` + `scrollable`、箭头四边边框）、`N-07`（显式 `petFocusVisible`、reduced-motion 前 fresh reload 避免 busy 拦截）、`N-08`（docstring 引用 V3）；reload 增加最多 2 次尝试（for attempt in range(2)）以降低偶发导航竞态；
  4. `N-02`/`N-03`/`N-10` 保留为非阻断项（分别见 `DEL-044` 说明），未扩大范围处理。
- 重跑结果：`test_stage11_1_pet_ui.py` 26/26 PASS；既有回归 52/52 PASS；`npm run build` PASS（14.32s）。审查状态：待复审。

## 5. 结论

- 新 UI 目标断言 26/26 PASS（修正 B-01 及 N 项后最终重跑），既有回归子集 52/52 PASS，构建 PASS；测试证明范围如上，未覆盖项不当作通过。
- 本报告为 Maintainer 自验证记录，**不是独立实施验证或用户验收**；后续需独立实施审查与用户验收，Commit/Push/部署另行授权。

## 变更记录

- V1（2026-12-24）：初始测试报告（23 项 UI 断言、52 项回归、构建通过；后经独立实施审查发现 B-01 测试证据缺陷）。
- V2（2026-12-24）：按独立实施审查 `DEL-044` 修正 B-01 与 N-01/N-04/N-05/N-06/N-07/N-08 后重跑，更新为 26 项断言全部通过；新增 §4 记录修正与重跑证据。

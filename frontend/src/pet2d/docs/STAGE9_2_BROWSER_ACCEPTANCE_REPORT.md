# 阶段 9.2B-AC 真实浏览器验收报告

- 日期：2026-12-17
- 项目路径：`/data/workspace/tmp/workbench`
- 验收性质：只读真实浏览器验收（仅新增本报告；未修改源码、测试、配置、依赖或其他文档；未提交、推送或部署）
- 结论摘要：**核心场景在真实浏览器中基本通过（F-02 修复后生命周期/取消/恢复/重挂载无异常），但发现静态无事件页面快照老化导致 world 自主移动不启动/停滞的可复现局限 O-1，且页面滚动场景 UNKNOWN、文档滚动未被观察 O-2。建议“有条件验收通过”，不建议在 F-01/O-1/C1/F-03/F-05 未由人工明确接受前作为无条件正式归档。**

---

## 1. 测试环境

| 项 | 实际值 |
|---|---|
| 工作区 | `/data/workspace/tmp/workbench` |
| Git 分支 / HEAD | `main` / `43011a0` |
| 工作区状态 | 验收开始时存在前序阶段遗留的 42 项修改/未跟踪条目（9.x 业务、测试、文档等）；本次验收未改动任何项目源码/测试/配置/依赖/既有文档，仅新增本报告 |
| 前端访问地址 | `http://127.0.0.1:14091/`（仓库当前源码的 Vite 开发服务器；`VITE_API_TARGET=http://127.0.0.1:18091`） |
| 真实后端 | 使用仓库已有 `./build/workbench -config config.yaml` 启动隔离实例，`127.0.0.1:18091`；临时数据库 `/tmp/pet-acceptance/workbench.db`、临时日志/静态目录 `/tmp/pet-acceptance/logs`、`/tmp/pet-acceptance/static`；未连接/修改既有真实数据库 |
| 既有开发服务 | 工作区原有 Vite `0.0.0.0:4000` 与后端 `*.:8001` 在验收期间保持运行且未触碰；既有真实数据库/现有用户凭据未使用 |
| 浏览器自动化 | `@playwright/cli 0.1.22`（现有全局工具，未安装新依赖）；临时配置文件 `/tmp/pet-acceptance/pw-config.json`（位于仓库外，仅设置无沙箱 Chromium 启动参数与 1440×900 视口） |
| 浏览器 | 系统 Google Chrome **146.0.7680.80**（`/opt/google/chrome/chrome`），运行产物 User-Agent：`Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/146.0.0.0 Safari/537.36`；真实 Chromium 无头模式 |
| 视口 | 主验收视口 1440×900；resize/滚动场景实际切换为 1280×720、1280×520、1280×420 |
| 测试账号 | 仅在隔离临时数据库通过真实 `/api/set-password` 创建 `petac@example.com`；浏览器通过真实登录页面 UI 登录（无 API mock、无 `window.fetch` 拦截、无 `Math.random` 覆盖、无 localStorage 预置开关） |
| 验收后清理 | 已关闭 Playwright 浏览器，已停止本次临时后端（PID 867404）与临时 Vite（PID 868362）；端口 14091/18091 已关闭；现有 4000/8001 服务保留 |

说明：
- 由于验收开始前已有真实开发服务（4000/8001）连接既有 302MB 真实数据库且没有已知真实用户密码，为避免修改既有用户数据/设置并保证“首次进入默认状态”，使用同一仓库源码/已有后端二进制启动隔离临时数据库与独立 Vite 实例。除隔离环境准备外，所有 pet 开关均由真实设置面板点击切换，所有页面路由/拖动/抛掷/右键/关闭/重开均由真实浏览器输入事件驱动。
- 登录页未认证时曾出现一次 `/api/inbox` 401 控制台错误（登录页既有轮询行为）；登录后至验收结束最终控制台检查：**Errors: 0, Warnings: 0**。
- 证据截图/日志位于仓库外 `/tmp/pet-acceptance/shots/`（24 张 PNG）与 `/tmp/pet-acceptance/logs/`，未写入项目仓库。

### 1.1 观测方法

- **真实位置证据**：通过浏览器读取 `.pet` 的真实 DOM `getBoundingClientRect()`（而非仅读取 `pos`/状态变量）并沿时间采样，计算实际矩形位移、步长/速度、是否越出快照 `contentArea`/视口；关键节点用真实页面截图目视确认。
- **真实交互**：Playwright 真实鼠标点击/右键/拖拽/滚轮、键盘 Escape、视口 resize、真实页签导航、真实设置面板开关点击、真实 sidebar 折叠/展开按钮。
- **状态诊断仅作辅助**：`window.__petWorldMove` / `window.__petRuntime` DEV 只读诊断用于补充目标所有权、事件原因、快照 revision/pageEpoch，不单独作为移动成功依据；成功移动均以真实 DOM 矩形随时间变化 + 截图确认。
- **静态截图局限**：细微动画闪烁无法由单帧截图完全证明，已结合连续采样、单 `.pet`/单 canvas 数量、真实渲染截图和零控制台错误综合判断，细微视觉闪烁仍列为残余 UNKNOWN（F-05）。

---

## 2. A–F 场景逐项结果

### A. 双开关 — **PASS（A5 附 O-1 局限）**

| 子项 | 状态 | 操作步骤 | 真实浏览器可观察结果 / 证据 |
|---|---|---|---|
| A1 首次进入默认关闭 | **PASS** | 全新隔离数据库 + 新浏览器配置登录首页，打开桌面伙伴设置面板 | `localStorage['wb-pet-feature-flags']` 为 `null`（默认两开关均 false）；设置面板“页面几何感知”“内容区自主移动”均 `aria-checked=false`；“启用桌面宠物”默认关闭；`world.active=false`、`hasSnapshot=false`。截图 `01-pet-settings-default.png` |
| A2 仅开启几何感知，不触发 world 移动 | **PASS** | 启用桌宠（两开关仍关闭，先观察 floor 基线）；右键桌宠→设置→仅点击“页面几何感知”→完成；唤醒后将鼠标移开，连续采样 9.5s | 几何开启后 flags=`uiWorldGeometry:true, uiWorldMove:false`，持久化 v1 正确；Observer `active=true, eventSubscriptions=3, ResizeObserver/IntersectionObserver=true, scrollListenerCount=6`，快照 `revision=2, pageEpoch=1, contentArea={x:72,y:0,w:1360,h:896}`。9.5s 采样 80 点：`floorTargetSamples=26`、`worldTargetSamples=0`；真实 DOM 矩形 x 从 942.9 移动到 494.6~942.9、y 345.7~655.9（floor 真实漫游）；状态 idle/run/walk/groom。无 world 目标。截图 `02-pet-enabled-flags-off.png`、`03-geometry-only.png` |
| A3 关闭几何感知，观察停止 | **PASS** | 右键桌宠→设置→点击关闭“页面几何感知”→完成 | flags 双 false 并持久化；`world.active=false, pageActive=false, hasSnapshot=false, regionCount=0, eventSubscriptions=0, resizeObserverActive=false, intersectionObserverActive=false, scrollListenerCount=0, resizeListenerActive=false, visibilityListenerActive=false`；`snapshot=null`。 |
| A4 单独开启移动，不隐式开启几何 | **PASS** | 右键→设置→仅点击“内容区自主移动”→完成 | 开关几何保持 false、移动 true；持久化 flags `uiWorldGeometry:false, uiWorldMove:true`；设置面板显示“内容区自主移动需要同时开启‘页面几何感知’后才会生效；未开启时仍使用原有漫游。”； Observer 保持 `active=false, eventSubscriptions=0, RO/IO=false`，`snapshot=null`；采样 5.3s `worldTargetSamples=0`、owner 仅 none（期间桌宠进入 sleep，无 world 移动）。截图 `04-move-only-no-geometry.png` |
| A5 双开关都开启后 world 自主移动 | **PASS（附 O-1）** | 打开设置再点击开启“页面几何感知”；关闭面板后在快照新鲜窗口内观察 | flags 双 true 并持久化；Observer active，新快照；在快照新鲜且本地规则选中 walk 的尝试中成功进入 world 目标并真实移动（见 B）。**同时观察到静态无事件页面等待/动作延迟后快照 5s 老化，world 目标不再产生（见 O-1）**。截图 `05-both-on.png`、`06-world-move-mid.png` |

### B. 自主移动 — **PASS（核心观察通过；附 O-1/O-3 限制）**

| 子项 | 状态 | 实际观察 / 证据 |
|---|---|---|
| 三花猫在页面内容区域内移动 | **PASS** | 在首页（1440×900，双开关 true，快照新鲜）真实观察：world 目标启动时 `petWorld.targetOwner='world', hasActiveWorldMove=true, target=(249.47,109.85)`，`lastEvent={type:'start',reason:'world'}`；真实 DOM 矩形连续采样 40 点，x/y 从 (74.88,695.32) 移动到目标 (249.47,109.85)，历时约 3.49s，状态 `run → idle`；`worldSamples=29, floorSamples=0`。截图 `06-world-move-mid.png`（移动中三花猫渲染正常）、`23-after-reopen-world-move.png`（到达目标位置）。 |
| 不跑出内容区域 | **PASS** | 对 world 移动全过程按快照 `contentArea={x:72,y:0,w:1360,h:896}` 检查宠物完整矩形（x≥72,y≥0,right≤1432,bottom≤896）：上述首页移动 `boundsViolations=0`、`targetInsideContentArea=true`；F 场景重开后移动 `boundsBad=0`；E 恢复移动 `boundsViolations=0`。注：原有 floor 漫游允许越出页面内容区（例如 flags 关闭基线采样 minX=48.8 < 72），属既有 floor 行为；world 移动无越界。 |
| 无明显闪烁/瞬移/卡死/持续抖动 | **PASS（细微视觉闪烁残余 UNKNOWN，O-3）** | 多次真实移动采样显示位置连续变化：B 首页移动 3.49s 完成、单目标直达、无卡死；F 重开移动 30 点中 29 个 world 采样，按时间归一化最大速度 132.4px/s（walk/run 合理速度量级），单次目标启动、单 `.pet`/单 `.pet canvas`、无重复 target start；E 恢复移动 24 点（23 world，maxStep 11.68px/80ms）到达目标。截图中猫渲染完整无异常/裁切。未观察到明显瞬移/明显闪烁/卡死/持续抖动；静态截图无法证明逐帧无任何细微闪烁，保留 O-3 UNKNOWN。 |
| 原有 floor 漫游正常工作 | **PASS** | 登录后首次启用桌宠、双开关均关闭时采样 11.9s：真实 DOM x 从 518.4 变化到 1195（min 48.8），y 359.2~708，状态 groom/idle/run，`floorTargetSamples=64, worldTargetSamples=0`，实际移动步长连续（maxStep 35.3px/120ms）；A2 几何-only 下 floor 同样实际移动 26 个采样。 |

**观察 O-1（真实浏览器重现的静态快照老化局限，关联 F-01/F-05）**：
- 双开关开启、桌宠启用，在**无滚动/无 resize/无路由变化的静态页面**刷新后：
  - 尝试 1：等待 6.5s 未出现任何 world 目标（`worldSamples=0, owners=['none']`），状态 idle→stretch→sit，快照 `revision=2`，`age` 从 ~0 增长至 **6299ms**（>5000ms）；未发生真实位移。
  - 同页面另一轮 16s 轮询未出现 world 目标，最终进入 floor 目标/floor walk（`owner='floor'`），期间快照 age 已达 45s；恢复/刷新后仍可观察到 stale 快照拒绝建议。
  - `/file` 路由下连续 5 次全新加载（均先进入 idle→sit/stretch 非 walk 动作），5/5 未出现 world 目标；首轮快照年龄在小动作结束后已 >5s。
- 当快照新鲜（如刚加载/刚 resize/点击开关后）且本地规则选到 walk（代码概率 0.62）时，world 目标正常产生并真实移动。
- 结论：**5s 快照有效期 + 事件驱动 Observer（无定时刷新）+ 动作耗时（sit 3.2–4.8s）会在静态页面上使快照在下一个可调度点之前/期间过期，导致双开关开启后可能长时间甚至持续不启动 world 自主移动，直到出现 scroll/resize/route 等事件刷新快照。** 这是真实浏览器可观察的功能局限，不满足“双开关开启即稳定开始内容区自主移动”的直觉预期；作为 **FAIL 观察项 O-1** 记录（非本次新代码回归，与 F-01 标定/无事件快照老化 UNKNOWN 一致）。

### C. 页面布局变化 — **部分 PASS / UNKNOWN（滚动 UNKNOWN）**

| 子项 | 状态 | 操作步骤 | 真实浏览器结果 / 证据 |
|---|---|---|---|
| C1 页面滚动 | **UNKNOWN / NOT RUN（真实条件不可复现）** | 在首页正常视口（1440×900、1280×720）及高度 1280×520/420 检查 `.main` 可滚动性；world 目标激活时在 `.main` 上用真实鼠标滚轮滚动；另在 1280×420 于 activity-bar 上滚轮滚动文档 | 真实页面结构：首页 `.home` `overflow-y:hidden`，`.main` 在 1440×900/1280×720/1280×420 下 `scrollHeight===clientHeight`（900/720/420），**不存在可滚动的布局根内容**；world 目标激活时 `.main.scrollTop` 保持 0（未产生滚动事件），world 目标继续移动 30 个采样、maxStep 8.34px/80ms、bounds0，但这不是“滚动后重校验”。在 1280×420 对 activity-bar 真实滚轮可使文档 `window.scrollY:0→52`，但快照 `revision` 保持 9 不变、`contentScrollMoved=false`（`UIWorldObserver` 只绑定 layoutRoot 及授权区域到 layoutRoot 的祖先链，不绑定 document/window）；因此**无法在空数据真实 App 中完成 layoutRoot 滚动刷新验证**，标记 UNKNOWN，并记录 O-2 文档滚动未被观察的边界风险。截图 `09-after-scroll-world.png` |
| C2 浏览器窗口 resize | **PASS** | world 目标激活时（1440×900，目标 `(351.52,170.69)`，真实矩形 `(113.69,637.41)-(289.69,819.41)`）真实 `setViewportSize(1280,720)`，随后采样 1.8s | 150ms 内：`targetOwner='none', hasActiveWorldMove=false, target=null, state='idle'`，`lastEvent={type:'cancel',reason:'resize'}`；快照 `revision 2→3`，新 `contentArea={x:72,y:0,w:1200,h:720}`；真实矩形被安全约束为 `(136.81,528)-(312.81,710)`，`bottom 710 ≤ 720`、视口内；18 个采样 owner 仅 none，状态 idle/groom，无旧目标复活；`worldResumedWithin1800ms=false`。截图 `07-before-resize-world-active.png`、`08-after-resize.png` |
| C3 内容区域尺寸变化 | **PASS** | `/file` 路由，world 目标激活（目标 `(1023.53,532.45)`，`validatedRevision=2`，`contentArea={x:336,y:0,w:1096,h:896}`）；真实点击 `.sidebar-toggle` 折叠侧栏，等待并采样；再点击展开侧栏，等待并采样 20 点 | 折叠侧栏：`contentArea x 336→72, width 1096→1360`，`revision 2→4`，`validatedRevision 2→4`，目标继续有效，真实 DOM 从 x1151.2 移动到 1123.8→…→1034.09，全程 walk 且 insideArea=true；折叠后 15 个采样 world 均有效。展开侧栏：`contentArea x 72→336, width 1360→1096`，`revision 4→6`，`validatedRevision 4→6`，目标继续，真实矩形最终到达 `(1023.53,~509)`；展开后 20/20 采样均在 contentArea 内，`expandMinX=1023.53`，状态 walk→idle/stretch。截图 `13-file-before-sidebar-collapse.png`、`14-file-after-sidebar-collapse.png`、`15-file-after-sidebar-expand.png` |
| C4 路由切换 | **PASS** | 首页 world 目标激活（目标 `(1115.51,626.2)`，真实矩形 `(497.94,102.46)`，state run）；真实点击左侧“文件”导航进入 `/file`；立即 120ms 采样、600ms 后采样并跟踪 1.8s | 120ms 内 URL 变为 `/file`，`targetOwner='none', hasActiveWorldMove=false, target=null, state='idle'`，`lastEvent={type:'cancel',reason:'route-change'}`；新世界上下文 `pageEpoch:1→2, revision:3→4`，新 `contentArea={x:336,y:0,w:1096,h:896}`；宠物真实矩形 `(545.74,142.99)-(721.74,324.99)` 位于新 contentArea 内；1.8s 采样 `oldTargetRevived=false`，随后新 world 目标 start 时间 `1797488976744` 晚于路由切换并发生新移动。截图 `11-before-route-switch.png`、`12-after-route-switch.png` |

**观察 O-2（UNKNOWN / 边界风险）**：真实浏览器在 1280×420 下文档可滚动（`window.scrollY 0→52`），但 `UIWorldObserver` 未观察 document/window 滚动，快照未刷新（revision 未变、`contentScrollMoved=false`）；`/file` 等页面若滚动发生在内部列表容器而非 `.main` 根，同样不在现有 scroll 绑定范围。空数据下 `.main` 滚动场景无法验证，需后续用真实长内容/滚动容器专项确认（关联 F-05/F-01）。

### D. 用户交互优先级 — **PASS**

| 子项 | 状态 | 操作步骤 | 真实浏览器结果 / 证据 |
|---|---|---|---|
| D1 拖动桌宠 | **PASS** | world 目标激活（目标 `(256.81,114.22)`，真实矩形 `(881.73,473.71)`，state run）；真实鼠标移到桌宠中心按下、移动 `+170,+70`（8 步）、读取拖动中状态、松开并采样 1.5s | 按下 50ms 后：`targetOwner='none', hasActiveWorldMove=false, target=null, state='idle'`，`lastEvent={type:'cancel',reason:'user-drag'}`；拖动中 state=`drag`，真实矩形变为 `(1044.92,539.8)`，实际位移 `dx=+163.19, dy=+66.09`（跟随鼠标）；松开后 state=`thrown`，真实矩形继续到 `(1179.22,670.35)`；随后 1.5s 采样 owners 仅 none，states thrown/idle，`oldTargetRevived=false`，旧目标未复活。截图 `16-during-drag.png`、`17-after-drag-release.png` |
| D2 抛掷桌宠 | **PASS** | 单独重新获取 world 目标（目标 `(1115.17,626)`，state run，起点约 x389,y670）；真实鼠标按下快速向上/右移动 `+190,-130`（2 步、约 20ms 后释放）；80ms 后连续采样真实矩形 14 点约 1.1s | 释放后首采样：state=`thrown`，`owner='none', activeWorld=false, target=null`，`lastEvent={type:'cancel',reason:'user-drag'}`；真实矩形从 `(693.53,442.66)` 变化到 `(608.7,369.58)`（真实抛掷轨迹），`states=['thrown']`、`owners=['none']`、`boundsOk=true`、`oldRevived=false`。截图 `24-after-throw.png` |
| D3 打开右键菜单 | **PASS** | world 目标激活（目标 `(1101.03,617.57)`，真实矩形 `(367.9,600.73)`，state run）；真实右键点击桌宠中心，等待 180ms 与 900ms；Escape 关闭后等待 700ms | 右键后：菜单可见（前 4 项“摸摸头/跳一下/扑一下/坐下”），`targetOwner='none', hasActiveWorldMove=false, target=null`，`lastEvent={type:'cancel',reason:'menu-open'}`；菜单打开 900ms 期间真实矩形保持不变 `(367.9,600.73)`（`rectStaticDuringMenu=true`）；Escape 关闭菜单后 owner 仍 none、目标仍 null、`oldTargetRevived=false`。截图 `18-context-menu-while-world-target.png` |
| D4 关闭桌宠 | **PASS** | world 目标激活（目标 `(1095.15,614.06)`，state run，observer active/subs3）；真实右键→点击菜单“关闭宠物”；250ms 与 1.75s 后检查 | 右键先取消目标（`cancel/menu-open`）；点击关闭后 250ms：`.pet` 数量 0、`.pet-layer` false、canvas 0、`.pet-launcher` 显示；Observer `active=false, eventSubscriptions=0, RO/IO=false, scroll0, resize/visibility false, hasSnapshot=false, snapshot=null`；`petWorld={owner:'none', activeWorld:false, target:null, state:'idle'}`；flags 仍双 true 未丢；`wb-pet-settings.enabled=false`；1.75s 后仍保持关闭、无桌宠 DOM/无新移动；`remainedClosed=true`。截图 `19-after-close-pet.png` |

说明：D4 中右键打开菜单会先触发既有 `menu-open` 取消，因此 `lastEvent.reason` 为 `menu-open` 而非 `pet-disabled`；从真实用户操作顺序看，world 移动在打开菜单时已停止，关闭后未再恢复。

### E. 几何感知关闭与恢复 — **PASS**

| 子项 | 状态 | 操作步骤 | 真实浏览器结果 / 证据 |
|---|---|---|---|
| E1 移动中关闭几何感知，停止并清理旧目标 | **PASS** | 重新开启桌宠并取得 world 目标；右键→设置（菜单打开先触发 menu-open 取消旧目标）；在设置面板保持打开状态下将鼠标移离桌宠，并将视口 1440×900→1439×899→1440×900 做真实 1px resize 刷新快照（modalOpen=true，快照 rev3 age107ms）；等待新的 world 目标在 settings 打开时启动；随后真实点击关闭“页面几何感知”开关 | 新 world 目标确实在设置面板打开时启动：`owner='world', active=true, target=(389.41,193.29), state='run', lastEvent start at 1797489271897, snapshot rev4 age1045ms`，真实矩形约 `(799.82,616.43)`；点击关闭几何开关 120ms 后：`flags.uiWorldGeometry=false, uiWorldMove=true` 并持久化 v1；Observer `active=false, eventSubscriptions=0, RO/IO=false, scroll0, resize/visibility=false, snapshot=null`；`petWorld.owner='none', activeWorld=false, target=null`，**`lastEvent={type:'cancel',reason:'feature-disabled'}`**（发生在关闭动作后）；真实矩形 `(767.1,582.69)`；随后 1.6s 16 个采样 owner 仅 none、worldSamples=0、`oldRevived=false`（未继续使用旧目标）。注：正常从主界面打开设置会先经过右键菜单，`menu-open` 会先取消世界目标；本项通过保持设置面板打开+真实 resize 刷新快照，获得了“world 目标活跃时直接关闭几何开关”的真实浏览器证据。截图 `20-modal-open-world-target-active.png`、`21-geometry-off-modal.png` |
| E2 重新开启后恢复，不复用失效目标 | **PASS** | 在仍打开的设置面板点击重新开启“页面几何感知”；等待 600ms；关闭设置；鼠标移离桌宠；观察新 world 目标并跟踪移动 | 重新开启后：flags 双 true 持久化；Observer `active=true, pageEpoch=2, revision=6`，快照 `age=374ms`，`contentArea={x:72,y:0,w:1360,h:896}`。重新开启时间戳 `reenabledAt=1797489287886`；随后自然调度首轮即找到新 world 目标：`target=(973.05,541.26)`（≠ 关闭前的 `(389.41,193.29)`），`start.at=1797489289831 ≥ reenabledAt`，`validatedRevision=6`；真实 DOM 从 `(768.72,582.37)` 连续移动 24 点（23 world，maxStep 11.68px/80ms）到达 `(973.05,541.26)`，state walk→idle，`boundsViolations=0`；未出现旧目标复活。截图 `22-recovered-world-move.png` |

### F. 重新挂载（关闭桌宠→重新打开） — **PASS**

| 操作步骤 | 实际观察 / 证据 | 状态 |
|---|---|---|
| 取得 world 目标（旧目标 `(655.58,351.98)`）后右键→关闭宠物；等待 300ms 与 1.3s；再点击 launcher→设置→启用桌面宠物→完成；观察重开瞬间与随后 5s 新目标 | **关闭后**：`.pet=0`, canvas=0, launcher=true；Observer `active=false, eventSubscriptions=0, snapshot=null`；`owner='none', activeWorld=false, target=null, state='idle'`；1.3s 后保持相同，无残留目标/移动。**重开后**：`.pet=1`, canvas=1，真实矩形 `(1177.79,587.37)`（保留位置，无瞬移到旧目标），state idle，`owner='none', activeWorld=false, target=null`，`lastEvent` 仍为关闭前 `cancel/menu-open`，快照 `rev=4, pe=2, age=270ms, contentArea={x:72,y:0,w:1360,h:896}`。**新目标**：找到新 world 目标 `target=(992.44,552.82)`，`lastEvent={type:'start',reason:'world',at:1797489323486}` 且 `at ≥ 重开时间`，与旧目标不同（`oldRevived=false`）；随后真实矩形连续移动，30 个采样中 29 个 world，状态 walk→idle，时间归一化最大速度 `132.4px/s`，`boundsBad=0`，`dupStart=0`（仅一个 `.pet`、一个 canvas、同一目标仅一个 start 事件）。**结论**：未观察到旧目标复活、重复移动、多个动画循环、重复启动或异常定时行为；未观察到异常抖动/瞬移。截图 `23-after-reopen-world-move.png` | **PASS** |

说明：真实浏览器中未直接读取私有 timer/rAF 队列，属于不可直接内省项；本节以可观察的单实例 DOM/canvas、单目标 start 事件、受控速度轨迹、无控制台异常、无旧目标复活综合判定，未发现异常重复循环/定时行为。内部精确调度器泄漏检测仍由既有自动化测试覆盖（不在本次浏览器验收结论中冒充直接观测）。

---

## 3. 实际浏览器证据索引

| 编号 | 文件（位于 `/tmp/pet-acceptance/shots/`） | 内容 |
|---|---|---|
| 1 | `01-pet-settings-default.png` | 首次进入：双开关默认关闭、隐私说明 |
| 2 | `02-pet-enabled-flags-off.png` | 启用桌宠、双开关关闭基线 |
| 3 | `03-geometry-only.png` | 仅几何感知开启设置状态 |
| 4 | `04-move-only-no-geometry.png` | 仅移动开启、几何关闭 + 依赖提示 |
| 5 | `05-both-on.png` | 双开关开启、Observer 活跃 |
| 6 | `06-world-move-mid.png` | 首页 world 移动中三花猫实际渲染 |
| 7 | `07-before-resize-world-active.png` | 1440×900 world 目标激活，resize 前 |
| 8 | `08-after-resize.png` | 1280×720 resize 后安全回退，猫在视口内 |
| 9 | `09-after-scroll-world.png` | 滚动尝试后 world 仍有效（`.main` 未产生滚动） |
| 10 | `10-file-route.png` | `/file` 路由/布局检查 |
| 11 | `11-before-route-switch.png` | 首页 world 目标激活，切换前 |
| 12 | `12-after-route-switch.png` | 切换到 `/file` 后猫在新内容区渲染 |
| 13 | `13-file-before-sidebar-collapse.png` | `/file` 侧栏展开、world 目标激活 |
| 14 | `14-file-after-sidebar-collapse.png` | 折叠侧栏后内容区变化，猫仍在区域内 |
| 15 | `15-file-after-sidebar-expand.png` | 展开侧栏后目标/位置仍有效 |
| 16 | `16-during-drag.png` | 拖动中真实矩形跟随鼠标 |
| 17 | `17-after-drag-release.png` | 松开后 thrown/无旧目标 |
| 18 | `18-context-menu-while-world-target.png` | 右键菜单打开、world 目标已取消 |
| 19 | `19-after-close-pet.png` | 关闭桌宠后仅 launcher、无猫 |
| 20 | `20-modal-open-world-target-active.png` | 设置面板打开时 world 目标仍活跃（resize 刷新快照后） |
| 21 | `21-geometry-off-modal.png` | 几何关闭、移动仍开，world 目标取消/观察器停止 |
| 22 | `22-recovered-world-move.png` | 重新开启几何后新目标恢复真实移动 |
| 23 | `23-after-reopen-world-move.png` | 关闭再打开后新目标到达位置 |
| 24 | `24-after-throw.png` | 抛掷后 thrown 状态/真实位移 |

日志：`/tmp/pet-acceptance/logs/backend.log`、`vite.log`、`preview.log`（临时实例运行日志）。

控制台：登录后至最终检查 `Total messages: 2 (Errors: 0, Warnings: 0)`；无未处理异常/无 pet 相关 console 错误。

---

## 4. FAIL 与 UNKNOWN

### 4.1 FAIL / 观察项

1. **O-1（影响：中；状态：真实浏览器 FAIL 观察，关联 F-01/F-05）— 静态无事件页面快照老化导致 world 自主移动不启动/停滞**
   - 证据：双开关开启、桌宠启用，在静态首页刷新后 6.5s 内无 world 目标（`worldSamples=0`，states idle/stretch/sit），快照 age 增长到 6299ms（>5000ms）；另一轮 16s 静态轮询无 world 目标最终转 floor；`/file` 5 次全新加载均因首个动作非 walk 未产生 world 目标。
   - 影响：真实用户在静态页面打开双开关后，若自然调度先进入坐/伸懒腰/洗脸或桌宠睡眠，等下一个调度点时快照已超过 5s 有效期，world 移动会停止/不启动，直到 scroll/resize/route 等刷新事件；不符合“开启后稳定开始内容区自主移动”的预期。
   - 说明：这是现有事件驱动 Observer + 5000ms/4000ms 标定的可观察局限，非本次 R1 生命周期修复回归；但真实浏览器证据说明 F-01 不能仅凭既有自动化测试判定合理，需人工决定是否接受或后续标定/刷新策略专项验证。

2. **C1 页面滚动 — UNKNOWN / NOT RUN（见 §2 C1、O-2）**
   - 证据：真实空数据 App 下 `.main` 在 1440×900/1280×720/1280×420 均无可滚动溢出，`.home` overflow hidden；真实滚轮在 `.main` 上未改变 `scrollTop`；在 1280×420 文档滚动 `window.scrollY:0→52` 后快照 revision 保持 9 不变、`contentScrollMoved=false`。
   - 影响：无法在本次真实空数据环境验证“布局根滚动后重新校验”；同时文档滚动未被现有 Observer 观察是边界风险（O-2，低/中风险 UNKNOWN）。不将状态变量/模拟测试当作本场景 PASS。

### 4.2 UNKNOWN 与保留问题

| 项 | 状态 | 本次真实浏览器补充说明 |
|---|---|---|
| **F-01**：5000ms 最大快照年龄 / 4000ms TTL 缺少真实浏览器实测依据 | **UNKNOWN（仍未解决）** | 本次真实浏览器观察到快照 5s 老化导致静态页面 world 停发的实际现象（O-1），但未做性能微基准/长时稳定性/多场景标定测量；仍不能认定参数安全/体验合理，需专项验证或人工明确接受。 |
| **F-03**：Host 独立替换边界 | **UNKNOWN（仍未解决）** | 本次验收仅覆盖正常 App 生命周期（关闭桌宠/路由/组件重开），未构造 Host 独立销毁/替换而 PetLayer 保持挂载的真实浏览器场景；按约定不扩大范围。 |
| **F-05**：真实 DOM 位移、人工浏览器验收、pinch zoom / CSS transform 等 | **UNKNOWN（仍未解决）** | 本次已补充真实无头 Chromium 的 DOM 矩形连续位移/边界/交互证据，但未进行**人工桌面浏览器目视验收**、未做 pinch zoom/visualViewport/CSS transform、未对细微逐帧闪烁做高帧率视觉判定；F-05 保持 UNKNOWN。 |
| **F-04**：DEV 诊断 `invalid` 被 `cancel` 覆盖 | **未处理（仅 DEV 调试信息）** | 本次真实浏览器仅在辅助诊断看到 `feature-disabled`/`menu-open`/`user-drag`/`resize`/`route-change` 等 cancel 事件；未改变代码，按约定不处理。 |
| 细微视觉闪烁/帧级渲染质量（O-3） | **UNKNOWN（残余）** | 单帧截图/连续 DOM 位置采样未发现异常，但无高帧率录屏逐帧分析，不能证明不存在任何细微帧级闪烁。 |
| 真实后端/生产嵌入构建验收 | **UNKNOWN/边界** | 本次使用真实 Go 后端 API + 临时 SQLite + 当前源码 Vite dev 前端；未修改/重建 Go 嵌入二进制，未验证生产 dist/嵌入静态资源下的同样表现（生产 dist 此前由 R1 构建通过）。 |

---

## 5. 是否建议正式归档阶段 9.2B

**建议：有条件验收通过；不建议作为“无条件正式归档”。**

理由：
- 真实 Chromium 浏览器中，A–F 的核心交互验证通过：双开关默认关闭与独立控制、几何关闭清理、world 目标真实移动且不越出内容区、resize/sidebar 内容区变化/路由切换的取消与重校验、本地 floor 漫游保持、拖动/抛掷/菜单/关闭的即时抢占与停止、几何关闭后的 Observer 资源清理和重新开启后的新目标恢复、关闭再打开后无旧目标复活/单实例单轨迹。
- 但存在两类不能忽略的验收保留项：
  1. **O-1 / F-01（真实浏览器可复现 + 参数 UNKNOWN）**：静态无事件页面快照 5s 老化后 world 移动会不启动/停滞，且 5000/4000 参数无实测性能/体验依据。若正式归档代表“用户开启后稳定工作”，该限制需产品/技术负责人明确接受，或立项做刷新策略/参数专项验证（例如按需刷新边界、TTL/动作时长协调、真实用户活动测量）。
  2. **C1/O-2 页面滚动 UNKNOWN**：真实空数据页面无法滚动布局根，且文档/嵌套容器滚动未在现有 Observer 绑定中，需补真实长内容页面滚动验证并决定是否记录为已知限制。
- F-03、F-05、F-04 状态与 R1 审计报告保持一致，本次未解决；真实浏览器补充证据不能替代 F-05 的人工验收/pinch/CSS transform 验证。

因此建议：
- 可将 9.2B 标记为 **条件验收通过（Conditional Acceptance）**，F-02 已关闭、AC 核心交互项通过；
- **在人工明确接受 O-1/F-01 与 C1/O-2，或完成专项验证后，再作为无条件正式归档**。本次验收不自动修复、不扩大范围，等待人工审查。

---

## 6. 只读声明

本次验收仅新增本报告文件 `frontend/src/pet2d/docs/STAGE9_2_BROWSER_ACCEPTANCE_REPORT.md`；未修改源码、测试、配置、依赖或既有文档；未提交、推送、部署；已停止本次临时浏览器/后端/Vite 实例并保留既有 4000/8001 开发服务。验收完成后停止，等待人工审查。

# `frontend/src/pet2d` — Workbench 2D 桌宠引擎

Workbench 正式桌宠唯一使用的 2D 桌宠引擎（`PetLayer.vue` + `Pet2D.vue`），以及独立测试台 `pet2d-lab.html`。  
当前正式默认角色为 **`calico-cat`（三花小猫）**：依据用户 2026-12-16 参考图原创制作，位于 `assets/calico-cat/`（11 动作 / 144 帧 / 352×352 透明 WebP / `manifest.json`，由 `frontend/scripts/pet2d/gen-calico-cat-2d.py` 生成）；旧 `cat` 技术占位已移除。3D 桌宠、旧 2D 引擎与重复素材已退役清理。

相关文档：
- 设计总览：`docs/12-pet-design.md`
- 素材规范：`docs/ASSET_SPEC.md`
- 角色设计方案：`docs/CHARACTER_DESIGN.md`
- 第三方边界：`docs/THIRD_PARTY_NOTICES.md`
- 素材来源：`frontend/src/assets/pet/CREDITS.md`
- 历史测试报告：`reports/TEST_REPORT.md`（第二/三阶段）、`reports/STAGE4_REPORT.md`（第四阶段）、`reports/STAGE5_REPORT.md`（第五阶段）

## 快速体验

```bash
cd frontend
pnpm dev
# 独立测试台（仅开发服务器）：http://127.0.0.1:4000/pet2d-lab.html
# 正式入口：首页启用“桌面伙伴”
```

`pet2d-lab.html` 仅由 Vite 开发服务器提供，不是 `vite build` 入口，不进入生产 `dist/`。

## 目录结构

```text
frontend/src/pet2d/
├── components/Pet2D.vue            # 2D 渲染宿主：受控模式（正式 PetLayer）+ 独立模式（测试台）
├── core/
│   ├── types.ts                    # manifest / Clip / 角色 / 行为配置 / 快照 / 诊断类型
│   ├── appConfig.ts                # config/manifest.json 解析与默认行为配置
│   ├── SpriteLoader.ts             # 内置角色自动发现 + 8×9 兼容包加载 + 尺寸/别名/fallback 校验
│   ├── AnimationPlayer.ts          # 非均匀帧时长、循环/一次性、完成事件、交叉淡入
│   ├── SpriteRenderer.ts           # Canvas 2D（DPR≤2、镜像、视线/按压、fallback 占位图）
│   └── CodexAtlasAdapter.ts        # Sprite Pet / Codex 8×9 格式兼容适配（不含任何第三方素材）
├── behavior/PetBehaviorController.ts    # 独立模式行为状态机（正式受控模式不启用）
├── ai/                                # 独立 AI 行为层（Mock 阶段，纯 TS）：PetAIController / PetContext / PetIntent / PetIntentExecutor / PetPersonality / PetLocalRules / PetAIProvider / MockPetAIProvider
├── interaction/PetInteractionController.ts # 独立模式 hover/靠近/点击/双击/拖动
├── config/manifest.json            # 默认角色(calico-cat)、角色注册、行为时序/靠近/点击配置
├── assets/calico-cat/              # 唯一正式角色：三花小猫（11 WebP + manifest，352×352 帧，144 帧）
├── lab/                            # 独立测试台 UI（仅开发）
├── docs/
│   ├── README.md                   # 引擎说明/接口/角色替换/本地素材
│   ├── ASSET_SPEC.md               # 专属角色素材规范（设计方案流程/manifest 示例/验收）
│   ├── CHARACTER_DESIGN.md         # 三花小猫角色设计方案与首版实现/验收记录
│   ├── THIRD_PARTY_NOTICES.md      # Sprite Pet MIT 许可与第三方素材边界
│   ├── STAGE6_MOCK_REPORT.md       # 第六阶段 Mock 阶段报告 + POST /api/pet/think 接口设计
│   └── reports/                    # TEST_REPORT.md / STAGE4_REPORT.md / STAGE5_REPORT.md 历史归档
└── vite-env.d.ts
```

## 正式接入架构（第五阶段现状）

### 职责边界

| 模块 | 负责 | 不负责 |
|---|---|---|
| `frontend/src/components/pet/PetLayer.vue` | 启用/关闭、设置、右键菜单、气泡、音效；**唯一位置控制者**（视口坐标/位置记忆/resize/拖动/抛掷/重力/边界）；**唯一语义行为状态源**（`PetState`）；自主漫游/停留/睡眠；点击/双击竞争；AI 面板与 FAB 避让；路由/页面可见性生命周期；通过 AI 行为层窄端口消费合法意图并保留本地规则兜底 | 不加载图集、不绘制 Canvas、不实现动画时间轴 |
| `frontend/src/pet2d/components/Pet2D.vue`（`controlled`） | Sprite Sheet 加载与校验、Canvas 渲染、Clip 动画时间轴/交叉淡入、朝向/视线/按压表现、fallback；接收 `behavior/facing/lookX/lookY/pressed` | 不控制位置、不创建内部行为机、不绑定指针监听、不处理漫游/物理/菜单/音效 |
| `frontend/src/pet2d/behavior|interaction` | 仅用于独立测试台的 `PetBehaviorController` / `PetInteractionController` | 不参与正式受控模式 |

### 位置与行为单一事实源

- 位置唯一控制者：`PetLayer.vue`（更新 `.pet` 的 `translate3d`；`localStorage['wb-pet-position']` 记忆/恢复；`wb-pet-settings` 保存启用/漫游/静音/角色/AI 开关 `aiEnabled`（默认 false）；旧角色 id 回退当前默认 `calico-cat`）。
- 行为状态唯一事实源（正式接入）：`PetLayer.vue` 的 `PetState`；通过 `toPet2DBehavior()` 映射（`pounce→jump`、`puff→idle`、`think→look`、`touch→paw`），一次性动作时长由 `Pet2D.getBehaviorClipDurationMs()` 从 manifest 读取。
- `Pet2D` 仅负责动画状态（Clip 选择、帧时间轴、循环/一次性、`fallback`、交叉淡入、镜像/视线/按压表现），不移动 DOM 位置、不改变宿主语义状态。

### 交互与体验规则（第五阶段完善）

- **菜单**：睡眠时右键不自动唤醒，菜单按实际状态显示“叫醒它”；点击“叫醒它”或其它动作才唤醒；动作菜单会抢占当前一次性动作计时器（避免“坐下中跳一下无反应”）。
- **点击竞争**：按下时清理旧动作计时器与 `busy`；拖动 >5px 取消单击判定；220ms 内第二次点击触发双击跳；连续点击/拖动不堆叠计时器。
- **拖动结束**：释放后进入 `thrown` 或 `idle`，鼠标仍在宠物上则由 `look` 接管；`pointercancel`/页面隐藏会自动从 `drag` 收尾为 `idle`。
- **漫游关闭**：立即清除目标点与下次调度并停止 `walk/run`，关闭期间仅保留用户拖动、AI 面板避让与窗口 clamp 位移。
- **静音**：`petSound.ts` 的 `playMeow(true)` 与 `stopMeow()` 立即停止当前振荡器；静音时隐藏气泡且不产生新音效；关闭宠物/卸载也会停止。
- **页面隐藏**：停止 PetLayer rAF、清除下次调度、收尾拖动并保存位置；Pet2D 自身停止 rAF/冻结时间轴；恢复不累积循环。
- **路由/登出/重新登录**：`hostVisible=false` 时清理交互/动作/计时器/设置弹窗、释放 Pet2D DOM、重置为 `idle` 并保留位置/设置；重新可见后 clamp 位置、重新加载所选角色、恢复调度与循环。
- **AI 面板/FAB 避让**：保留 `.ai-panel` / `#fab-dock` 200ms 避让与气泡提示；**窗口 resize** 自动 clamp 位置与目标点。

## AI 自主思考行为层（第六阶段 Mock 阶段）

- 设置项：**AI 自主思考**，默认关闭（`aiEnabled=false`，旧设置兼容）；关闭后立即取消在途请求/超时定时器并清空待执行意图，完全由本地规则接管。
- 模块（`frontend/src/pet2d/ai/`，纯 TS，无 Vue/DOM/Canvas）：`PetAIController`、`PetContext`、`PetIntent`、`PetIntentExecutor`、`PetPersonality`、`PetLocalRules`、`PetAIProvider`、`MockPetAIProvider`。
- 调度：不创建第二套动作调度器；`PetLayer.scheduleNext()` 优先消费已就绪的合法 AI 意图，否则走本地规则（保持原概率 62/16/11/11）；睡眠仍由原本地超时控制，AI 不得触发 `sleep`。
- 安全：仅允许 `idle/look/walk/run/sit/groom/stretch/paw/jump`；拒绝 `drag/thrown/touch/puff/pounce/sleep` 与非法 JSON/超长/未知字段；不接收坐标/HTML/脚本/工具/文件/聊天/身份信息；最终由 PetLayer 权限门卫校验。
- 参数：常规思考 3–5 分钟、最小请求间隔 60s、交互后 debounce 3s、单请求 4s 超时、单请求锁、相同上下文缓存 2 分钟、失败退避 30/60/120/300s、显眼主动动作（paw/jump）5 分钟冷却（每 5 分钟最多 1 次）。
- 清理：页面隐藏、路由切换、关闭桌宠、组件卸载取消请求/超时并清空缓存；开发测试通过 dev-only `window.__petAI` 注入 Mock Provider/读取统计。
- 当前 Provider：DEV 使用 `MockPetAIProvider`（8 类 Mock 场景），生产使用 `UnavailablePetAIProvider` 回退本地规则；真实 `POST /api/pet/think` 接入设计见 `docs/STAGE6_MOCK_REPORT.md`。

## 引擎能力（独立模式与素材适配）

- **状态与优先级（独立模式）**：`drag > 一次性动作(click/jump/paw/stretch) > hover > near > resume > sleep > autonomous > idle`；一次性动作保存被打断循环状态与剩余时间；单一时间戳模型无并发 `setTimeout/setInterval`；`actionId` 允许连续点击重启同一 Clip。
- **自主行为**：按 `config/manifest.json` 的 `autonomousIntervalMs`（4.5–9s）随机选择 `walk/run/sit/groom/look/idle`（带权重与随机持续时间）；`sleepAfterMs` 无操作进入睡眠；指针靠近/悬停/点击/拖拽/手动触发重置活动并唤醒；`paused` 冻结动画、计时与 rAF。
- **稳定性**：单 rAF 循环、隐藏/暂停停止、`AbortController` 统一清理全局监听、`pendingLoaders` + `generation` 处理竞态；新角色加载成功后才释放旧角色；加载失败保留旧角色，无可用角色绘制主题色矢量 fallback；脏渲染跳过（帧/淡入/朝向/视线/按压/尺寸不变不重绘）；DPR 上限 2；`resize` 避免重复分配缓冲。
- **诊断**：`getSnapshot().diagnostics` 暴露 rAF、绘制/跳过、加载/释放/失败、DPR、pendingLoads 等指标。
- **素材与引擎解耦**：无角色名硬编码；支持可变帧数、非均匀 `durations`/`fps`、`speed`、循环/一次性、多 Sheet、同 Sheet 多行 `row`、`defaultFacing` 镜像、`aliases`、Clip `fallback`（加载时校验目标存在；受控模式一次性 Clip 播完且宿主未切换行为时自动淡入 fallback）。字段与校验规则见 `ASSET_SPEC.md`。

## 角色替换与本地临时素材

### 方式 A：内置角色（正式方式）

在 `frontend/src/pet2d/assets/<id>/` 放置 `manifest.json` 与图集（WebP/PNG），在 `frontend/src/pet2d/config/manifest.json` 的 `characters` 登记；如需切换默认角色修改 `defaultCharacter`。新增角色无需改引擎代码。当前正式默认角色 `calico-cat`（三花小猫）已按 `ASSET_SPEC.md` 与 `CHARACTER_DESIGN.md` 制作并启用（旧 `cat` 占位已移除）；其离线生成脚本为 `frontend/scripts/pet2d/gen-calico-cat-2d.py`。

### 生成脚本（开发工具，不参与打包）

```bash
cd frontend
python3 scripts/pet2d/gen-calico-cat-2d.py assets   # 重新生成 assets/calico-cat 图集与 manifest
python3 scripts/pet2d/gen-calico-cat-2d.py test     # 生成动作关键帧预览（输出到 /tmp/calico-preview）
```

### 方式 B：本地 8×9 兼容包（仅测试台/本地验证）

`pet2d-lab.html` 的本地文件选择框读取 `pet.json` + `spritesheet.webp`（严格 1536×1872，8 列 × 9 行，单格 192×208），仅浏览器内存加载，不落盘、不打包。

### 方式 C：本地临时测试目录（仅开发服务器）

- `frontend/.local/sprite-pet-pets/<id>/`（当前本地放置 `usagi`、`guga`、`trump` 及 `index.json`），已被根 `.gitignore` 排除；
- `frontend/vite.config.ts` 的 `pet2dLocalAssets` 仅 `apply: 'serve'` 将 `/pet2d-local/*` 映射到该目录，不参与 `vite build`；
- 测试台自动读取 `/pet2d-local/index.json` 显示本地按钮；开发模式正式设置也显示“本地·*”选项；生产构建移除本地分支与素材；
- 提交/发布前核对：`.local` 不在 git、`dist/` 不含 `usagi/guga/trump`、不含 `pet2d-local`/测试页；正式默认角色为自有原创三花小猫 `calico-cat`，第三方本地测试素材与 `frontend/.local/calico-cat-review/` 审核预览不得进入发布环境。

## 组件 API 摘要（`Pet2D.vue`）

- **Props**：`character`、`size`（默认 176）、`autonomous`（默认 true）、`paused`、`sleepAfterMs`、`crossfadeMs`、`reducedMotion`、`dragThresholdPx`、`proximityRadius`（默认 140，0 关闭）、**`controlled`**（正式 PetLayer 使用）、`behavior`、`facing`、`lookX`、`lookY`、`pressed`、`autoLoad`（默认 true；宿主自行加载时设 false）。
- **Events**：`ready(meta)`、`state(behavior, snapshot)`、`error(message)`、`click`、`doubleclick`、`dragstart`、`drag(delta)`、`dragend`、`unload`。
- **Expose**：`setCharacter(id)`、`loadBuiltin(id)`、`loadCodexFiles(manifestFile, sheetFile)`、`loadCodexFromUrl(url)`、`reload()`、`unload()`、`trigger(behavior, durationMs?)`、`wake()`、`setFacing('left'|'right')`、`getLoadedMeta()`、`getSnapshot()`、`getDiagnostics()`、**`getBehaviorClipDurationMs(behavior)`**。

## 许可证与致谢

行为机/时间轴/指针交互/加载校验思路参考 Sprite Pet（MIT, Copyright (c) 2026 cixiangtao）并重写适配，完整许可见 `THIRD_PARTY_NOTICES.md`。仓库内置默认素材为 Workbench 自有三花小猫 `calico-cat`（来源与使用限制见 `frontend/src/assets/pet/CREDITS.md`）。

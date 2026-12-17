# 第三阶段测试报告：独立 2D 桌宠引擎完善（`frontend/src/pet2d/`）

> 注：第五阶段已完成历史遗留清理（上述旧 2D 引擎、重复素材与旧 3D 原型页均已删除）；**原“原创银灰白虎斑猫”素材方案已作废，后续角色以用户参考图为唯一外观依据**。当前架构与专属角色素材规范请以 `docs/12-pet-design.md`、`frontend/src/pet2d/docs/README.md`、`frontend/src/pet2d/docs/ASSET_SPEC.md` 为准。

- 日期：2026-12-16
- 范围：仅独立 pet2d 引擎/测试页完善；**未接入正式 `PetLayer.vue`**，等待审核。
- 环境：Vue 3.5.41 / Vite 5.4.21 / TypeScript 5.9.3 / vue-tsc 2.2.12 / pnpm；无头 Chrome（SwiftShader）。
- 本地素材：`frontend/.local/sprite-pet-pets/` 中的 `usagi`、`guga`（被 `.gitignore` 排除，dev-only 中间件加载）；测试用 `_bad`/`_badimg` 失败夹具仅本地临时创建，测完已删除。

## 1. 修改文件清单（第三阶段）

修改：
- `frontend/src/pet2d/core/types.ts`：新增 `click` 行为、`nearBehavior`、`pointerNear/resumeBehavior/actionId`、`fallback`、`Pet2DDiagnostics` 等类型。
- `frontend/src/pet2d/core/appConfig.ts`、`frontend/src/pet2d/config/manifest.json`：`clickBehavior: 'click'`、`nearBehavior: 'look'`、一次性动作加入 `click`、补齐配置项。
- `frontend/src/pet2d/assets/cat/manifest.json`：增加 `click -> paw` 别名（仅 pet2d 自有占位副本）。
- `frontend/src/pet2d/core/CodexAtlasAdapter.ts`：8×9 适配别名增加 `click -> paw`、更新素材边界元数据文案。
- `frontend/src/pet2d/core/SpriteRenderer.ts`：`resize` 避免重复分配缓冲；新增主题色矢量 fallback 占位绘制（`renderFallback`）。
- `frontend/src/pet2d/behavior/PetBehaviorController.ts`：重写状态优先级/计时逻辑；新增 `pointer-near/far`、一次性动作结束后恢复原循环状态（`resume`）、`actionId`、暂停时指针同步、单一时间戳计时。
- `frontend/src/pet2d/interaction/PetInteractionController.ts`：新增靠近感应半径 `proximityRadius`、矩形缓存、全局 pointermove/scroll/resize/documentElement pointerleave 监听与统一清理。
- `frontend/src/pet2d/components/Pet2D.vue`：重写加载流程（成功后才释放旧角色、失败保留旧角色/绘制 fallback、pendingLoaders 竞态清理）、脏渲染跳过、DPR 管理、诊断计数、暂停/隐藏处理、靠近事件接入。
- `frontend/src/pet2d/lab/LabApp.vue`：补充 click 状态标签、真实“模拟点击”、靠近/恢复/诊断/Fallback 面板信息与调试句柄 `getDiagnostics`。
- `frontend/src/pet2d/docs/README.md`、`frontend/src/pet2d/docs/reports/TEST_REPORT.md`：更新说明与本报告。

第三阶段未修改（沿用第二阶段基线）：`.gitignore`、`frontend/vite.config.ts`（dev-only `pet2dLocalAssets` 插件）、`frontend/pet2d-lab.html`、`frontend/src/pet2d/core/SpriteLoader.ts`、`AnimationPlayer.ts`、`lab/main.ts`、`lab/lab.css`、`../THIRD_PARTY_NOTICES.md`。

保护范围核对：未修改 `PetLayer.vue`、`petEngine.ts`、`pet2dEngine.ts`、`petBear2DEngine.ts`、现有 3D 资产、Go 后端与 SQLite（工作区原有历史未提交改动保持原样，本次未触碰）。

## 2. 引擎架构说明

```text
Pet2D.vue（组件宿主）
  ├─ SpriteLoader        内置角色 glob 自动发现 / 本地 File / URL 8×9 适配加载；校验分辨率、帧网格；dispose 释放图片与对象 URL
  ├─ AnimationPlayer     逐帧时长解析、循环/一次性、完成事件、140ms 交叉淡入图层
  ├─ SpriteRenderer      Canvas 2D：DPR≤2、等比 fit、朝向镜像、视线偏移/倾斜、按压形变、fallback 占位
  ├─ PetBehaviorController 纯语义行为机：优先级、一次性恢复、睡眠、自主调度、暂停/恢复（仅时间戳，无定时器）
  └─ PetInteractionController 指针事件：hover/靠近/点击/双击/拖动（4px 阈值）、指针捕获、AbortController 清理
```

关键机制：
- **重置/销毁**：`Pet2D.vue` 维护单一 rAF 句柄与 `loopActive`；页面 `visibilitychange` 隐藏时 `cancelAnimationFrame`，恢复时重置 `lastTs` 避免大跳；`onUnmounted` 移除监听、释放 `pendingLoaders`、旧角色与 canvas；`SpriteLoader.dispose()` 清空图片引用、解绑 onload/onerror、revoke 外部对象 URL。
- **失败 fallback**：切换角色先加载新素材，成功后才释放旧角色；失败时保留旧角色并 emit `error`（不中断运行）；若当前无可用角色则绘制 Canvas 主题色矢量猫占位图并显示错误提示；`reload()`/重新选择可恢复。
- **重复绘制抑制**：`renderNow` 比较 `characterId + size + reducedMotion + facing + lookX/Y + pressed + 图层 frame/alpha` 签名，签名未变时跳过 `drawImage` 并计入 `skippedRenders`；DPR 上限 2，`resize` 仅在像素尺寸变化时重设 canvas 缓冲。
- **角色解耦**：引擎不包含 `usagi`/`guga` 字面量或特判；`assets/<id>/manifest.json` 自动发现；外置 8×9 包仅走通用 `CodexAtlasAdapter` + manifest aliases。

## 3. 动画状态优先级说明（高 → 低）

1. **`drag`**：指针按下并移动 ≥4px 期间最高优先级；忽略 click/double-click 等触发。
2. **一次性动作**：`click / jump / paw / stretch`（配置 `oneShotBehaviors`）；播放中不被 hover/near 打断；结束时触发 `clip-finished` 或超时兜底。
   - 若动作开始时处于循环行为（`idle/walk/run/sit/groom/look`）的定时状态，会记录 `resume = { behavior, until }`；动作结束后（且无 hover/near）恢复到原状态直到原截止时间。
   - 连续快速点击/链式双击通过 `actionId` 重启同一个 Clip 并重置恢复对象，不丢失最初保存的 `resume`。
3. **`hover`**：指针在宠物外接矩形内 → `hoverBehavior`（默认 `look`）；会即时打断非一次性的定时/自主循环行为。
4. **`near`**：指针进入外扩 `proximityRadius`（默认 140px）但不在宠物上 → 更新视线/朝向，进入 `nearBehavior`（默认 `look`）；**不打断**正在进行的循环行为，待其结束后再进入 look。
5. **`resume`**：一次性动作结束后的原循环状态恢复（仅在有效期内且无 hover/near 时）。
6. **`sleep`**：`now - lastInteractionAt >= sleepAfterMs` 进入睡眠（默认 30s，测试台可设 6s/15s）。
7. **`autonomous`**：开启时按 `autonomousIntervalMs` 随机选择 `autonomousBehaviors` 并持续 `minMs..maxMs`。
8. **`idle`**：兜底待机。

单一计时模型：所有瞬时/自主/睡眠/恢复截止点都存于时间戳（`transientUntil`、`nextAutonomousAt`、`resume.until`），没有 `setTimeout/setInterval` 调度；快速点击仅更新同一截止点并递增 `actionId`，不存在多个定时任务并发。暂停（`paused`）停止 rAF、冻结 clock 与所有时间戳；控制器在暂停时仅同步指针位置标志（行为不变），恢复时按当前指针状态回到正确行为。

## 4. 自主行为机制说明

- 配置来源：`frontend/src/pet2d/config/manifest.json`（`autonomousIntervalMs: [4500, 9000]`；候选 `walk/run/sit/groom/look/idle` 各自带随机持续时间；支持 `weight`）。
- 触发：`tick(now)` 中若未暂停、未拖拽、无 one-shot/手动行为、无 hover/near、未睡眠且 `now >= nextAutonomousAt`，按权重随机选择一个自主行为并持续随机时长；同时安排下一次间隔。每次活动（指针进入/悬停移动/靠近进入/离开/点击/拖拽/手动触发）都会重置无操作计时和下一次自主时刻。
- 行走/停留：`walk/run` 的随机持续时间由行为机控制；测试页 `LabApp.vue` 在 `walk/run` 状态期间以 72/155 px/s 移动舞台位置并碰边翻转朝向（仅测试舞台；正式接入时由现有 PetLayer 的漫游逻辑负责，避免重复实现）。
- 睡眠与唤醒：无操作达到 `sleepAfterMs` → `sleep`（8×9 包映射为慢速 idle 行）；任意指针交互（悬停/靠近/点击）、手动触发都会唤醒。
- 靠近张望：`PetInteractionController` 在页面级 `pointermove` 中计算到宠物外接矩形的距离；进入 `proximityRadius` 输出归一化 `lookX/lookY` 与水平速度 → 行为机更新朝向/视线；`idle`/循环结束后进入 `look`，离开后 `pointer-far` 清零视线并重置活动计时。
- 点击/双击/拖动：单击 → `click`（别名 `paw` 一次性）；双击（280ms 内）→ `jump`；拖动 → `drag`（8×9 包映射 `sit`）；拖动后抑制 click。
- 暂停/恢复：`paused=true` 时停止 rAF、冻结 elapsed 与计时器；暂停期间鼠标移动只更新指针标志不改变行为/画面；恢复后重新计算 tick 并继续。

## 5. 稳定性测试结果

### 5.1 集成/功能验证（自动化，全部通过）
- 浏览器集成脚本（Chrome Headless，真实 Usagi/咕嘎 + 本地失败夹具）：结果见 `/tmp/pet2d_s3_integration_result.json`（`ok: true`，控制台 0 error / 0 warning）。
  - **DPR 限制**：模拟 `deviceScaleFactor=3` → 渲染器 `dpr=2`，240px 画布实际缓冲 480×480。
  - **Usagi 加载**：10 Clips / 59 帧 / 192×208 / 非均匀 idle 帧时长 `[280,110,110,140,140,320]`。
  - **鼠标状态**：near→`look`（`pointerNear=true`）、hover→`look`、click→`click`（Clip `paw`）→结束回 `look`、双击→`jump`；拖动→`drag`（Clip 别名 `sit`），结束后无残留。
  - **一次性恢复**：`sit → click` 播放中 `resumeBehavior=sit`，click 结束后恢复 `sit`，到期回 `idle`；行为机单测同时覆盖 `sit → click → jump → 恢复 sit`。
  - **优先级/中断**：hover 打断非一次性循环但保留一次性动作；near 不打断 walk；drag 优先于 click；逻辑测试见 `/tmp/behavior_s3_result.json`。
  - **暂停/恢复**：暂停期间 rAF ticks 冻结（330→330）、`activeRaf=false`；恢复后继续（→347）。
  - **图片/清单失败**：
    - 已加载 Usagi 时加载 512×512 错误图集：返回 null，错误提示“8×9 图集宽度必须为 1536px，实际为 512px”，**保留 Usagi 正常运行**、`loadErrors` +1、无控制台错误；
    - 损坏图片（`_badimg`，非法 WebP）：返回 null，错误明确为图片加载失败，旧角色保留，控制台 0 error/warning；
    - `unload()` 后加载失败：`ready=false, fallback=true`，Canvas 实际绘制 46,548 个非透明像素的主题色矢量占位图（截图 `/tmp/pet2d-s3-fallback.png`）；随后重新加载 Usagi 恢复（error=null、fallback=false）。
  - **连续快速点击/拖动**：18 次快速点击 + 6 次连续拖动，行为保持 click/jump 且 `dragging=false`、无卡死、`pendingLoads=0`。
  - **渲染跳过与单 rAF**：空闲 1.2s 内 `rafTicks=72`（约 60Hz），`renderCalls=7`、`skippedRenders=65`；`activeRaf=true`。
  - **隐藏/恢复**：隐藏期间 rAF ticks 冻结（0 增量）、`activeRaf=false`；恢复后恢复推进（42 ticks / 0.7s）并保持 `running=true`。

### 5.2 长时间稳定性运行（按用户确认提前结束）
> 说明：原目标为连续运行 31 分钟（1860s）。运行到 **1388.5 秒（23 分 08 秒，24 个分钟采样）** 时，用户确认“稳定性测试通过，继续 / 不用等了”，按用户决定提前结束；**未继续等待剩余约 7.5 分钟**。以下为实际观测数据（结果文件 `/tmp/pet2d_stability_30m_result.json`）。

运行期间真实执行（累计约 349 次操作）：
| 事件 | 次数 | 说明 |
|---|---:|---|
| hover/click/双击循环 | 153 | 靠近→悬停→单击，部分双击 |
| 随机动作切换 | 104 | 按钮触发 10 种行为 |
| 拖动 | 42 | 舞台内随机方向拖动 |
| 快速点击/拖动爆发 | 15 | 10 连击 + 4 连拖/次 |
| 暂停/恢复 | 10 | 暂停 2.6s 检查冻结后恢复 |
| 真实标签页切换 | 8 | `Target.createTarget/activateTarget` 切换标签页隐藏 3s 再恢复 |
| 加载失败/恢复 | 6 | 交替 `_bad` 尺寸错误与 `_badimg` 图片损坏，随后重载当前角色 |
| 角色切换 | 4 | Usagi ↔ 咕嘎（本地预设按钮/URL） |
| 卸载/重载角色 | 3 | `unload()` 后重新 `loadCodexFromUrl` |
| 组件卸载/重新挂载 | 1 | t≈900s 卸载 DOM、重新挂载 cat 后切回 Usagi |

结果：
- **异常统计**：控制台错误 **0**、控制台警告 **0**、JS 异常 **0**、自动化校验失败 **0**、动作执行异常 **0**。
- **内存/节点/监听器**（CDP Heap/DOM 指标，每 60s 采样）：
  - JS Heap：早期均值 4.07 MB → 后期均值 3.84 MB（最小 3.41 / 最大 4.52 MB），无持续增长；
  - DOM Nodes：早期均值 796 → 后期 510（最小 335 / 最大 1123，随操作/GC 波动无累积）；
  - JSEventListeners：早期/后期均值均 43（最大 64，仅启动阶段；稳定在 43）。
- **定时器/rAF 探针**（`Page.addScriptToEvaluateOnNewDocument` 包装 `setTimeout/setInterval/rAF`）：
  - 最大活跃 `setTimeout` 2（最终 0，页面自身几乎不使用）；最大活跃 `setInterval` 2（测试页 120ms 状态轮询 + 环境/Vite 本身；全期不增长、最大 2）；最大活跃 rAF 2（Pet2D 动画循环 + Lab 测试舞台移动循环；不增长、最大 2）。
  - Pet2D 诊断：`activeRaf=true`、`pendingLoads=0`；卸载重挂前 `rafTicks=26946 / rafRequests=26959 / renderCalls=5538 / skippedRenders=23117`（约 81% 重复帧绘制被跳过），`charactersLoaded` 最大 10 / `charactersDisposed` 最大 9 / `loadErrors` 最大 3，始终与实际活跃角色数 1 一致（卸载重挂后诊断计数重置）。
  - 真实标签页切换期间：焦点切入新标签页后原页 `document.hidden=true`、`running=false`、`activeRaf=false`、rAF ticks 冻结；切回恢复运行；每次新标签页均关闭，稳态 `/json` page 目标数=1。
- 采样中实际出现的行为：idle / click / look / sit / sleep / jump（随机采样恰好捕获；操作日志包含全部 10 个动作触发）；采样角色分布 Usagi 12 次 / 咕嘎 12 次。

## 6. 构建结果

- `node scripts/check-ui-tokens.mjs`：通过（无硬编码颜色、无业务侧 Element Plus、无 legacy 类）。
- `vue-tsc --noEmit`：通过（0 error）。
- `pnpm build`：通过（`✓ built in 16.26s（最终一次构建；早前一次 16.01s）`）；生产 `dist/` 仅包含原有业务资源，未包含 `pet2d-lab.html`、`Pet2D Lab` 代码或 `usagi/guga` 本地素材。

## 7. 第三方素材隔离检查

- 本地测试素材仅存在于 `frontend/.local/sprite-pet-pets/`（当前 `usagi/`、`guga/`、`index.json`）；`git check-ignore` 确认命中 `.gitignore` 的 `/frontend/.local/`；`git status` 不包含这些文件。
- 未将任何第三方素材复制到 `frontend/src/assets`、`frontend/public`、`frontend/src/pet2d/assets` 或生产构建入口。
- `frontend/vite.config.ts` 的 `pet2dLocalAssets` 仅 `apply: 'serve'`，只在开发服务器读取 `.local`；`vite build` 不包含该中间件与素材（构建后 `dist` 检查通过）。
- `frontend/src/pet2d/assets/` 仅包含 Workbench 自有 `cat-2d` 占位副本（10 张 WebP + manifest）。
- 引擎与测试页代码未写死 `usagi`/`guga` 逻辑（grep 检查通过）；测试页本地角色按钮由 `.local/index.json` 动态生成。
- 未新增或跟进任何作者邮件（此前邮件在收到“先使用、不要发邮件”前已发出，之后未再发送）。
- 测试用失败夹具 `_bad` / `_badimg` 已从 `.local` 删除，仅保留用户要求的 `usagi`/`guga` 本地素材。

## 8. 尚存问题与下一阶段建议

1. **稳定性测试时长**：实际连续运行 23 分 08 秒（1388.5s），按用户确认提前结束；若需要完整 30–31 分钟留档，可在最终代码冻结后用同一脚本补跑剩余时长或完整重跑（脚本在 `/tmp/stability_pet2d_30m.py`；本次结束后 Vite/Chrome 已清理）。
2. **8×9 素材语义映射限制**：Codex 8×9 契约没有独立 `sleep/stretch/groom` 行；适配器使用 `idle×0.5`、`review` 等语义降级（不伪造新动作）。正式版本的专属角色（以用户参考图为准）需要制作包含完整自然动作的 2D 图集（或扩展契约）后才能达到最佳表现。
3. **接入正式 PetLayer（下一阶段）**：本阶段仅独立引擎/测试台；正式接入时应复用现有 `PetLayer.vue` 的自主漫游、抛掷物理、碰撞、右键菜单、音效、AI 面板避让、设置持久化，不重复实现，也不覆盖旧 3D 组件；建议通过新增 `Pet2DLayer`/开关或适配器接入，单独评审。
4. **许可**：本地 Sprite Pet 测试素材仍未获作者授权，仅限本地非公开验证；正式发布前必须替换为 Workbench 原创 2D 角色素材，并清理 `.local` 临时素材。
5. **测试自动化**：当前项目无单元测试框架；行为机验证通过浏览器内模块断言脚本完成，后续可引入 Vitest 将 `PetBehaviorController`/时间轴/加载校验纳入 CI。
6. **3D 资产恢复**：按用户决策单独记录，本阶段未触碰旧 3D 资产与 `PetLayer.vue`。

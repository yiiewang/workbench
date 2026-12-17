# 第四阶段报告：2D 桌宠正式接入与 3D 桌宠退役

> 注：第五阶段已完成历史遗留清理（上述旧 2D 引擎、重复素材与旧 3D 原型页均已删除）；**原“原创银灰白虎斑猫”素材方案已作废，后续角色以用户参考图为唯一外观依据**。当前架构与专属角色素材规范请以 `docs/12-pet-design.md`、`frontend/src/pet2d/docs/README.md`、`frontend/src/pet2d/docs/ASSET_SPEC.md` 为准。

- 日期：2026-12-16
- 范围：正式 `PetLayer.vue` 接入第三阶段 `Pet2D` 引擎（controlled 受控模式）；退役 3D 桌宠、GLB 与 Three.js 依赖；不接入角色素材制作。
- 本地测试环境：Vite dev（4020）+ Headless Chrome（1440×1040，SwiftShader）；测试用伪造登录态与 `/api/*` mock，不修改 Go 后端/SQLite；用户原有 4000/8001 服务未触碰。

## 1. 旧桌宠功能清单（迁移前实际状态）

| 类别 | 旧实现 |
|---|---|
| 入口/开关 | `App.vue` 全局挂载 `PetLayer.vue`；未启用时右下角 `.pet-launcher`，设置弹窗启用/关闭；`hostVisible` 在未登录、`/login`、`/s/*`、`/m*` 隐藏 |
| 设置 | ModalShell：启用、角色（小熊 bear / 小猫 cat / 水豚 capybara）、允许漫游、静音、重置位置；localStorage `wb-pet-settings`（含 `bearMigrated`） |
| 渲染 | bear → `petBear2DEngine.ts`（单图程序化动效，本地演示）；cat → `pet2dEngine.ts`（自有 cat-2d 10 Clip）；capybara → `petEngine.ts`（Three.js + GLTFLoader + RoomEnvironment + AnimationMixer + `pet-capybara.glb`） |
| 行为状态 | `idle/walk/run/jump/sit/sleep/stretch/groom/look/paw/think/drag/thrown/touch/puff/pounce`，由 PetLayer 状态机/计时器单源驱动 |
| 自主漫游/停留 | `safeTarget()` 避障选点、走 100 px/s / 跑 235 px/s、到达后 idle；0.8–1.8s 随机调度（走动 62%、坐下 16%、伸懒腰 11%、洗脸 11%）；`roam` 开关；`prefers-reduced-motion` 停止漫游 |
| 睡眠/唤醒 | 无操作 >28s 进入 sleep；交互/右键/触摸唤醒并气泡 |
| 点击/双击/悬停 | 220ms 单击判定 → `touch()` 伸爪；双击 → 开心跳；鼠标在 230px 内 idle→look、360px 内 gaze 视线；3D 下 heading 追踪 |
| 拖动/抛掷/物理 | 5px 阈值拖动、pointer capture、速度采样；释放速度 >260 抛飞 `thrown`；GRAVITY=2400；左右/顶/底边界反弹衰减；低速从高处释放下落 |
| 菜单/音效/气泡 | 右键 13 项菜单（含 3D 专用“360° 检视/退出拖动检视”）、气泡文字、Web Audio 合成猫叫（静音关闭气泡与音效）、Enter/Space 摸摸头 |
| AI 面板/FAB 避让 | 200ms 刷新 `.ai-panel, #fab-dock` 矩形；相交时推到最近空白位置并提示气泡 |
| 位置/窗口 | 位置仅内存保存（刷新丢失）；无 resize 监听（缩窗后可能出界） |
| 生命周期 | 单 rAF 主循环（但禁用/隐藏时仍持续调度）；监听/timers/engine dispose |

## 2. 新旧架构映射表

| 旧能力 | 处理 | 新实现 |
|---|---|---|
| 2D 素材加载/渲染/动画帧/淡入淡出/视线倾斜 | **迁移** | `Pet2D.vue`（controlled 受控模式）内部 `SpriteLoader` + `AnimationPlayer` + `SpriteRenderer`；Pet2D 不再创建内部行为机或指针监听 |
| 语义行为状态/动画时长 | **保留（唯一状态源）** | PetLayer 既有 `PetState` 状态机；一次性动作时长改为通过 `Pet2D.getBehaviorClipDurationMs()` 从 manifest Clip 读取，自动适配不同角色 |
| 自主漫游/随机停留/睡眠 | **保留（并修复）** | PetLayer `safeTarget/startWalk/arrived/scheduleNext/goSleep`；修复自主行为重置用户无操作计时导致睡眠不可靠的问题（自主 playAction 不刷新 `lastInteract`） |
| 点击/双击/悬停 | **保留** | PetLayer 指针事件与 look 状态；gaze/facing 传给 Pet2D；保留触控/点击延迟 |
| 拖动/抛掷/重力/边界碰撞/窗口适配 | **保留** | PetLayer 唯一位置/物理控制者；新增 resize 监听 clamp 位置与目标 |
| 菜单/设置/气泡/音效 | **保留并清理 3D 项** | 保留 12 项菜单（移除 360°/拖动检视）；设置保留启用/角色/漫游/静音/重置位置；更新 2D 文案；音效/静音不变 |
| AI 面板/FAB 避让 | **保留** | 原 `refreshObstacles/nudgeOutOfObstacles` 与避让气泡保留 |
| 位置记忆/恢复 | **新增** | localStorage `wb-pet-position`（节流保存 + 拖动/落地/重置/隐藏/退出时保存）；刷新/启用恢复并 clamp 避障 |
| 页面隐藏/恢复循环 | **重写加固** | PetLayer 单 rAF `startLoop/stopLoop/syncLoop`，仅 enabled+hostVisible+可见时运行；隐藏/恢复不累积；Pet2D 自身也隐藏停/恢复启 |
| 3D 引擎/GLB/Three.js/360° 检视/3D 文案 | **删除** | 删除 `petEngine.ts`、`pet-capybara.glb`、`pet-cat.glb`、`three/@types/three`、`.glb?url` 声明；设置无 3D 选项 |
| 旧 2D 引擎 `pet2dEngine.ts` / `petBear2DEngine.ts` | **保留（未引用）** | 不再被正式入口引用；仅解除对已删 3D `PetRenderer` 类型的依赖；对应 2D 素材保留未删除 |
| 旧设置兼容 | **迁移** | 旧 `bear/capybara` → `cat`；保留 `enabled/roam/muted`；启动时落盘清洗后的设置 |
| 本地第三方测试素材 | **隔离保留** | 仅 `frontend/.local/sprite-pet-pets/`（usagi/guga/trump），dev-only 中间件；开发模式设置中可切换，生产构建移除本地分支且不含素材 |

## 3. 正式接入架构图

```
App.vue
 └─ PetLayer.vue（唯一位置/物理/行为状态协调者）
     ├─ 设置/菜单/气泡/音效（petSound.ts, usePetUi.ts）
     ├─ hostVisible 路由/登录控制 · AI 面板/FAB 避让 · 窗口 resize
     ├─ 位置/位置记忆（wb-pet-position）· 单 rAF 主循环
     ├─ 自主漫游/停留/睡眠状态机（唯一语义状态源）
     ├─ 指针交互：hover/click/double/drag/抛掷/重力/边界反弹
     └─ <Pet2D controlled :behavior :facing :look-x :look-y :pressed :auto-load="false" />
          ├─ SpriteLoader（manifest/assets 自动发现；外部 8×9 兼容）
          ├─ AnimationPlayer（帧时长/循环/一次性/淡入）
          └─ SpriteRenderer（Canvas 2D, DPR≤2, 镜像/视线/按压, fallback）
```
- 位置控制权：唯一位于 `PetLayer.vue`；`Pet2D` 受控模式不绑定指针、不创建行为机、不移动位置。
- 行为状态权：唯一位于 `PetLayer.vue` 的 `PetState`；`Pet2D` 仅负责把行为映射到 manifest Clip 并播放。
- 交互/物理层：全部保留原 PetLayer 成熟实现；新引擎不重复触发动作。

## 4. 修改和删除文件清单

修改：
- `frontend/src/components/pet/PetLayer.vue`：正式接入 Pet2D（controlled），保留/清理原有漫游、物理、交互、菜单、设置、避让、音效；新增位置记忆、resize 适配、可见性单循环；自主行为不重置睡眠计时；旧设置迁移落盘；移除全部 3D/旧引擎路径。
- `frontend/src/pet2d/components/Pet2D.vue`：新增受控模式（`controlled/behavior/facing/lookX/lookY/pressed/autoLoad` props；关闭内部行为机/监听；受控 watcher；`getBehaviorClipDurationMs`；受控属性/样式）。
- `frontend/src/lib/pet2dEngine.ts`：解除 `petEngine` 类型导入（本地声明接口）；标注历史/未引用。
- `frontend/src/lib/petBear2DEngine.ts`：同上。
- `frontend/src/types/assets.d.ts`：移除 `*.glb?url` 声明（保留 webp）。
- `frontend/src/assets/pet/CREDITS.md`：移除 GLB/3D 来源行，记录 3D 退役与 2D 素材现状。
- `frontend/package.json`、`frontend/pnpm-lock.yaml`：`pnpm remove three @types/three`（-8 packages）。
- `frontend/src/pet2d/docs/README.md`、`frontend/src/pet2d/docs/reports/STAGE4_REPORT.md`：文档/本报告。

删除：
- `frontend/src/lib/petEngine.ts`（3D Three.js 引擎）
- `frontend/src/assets/pet/pet-capybara.glb`
- `frontend/src/assets/pet/pet-cat.glb`
- （既有未提交删除保持：`frontend/scripts/gen-pet-glb.py`、`frontend/src/assets/pet/pet.glb`，本阶段未触碰）

未修改：`frontend/src/lib/petSound.ts`、`frontend/src/composables/usePetUi.ts`、`App.vue`、`pet2dEngine/petBear2DEngine` 保留运行逻辑、2D 资产 `cat-2d/bear-2d`、`frontend/src/pet2d/assets/cat`、`frontend/build` 入口配置、Go 后端与 SQLite。

## 5. 3D 桌宠退役清单

- 删除 3D 专用渲染代码 `petEngine.ts`（GLTFLoader、RoomEnvironment、AnimationMixer、PBR/着色器程序化动画）。
- 删除 3D 专用模型 `pet-capybara.glb`（水豚）与 `pet-cat.glb`（备用 CC0 猫）。
- 移除 PetLayer 的 `createPetEngine` 导入、`petCapybaraUrl` 导入、`characterEngineOpts`、3D/水豚/小熊角色选项、`engineSkinned/engineFailed` 画布路径、`approachAngle/heading` 3D 朝向、`inspect/360° 检视` 菜单及设置项、相关 CSS/文案。
- 移除 3D 专用依赖 `three`、`@types/three`（package/lock 已清理；构建产物无 `three.module`/GLTF chunk）。
- 旧 2D 引擎与 2D 素材保留但不再被正式入口引用（保护既有未提交 2D 工作）；历史 `frontend/prototype/pet.html`（独立 M0 原型、非应用运行路径）保留未动，建议后续清理。

## 6. Three.js 依赖检查结果

- 全仓检索 `three / THREE / GLTFLoader / RoomEnvironment / AnimationMixer`：仅 `frontend/src/lib/petEngine.ts` 及其唯一引用方 `PetLayer.vue` 使用；其他业务模块（`AiChat`、RunsView、MobileLayout 等）均未使用 Three.js（仅少量原生 rAF）。
- 删除 `petEngine.ts` 与 PetLayer 引用后，`frontend/src` 无任何 `three` import；`package.json`/`pnpm-lock.yaml` 无 `three`/`@types/three`；`pnpm remove` 成功移除 8 个包。
- 构建产物无 `three` chunk、无 `THREE/GLTFLoader` 字符串；未误删其他模块依赖。

## 7. 原有功能回归测试结果（Headless Chrome，49/49 通过）

结果文件 `/tmp/pet2d_s4_formal_result.json`（`ok: true`，49 checks，0 failed；控制台 error/warning/JS exception 均 0）：

- 入口/显示：通过设置弹窗启用；`.pet` 显示、Pet2D `data-ready=true`、Canvas 非空（5,796 非透明像素）。
- 3D 退役 UI：设置文本不含 水豚/小熊/3D/360/PBR/骨骼/写实；无旧 3D 角色选项；菜单无 360° 检视；旧设置 `{character:'capybara', enabled:true, roam:false, muted:true}` 迁移为 `{character:'cat', enabled:true, roam:false, muted:true}`，旧字段已不再阻碍显示。
- 悬停/视线：鼠标近/悬停进入 look（Pet2D behavior=look）；移开恢复 idle。
- 点击/双击/音效/气泡：单击 → paw + 随机气泡 + WebAudio 振荡器 start 计数 0→1；双击 → jump + 声音 1→2；静音后单击无气泡且音频不新增。
- 菜单：12 项菜单完整正确；摸摸头/跳一下/坐下/站起来/伸懒腰/洗脸/扑一下（映射 jump）/炸毛（映射 idle 占位）/睡眠/唤醒/停止·继续漫游/静音·取消静音/设置/关闭宠物全部通过。
- 拖动/位置记忆：拖动到 (342.5, 848) 并写入 `wb-pet-position`；刷新页面后恢复到同坐标（误差 <1px），状态 idle；拖动中 drag 状态正确。
- 抛掷/重力/边界：快速拖动释放进入 thrown；采样 36 点显示重力下落（yMin=710.75→yMax=848）与落地反弹，位置始终在视口边界内，最终回 idle。
- AI 面板避让：注入 `.ai-panel` 与宠物重叠后，宠物被推到空白位置并显示“我挪一下，不挡你聊天。”；无重叠。
- 窗口 resize：1440×1040 → 1080×700 时位置 clamp 至 (402,508)，尺寸仍 176×182；恢复窗口后显示正常。
- 快速连续操作：14 连击 + 4 连续拖动后无卡死，最终 idle（drag 标记 false），无异常。
- 角色替换：开发模式本地选项可见；切换 `本地·Usagi` 成功加载 8×9 本地素材（Pet2D character=usagi，Canvas 13,449 非透明像素）；切回小猫成功。生产构建不含本地素材与加载分支。
- 页面隐藏/恢复：真实切换标签页 3 轮；隐藏时 activeRafs 2→0、rafCalls 增量 0、Pet2D running=false；恢复后回到 2，maxActiveRafs 始终 2，无循环累积。
- 自主漫游/停留/睡眠：自动观察到 run/walk 并在屏幕内产生位移；无操作后约 22–29s 自动进入 sleep（Pet2D clip=sleep）；点击唤醒进入 paw；自主 sit/groom/stretch 亦在采样中出现。
- 路由可见性：SPA 登出到 `/login` 时 `.pet-host` 不渲染；重新登录回 `/` 后桌宠恢复 idle。
- Pet2D 独立测试页冒烟：`/pet2d-lab.html` 默认 cat ready/idle（受控改造未破坏独立模式）。

## 8. 构建结果

- `node scripts/check-ui-tokens.mjs`：通过
- `vue-tsc --noEmit`：通过（0 error）
- `pnpm build`：通过（最终 `✓ built in 14.35s`）
- 生产 `dist/`：
  - 无 `.glb`、无 `pet2d-lab.html`、无 `Pet2D Lab`/`pet2d-lab` 字符串；
  - 无 `usagi/guga/trump` 本地测试素材与 `pet2d-local` 加载分支；
  - 无 `three.module/THREE/GLTFLoader`/three chunk；
  - 仅包含 10 张 pet2d 自有 `cat` 占位 WebP；无旧 `bear-2d`/重复 `cat-2d` 素材；
  - `capybara` 字符串仅出现 1 次，属于旧设置迁移清洗白名单（不包含 3D 渲染/加载代码/UI）。

## 9. Git 工作区与未提交修改保护情况

- 本阶段未执行 `git reset/checkout stash`、未提交、未推送；沿用并扩充当前工作区未提交内容。
- 已有未提交修改均保留：`.gitignore`、`CHANGELOG.md`、`docs/*`、`AiChat.vue`、`useAIChat.ts`、`ai-chat.css`、`scales.css`、`MAI.vue`、`AiApprovalBar.vue`、`usePetUi.ts`、`petSound.ts`、`pet2d-lab.html`、`pet2d/` 全部文件、`vite.config.ts`（dev-only 本地素材中间件）、`bear-2d`/`cat-2d` 素材等。
- 主动按本阶段需求修改：`PetLayer.vue`（基于当前未提交版本增量改造）、`Pet2D.vue`、`pet2dEngine.ts`/`petBear2DEngine.ts`（仅解除类型依赖）、`assets.d.ts`、`CREDITS.md`、`package.json`、`pnpm-lock.yaml`、`../README.md`/新增 `STAGE4_REPORT.md`。
- 主动删除：`petEngine.ts`（含其已有未提交修改，按要求退役 3D）、`pet-capybara.glb`、`pet-cat.glb`（untracked）。
- 本地第三方素材仍在已 gitignore 的 `frontend/.local/sprite-pet-pets/`（usagi/guga/trump/index/contact-sheet/trump-preview），`git status` 不包含 `.local`。

## 10. 尚存问题

1. 正式运行资源仍为自有 `cat-2d`（6 行/10 Clip 技术占位）与开发期本地 usagi/guga/trump；原银灰白虎斑猫方案已作废，专属角色素材尚未制作（等待用户参考图），正式发布前必须替换并从生产/本地隔离清理第三方素材。
2. 语义占位映射：`pounce→jump`、`puff→idle`、`think→look`、`thrown→jump`（一次性播完停驻末帧）；后续专属角色素材应补全对应动作 Clip 以达到自然表现。
3. 历史未引用文件保留：`frontend/src/lib/pet2dEngine.ts`、`petBear2DEngine.ts`、`frontend/src/assets/pet/cat-2d`、`bear-2d`；以及历史原型 `frontend/prototype/pet.html`（含旧 WebGL 3D 原型，不在运行路径/构建中）和旧文档 `docs/12-pet-design.md`（原有未提交修改保留）；建议下一轮确认后清理/更新。
4. 睡眠时右键菜单会先唤醒宠物，因此菜单项“叫醒它”主要通过自动睡眠前的菜单状态存在，右键路径实际显示“让它休息”；为既有行为保留，可后续统一。
5. 开发模式设置会显示本地测试角色选项（生产已完全移除分支和素材）；发布前需确保 `.local` 不随发布环境提供。
6. 音效目前统一为 Web Audio 合成猫叫（占位），后续可按角色替换音效资源；`frontend/node_modules/.pnpm` 下可能残留 three 的未链接存储缓存（package/lock/构建均无引用，可运行 `pnpm prune` 清理）。

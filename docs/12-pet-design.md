# 12 桌面宠物：Workbench 2D 桌宠设计

> 面向：开发者 ｜ 状态：**正式 2D 桌宠已接入；默认角色为三花小猫 `calico-cat`（依据用户 2026-12-16 参考图原创制作，11 动作 / 144 帧 / 352×352 透明 WebP）**；旧 `cat` 技术占位已移除，3D 方案已退役。  
> 关联文档：`11-ui-design-system.md`（令牌与基础组件）、`03-design.md`（AI 网关 / 审计 / SSE）、`frontend/src/pet2d/docs/README.md`（引擎/接口/测试台）、`frontend/src/pet2d/docs/ASSET_SPEC.md`（素材规范）、`frontend/src/pet2d/docs/CHARACTER_DESIGN.md`（角色设计方案）、`frontend/src/pet2d/docs/THIRD_PARTY_NOTICES.md`（第三方边界）、`frontend/src/assets/pet/CREDITS.md`（素材来源与限制）。  
> 历史说明：3D 桌宠（Three.js/GLB/水豚/360° 检视）已于第四阶段退役；旧 2D 引擎、重复素材与旧 3D 原型页已于第五阶段清理；旧 `cat` 技术占位已在默认角色切换为三花小猫后移除。

## 1. 目标与体验

- 宠物是住在 Workbench 网页里的 **2D Canvas 桌宠**：在视口内自由漫游、自主停留/睡眠、可点击/双击/悬停互动、可拖动/抛掷、带右键菜单与设置、可避让 AI 面板；默认角色为基于用户参考图原创制作的 **三花小猫 `calico-cat`**（不再采用旧“原创银灰白虎斑猫”方案）。
- 默认关闭，启用后挂载在 `App.vue` 顶层的全局悬浮层 `PetLayer.vue`，切换页面不卸载组件（仅隐藏/暂停宿主 DOM 与循环，返回时恢复）。
- 不阻塞正式操作：悬浮层 `pointer-events: none`，仅宠物命中区域接收事件；AI 对话面板与右下角 FAB 区域出现时自动避让；不改写 Workbench 数据、不触发真实按钮。
- 不新增全局路由；未登录、`/login`、`/s/*`、`/m*` 不显示桌宠；`prefers-reduced-motion` 下不自主漫游并关闭部分动效。

## 2. 架构与职责边界

### 2.1 总体分层

```text
App.vue
 └─ PetLayer.vue（全局入口 + 唯一管理层/控制者）
     ├─ 入口/设置/右键菜单/气泡/Web Audio 音效（petSound.ts / usePetUi.ts）
     ├─ 路由可见性 hostVisible · 位置记忆 · 窗口 resize · 页面可见性循环管理
     ├─ 自主漫游/停留/睡眠状态机
     ├─ 指针交互：hover/单击/双击/拖动/抛掷/重力/边界反弹
     ├─ AI 面板与 FAB 避让（.ai-panel / #fab-dock）
     └─ <Pet2D controlled />（渲染宿主）
          ├─ SpriteLoader：manifest 发现、图集加载、尺寸/别名/fallback 校验、释放
          ├─ AnimationPlayer：非均匀帧时长、循环/一次性、交叉淡入
          └─ SpriteRenderer：Canvas 2D（DPR≤2、镜像、视线/按压、fallback 占位）
```

### 2.2 职责边界（强约束）

| 模块 | 负责 | 不负责 |
|---|---|---|
| `frontend/src/components/pet/PetLayer.vue` | 桌宠启用/关闭；配置与设置弹窗；**唯一位置控制**（视口坐标、`wb-pet-position` 位置记忆/恢复、窗口 resize clamp）；**唯一物理控制**（拖动、抛掷、重力、边界碰撞）；**唯一正式语义行为状态源**（`PetState`）；自主漫游/停留/睡眠；指针事件与点击/双击竞争；右键菜单/气泡/音效；AI 面板/FAB 避让；路由/登录态/页面可见性生命周期 | 不加载精灵图、不直接绘制 Canvas、不实现动画时间轴 |
| `frontend/src/pet2d/components/Pet2D.vue` | Sprite Sheet 加载与校验；Canvas 2D 渲染；Clip 动画播放/帧时间轴/交叉淡入；角色朝向镜像、视线倾斜、按压形变；加载失败 fallback；`controlled` 模式下接收 `behavior/facing/lookX/lookY/pressed` 等外部驱动 | **受控模式下不控制位置**、不创建内部行为机、不绑定指针监听、不参与桌面漫游/物理/菜单/音效 |
| `frontend/src/pet2d/core/*`、`behavior/*`、`interaction/*` | manifest/Clip 解析与校验、渲染器、独立模式行为机与交互控制器（仅测试台/独立组件使用） | 不影响正式 `PetLayer` 的语义状态机与位置控制权 |
| `frontend/src/lib/petSound.ts` | Web Audio 合成猫叫，支持 `playMeow(muted)` 与 `stopMeow()` 立即停止 | 不依赖音频资源文件；不管理宠物状态 |
| `frontend/src/composables/usePetUi.ts` | 设置弹窗共享开关（AI 对话头部/入口按钮/右键菜单共用） | 不处理桌宠行为 |

### 2.3 控制权与单一事实源

1. **位置唯一控制者：`PetLayer.vue`**。`Pet2D.vue` 的 `controlled` 模式不调用任何位置更新接口，仅渲染自身 Canvas；位置通过 `.pet` 元素的 `translate3d` 更新，并写入 `localStorage['wb-pet-position']`（节流保存，拖动/落地/重置/隐藏/路由隐藏/退出时立即保存）。
2. **行为状态唯一事实源（正式接入）：`PetLayer.vue` 的 `PetState`**：
   - `idle / walk / run / jump / sit / sleep / stretch / groom / look / paw / think / drag / thrown / touch / puff / pounce`；
   - 通过 `toPet2DBehavior()` 映射到 `Pet2D` 标准行为（`pounce→jump`、`puff→idle`、`think→look`、`touch→paw`，其余同名）；
   - 一次性动作的计时长度通过 `Pet2D.getBehaviorClipDurationMs()` 从当前角色 manifest 的 Clip 时长读取，自动适配不同角色素材；
   - `Pet2D` 在 `controlled` 模式下不创建 `PetBehaviorController`，不响应内部指针事件，避免旧状态机与新引擎重复触发动作。
3. **动画状态归属：`Pet2D.vue`**。它负责把行为映射到具体 Clip（`direct → aliases → idle → 首个 Clip`）、按 `durations/fps/speed` 推进帧、处理 `loop` 与 `fallback`、交叉淡入、朝向镜像与视觉表现；不改变业务语义状态。
4. **独立测试模式（`controlled=false`）**：`Pet2D` 仍可在 `pet2d-lab.html` 中独立运行，内部 `PetBehaviorController` 提供 `drag > 一次性动作 > hover > near > resume > sleep > autonomous > idle` 优先级、单时间戳调度与 `actionId` 单 Clip 重启；正式 `PetLayer` 不使用该内部行为机。

## 3. 行为、交互与体验规则

### 3.1 行为状态机

- **漫游**：`safeTarget()` 随机选取避开障碍的目标点；距离 >420px 为 `run`（235 px/s），否则 `walk`（100 px/s）；到达后 `idle` 并重新调度；`roam=false` 或 `prefers-reduced-motion` 时不产生自主移动。
- **随机停留**：`scheduleNext()` 以 0.8–1.8s 间隔随机选择：走动 62% / 坐下 16% / 伸懒腰 11% / 洗脸 11%；自主行为不重置用户无操作睡眠计时。
- **睡眠**：无用户操作超过 28s 进入 `sleep`；点击、左键按下、右键菜单选择动作、菜单“叫醒它”等可唤醒；睡眠中右键**仅打开菜单、不自动唤醒**。
- **鼠标靠近/悬停**：鼠标在宠物矩形 230px 内且 `idle` 时进入 `look`；360px 内计算 `lookX/lookY` 传给 `Pet2D` 做视线倾斜；移出后回到 `idle`。
- **点击/双击竞争**：
  - 左键按下开始手势并取消当前一次性动作计时器与 `busy`；移动超过 5px 进入 `drag` 并取消待判定单击；
  - 未拖动释放后 220ms 判定单击 → `touch()`（`paw` + 气泡 + 猫叫）；双击（220ms 内第二次释放）→ `happyJump()`（`jump` + 气泡 + 猫叫）；
  - `touch / jump / paw / stretch` 等一次性动作使用独立 `actionTimer`；新动作/新点击/新菜单指令会先清理旧计时器，避免多个定时任务并发污染状态。
- **拖动/抛掷/物理**：拖动中 `drag` 状态；释放速度 >260 进入 `thrown`，否则高处释放进入下落，底部释放直接回 `idle`；`GRAVITY=2400`，左右/顶部/底部边界反弹衰减；落地后 `idle`、保存位置并重新调度。
- **拖动结束恢复**：`drag` → 释放后根据速度进入 `thrown` 或 `idle`；若鼠标仍悬停在宠物上，下一帧由 `look` 接管；`pointercancel` / 页面隐藏时也会收尾为 `idle`，不会停留在 `drag`。
- **漫游关闭**：设置或菜单关闭 `roam` 时立即清除目标点、取消 `nextTimer`、停止 `walk/run` 并回 `idle`；关闭期间仅保留用户拖动、AI 面板/FAB 避让与窗口 clamp 造成的位移，无自主移动。
- **菜单状态一致性**：
  - 睡眠时右键打开菜单**不唤醒**，菜单显示“叫醒它”；
  - 非睡眠时显示“让它休息”；`sit` 时显示“站起来”/否则“坐下”；漫游显示“停止漫游”/“继续漫游”；静音显示“静音”/“取消静音”；
  - 睡眠状态下选择“叫醒它”会醒来并显示醒来气泡；选择其他动作会静默唤醒并立即执行；关闭菜单则保持原睡眠状态；
  - 任何菜单动作会先结束当前一次性动作，避免“坐下中点击跳一下无反应”。
- **音效与静音**：`playMeow(settings.muted)` 在 `touch()` / `happyJump()` 中触发；`playMeow(true)` 与 `stopMeow()` 会立即停止当前振荡器；静音时同时隐藏气泡、停止已有音效、后续不产生新音效；关闭宠物/组件卸载也调用 `stopMeow()`。
- **AI 面板/FAB 避让**：每 200ms 读取 `.ai-panel`、`#fab-dock` 可见矩形；宠物与扩展 8px 的避让区相交时推到最近空白位置，非静音且冷却 12s 时气泡提示“我挪一下，不挡你聊天。”。
- **窗口尺寸变化**：`resize` 时刷新障碍、clamp 位置与目标点、必要时避让、更新 transform 并保存位置。
- **位置记忆**：`localStorage['wb-pet-position']` 保存 `{version:1,x,y}`；刷新/启用时恢复并 clamp/避障；无记录或点击“重置位置”时回到默认位置（视口宽 36%、底部）；设置键 `wb-pet-settings` 保存 `{enabled, roam, muted, character}`，旧角色 id（`bear/capybara/cat` 等）自动迁移为当前默认 `calico-cat` 并保持其他字段。
- **页面隐藏/恢复**：`visibilitychange` 隐藏时停止 PetLayer rAF、清除下次调度、若正在拖动则收尾为 `idle`、保存位置；Pet2D 自身隐藏时停止 rAF 并冻结时间轴；恢复时重置时间戳、按需恢复 `scheduleNext` 与循环，不累积 rAF/定时器。
- **路由切换/登出/重新登录**：`hostVisible` 变为 false 时暂停循环、关闭菜单与设置弹窗、清理点击/动作/醒来计时器与音效、释放 Pet2D DOM、重置交互状态为 `idle` 并保存位置/保留设置；重新可见且启用时 clamp 位置、重新加载所选角色并恢复 `scheduleNext`/rAF。

### 3.2 AI 自主思考行为层（第六阶段 Mock 阶段）

- **默认关闭与设置兼容**：`wb-pet-settings` 新增 `aiEnabled`（默认 `false`）；旧设置缺少该字段时自动视为 `false`，保留 `enabled/roam/muted/character`；设置弹窗新增“AI 自主思考”开关，关闭时立即取消 AI 请求/超时定时器并清空待执行意图。
- **独立纯 TS 模块**：`frontend/src/pet2d/ai/{PetAIController,PetContext,PetPersonality,PetLocalRules,PetIntent,PetIntentExecutor,PetAIProvider,MockPetAIProvider}.ts`，不依赖 Vue/DOM/Canvas；只通过只读宿主快照与窄端口 `PetIntentHostPort` 与 `PetLayer` 通信。
- **单一调度器**：AI 不创建第二套动作调度器；仍由 `PetLayer.scheduleNext()` 在空闲窗口优先消费已就绪的合法意图，否则严格走本地规则（仍为原概率：走动 62% / 坐下 16% / 伸懒腰 11% / 洗脸 11%，时长策略不变）。AI 请求异步且不阻塞动画。
- **兜底**：AI 关闭、不可用、超时、网络失败、非法 JSON/动作、冷却或缓存命中期间，全部由本地规则接管；睡眠仍完全由现有本地无操作超时逻辑控制，AI 不得触发 `sleep`。
- **白名单与安全**：AI 仅可输出 `idle/look/walk/run/sit/groom/stretch/paw/jump`；禁止 `drag/thrown/touch/puff/pounce/sleep`；意图字段固定 `action/reason/priority/duration/interruptible`，未知字段/非法类型/超长响应/非法 JSON 全部拒绝；`reason` 仅内部诊断，不显示气泡、不执行 HTML；AI 不指定坐标/目标点/DOM/脚本/工具/文件/聊天/身份信息；`walk/run` 的目标点由 `PetLayer` 本地 `safeTarget()` 选定。
- **优先级与门卫**：保持 `拖动 > 一次性动作 > Hover > Near > Resume > Sleep > Autonomous > Idle`；AI 意图最终必须通过 `PetLayer` 校验（启用、AI 开关、页面可见、漫游开启、非 reducedMotion、非拖动/抛掷/一次性 busy、菜单关闭、`idle`、非睡眠）；用户操作始终优先并触发旧上下文失效/在途请求取消。
- **节流与预算**：常规思考 3–5 分钟（180–300s 随机）、全局最小请求间隔 60s、用户交互后 debounce 3s、单次超时 4s、单请求锁（并发最多 1）、相同上下文缓存 2 分钟、失败退避 30/60/120/300s、显眼主动动作（`paw`/`jump`）5 分钟冷却且每 5 分钟最多 1 次；页面隐藏/路由隐藏/关闭桌宠/卸载立即取消请求与清理缓存/定时器。
- **Provider**：当前开发服务器使用 `MockPetAIProvider`（覆盖合法/非法动作、禁用 sleep、错误 JSON、超长、超时、网络失败、延迟与旧上下文响应），生产构建暂使用 `UnavailablePetAIProvider` 自动回退本地规则；真实 `POST /api/pet/think` 接入方案见 `frontend/src/pet2d/docs/STAGE6_MOCK_REPORT.md`。
- **当前内部情绪**：`calm/curious/happy/sleepy/affectionate/startled` 仅由事件与动作结果更新，不新增美术素材；不引入 AI 自由气泡文本。

## 4. 动画与素材规范

- **角色**：`frontend/src/pet2d/assets/calico-cat/`（三花小猫，当前正式默认角色，依据用户参考图原创制作）：11 个 Clip（idle/walk/run/sleep/look/sit/jump/paw/groom/stretch/drag）/ 144 帧 / 352×352 透明 WebP / 约 2.30 MB；`manifest.json` 配置别名与 `jump/paw/stretch` 的 `fallback: idle`。离线生成脚本 `frontend/scripts/pet2d/gen-calico-cat-2d.py`（不打包）。旧 `cat` 技术占位已移除。
- **manifest 与引擎解耦**：引擎只读 manifest；新增角色只需在 `frontend/src/pet2d/assets/<id>/` 放置 `manifest.json` 与图集，并在 `frontend/src/pet2d/config/manifest.json` 的 `characters` 登记（`defaultCharacter` 按需调整）。禁止在引擎中针对 `usagi/guga` 或未来专属角色名写死逻辑。
- **支持能力**：可变帧数、非均匀帧时长 `durations` 或 `fps`、`speed`、循环/一次性、多 Sheet（多个 `file`）、同 Sheet 多行（`row`）、`defaultFacing` 镜像朝向、`aliases` 语义别名、Clip `fallback`（加载时校验目标存在；受控模式一次性 Clip 播完且宿主尚未切换行为时淡入 fallback）、加载失败保留旧角色 / 无可用角色绘制 fallback 占位图。
- **专属角色素材规范（基于用户参考图：Q 版三花小猫）**：完整规格、角色设计方案流程、manifest 示例、图集尺寸、安全边距、动作清单与验收标准见 **`frontend/src/pet2d/docs/ASSET_SPEC.md`**；角色特征拆解、概念稿与待确认问题见 **`frontend/src/pet2d/docs/CHARACTER_DESIGN.md`**。参考图片是唯一角色外观依据；保持角色原有特征，不擅自猫化、拟人化或改变画风；先审核正面/侧面/背面/基础姿态设计方案，再制作动作；优先动作 `idle、walk、run、sleep、look、jump、paw`，并补齐适配现有引擎的 `sit、groom、stretch、drag`（或经确认的别名方案）。首版素材已按确认的设计方案生成并完成测试台/正式接入验证；后续调整仍以参考图与用户确认为准。

## 5. 第三方素材与发布要求

- **仓库与生产构建禁止包含**：Sprite Pet `pets/` 第三方宠物素材、`usagi/guga/trump` 等本地测试素材、测试页面 `pet2d-lab.html`、本地素材加载逻辑、3D 桌宠代码/模型。
- **本地开发隔离**：`frontend/.local/sprite-pet-pets/` 被根 `.gitignore` 排除，由 `frontend/vite.config.ts` 的 `pet2dLocalAssets` 仅开发服务器（`apply: 'serve'`）映射到 `/pet2d-local/*`；开发模式设置/测试台可读取，不提交、不推送、不部署、不打包、不分发、不商用。
- **来源与限制**：详见 `frontend/src/pet2d/docs/THIRD_PARTY_NOTICES.md` 与 `frontend/src/assets/pet/CREDITS.md`；Sprite Pet 代码思路为 MIT 许可，但 `pets/` 素材不在 MIT 范围内；此前已有一封许可邮件发出，之后不联系、不跟进作者。
- **发布前检查**：正式默认角色已切换为三花小猫 `calico-cat`；正式发布前需确认角色素材的原创/授权记录，并确保 `frontend/.local/` 中第三方测试素材与审核预览不进入仓库/发布环境，核对 `git status` 与生产 `dist/`。

## 6. 模块拆分与当前文件

```text
frontend/src/components/pet/PetLayer.vue   # 全局悬浮层：启用/设置/菜单/位置/物理/漫游/避让/音效/状态机（唯一控制者）
frontend/src/pet2d/components/Pet2D.vue    # 2D 渲染宿主：受控模式 + 独立测试模式
frontend/src/pet2d/core/                   # SpriteLoader / AnimationPlayer / SpriteRenderer / CodexAtlasAdapter / appConfig / types
frontend/src/pet2d/behavior/               # PetBehaviorController（独立模式行为机，测试台使用）
frontend/src/pet2d/interaction/            # PetInteractionController（独立模式交互，测试台使用）
frontend/src/pet2d/ai/                     # 独立 AI 行为层（Mock 阶段）：控制器/上下文/意图/执行器/性格/本地规则/Provider
frontend/src/pet2d/config/manifest.json    # 默认角色(calico-cat)/角色注册/行为时序
frontend/src/pet2d/assets/calico-cat/      # 唯一正式角色：三花小猫（11 WebP + manifest）
frontend/src/pet2d/lab/ + pet2d-lab.html   # 独立测试台（仅 dev，不进生产构建）
frontend/src/pet2d/docs/                   # 当前文档：README / ASSET_SPEC / CHARACTER_DESIGN / THIRD_PARTY_NOTICES / STAGE6_MOCK_REPORT
frontend/src/pet2d/docs/reports/           # 阶段报告归档：TEST_REPORT / STAGE4_REPORT / STAGE5_REPORT
frontend/scripts/pet2d/gen-calico-cat-2d.py # 三花小猫离线生成脚本（不参与打包）
frontend/src/lib/petSound.ts               # Web Audio 合成猫叫（playMeow / stopMeow）
frontend/src/composables/usePetUi.ts       # 设置弹窗共享开关
frontend/src/assets/pet/CREDITS.md         # 素材来源与限制记录
```

## 7. 后续阶段（建议）

1. **已完成**：设计方案经用户确认；首版 `calico-cat` 11 动作图集与 manifest 已生成，默认角色已切换为 `calico-cat`，旧 `cat` 技术占位已移除；文档/脚本/审核预览目录已整理为 `frontend/src/pet2d/docs/`（`reports/` 归档历史报告）、`frontend/scripts/pet2d/gen-calico-cat-2d.py`、`frontend/.local/calico-cat-review/`。
2. **第六阶段（进行中）**：独立 AI 行为层与 Mock 完整链路已完成并通过回归/构建（默认关闭、本地规则兜底、安全白名单、频率/缓存/退避/上下文清理）；等待审核后实施最小 Go 接口 `POST /api/pet/think`（复用现有 AI 网关、无工具/RAG/记忆/运行记录/审计/SQLite 改动）并替换生产 Provider。
3. **增强体验**（按需）：更多动作 Clip（如独立 `thrown/puff/click` 细节）、可配置睡眠/漫游参数；均保持 manifest 与引擎解耦。

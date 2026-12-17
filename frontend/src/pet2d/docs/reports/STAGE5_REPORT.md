# 第五阶段报告：2D 桌宠工程清理与体验完善

- 日期：2026-12-16

> **2026-12-16 后续完成**：默认角色已切换为三花小猫 `calico-cat`，旧 `cat` 技术占位已移除；文档/脚本/审核预览目录已整理为 `frontend/src/pet2d/docs/`（历史报告在 `docs/reports/`）、`frontend/scripts/pet2d/gen-calico-cat-2d.py`、`frontend/.local/calico-cat-review/`。
>
> **2026-12-16 需求调整与参考图补充**：原“原创银灰白虎斑猫”素材方案作废，不按其外观制作素材。`../ASSET_SPEC.md` 已改为**基于用户提供的参考图片建立专属桌宠角色素材规范**（参考图为唯一外观依据；保持原有特征，不擅自改变物种/拟人化/改画风；先确定正/侧/背与基础姿态并审核，再制作 Idle/Walk/Run/Sleep/Look/Jump/Paw 等动作；全动作造型/比例/颜色/细节一致；最终适配现有 manifest 与 Sprite Sheet 引擎）。2026-12-16 已收到用户参考图（Q 版三花小猫），并生成角色设计方案草案 `../CHARACTER_DESIGN.md` + 概念图待审核；用户已确认设计方案；首版 `calico-cat`（三花小猫）11 动作图集与 manifest 已生成于 `assets/calico-cat/` 并通过测试台与正式接入冒烟验证（详见 `../CHARACTER_DESIGN.md` §7），默认角色暂保持 `cat` 技术占位待最终审核切换。本报告的清理/交互修复/65 项回归/构建隔离结论保持有效。

- 范围：清理旧 2D 引擎/重复素材/旧 3D 原型；统一更新 2D 文档与原创素材规范；修复菜单/交互/静音/漫游/路由恢复体验；完整回归与构建验证。
- 未制作角色素材（原银灰白虎斑猫方案已作废，现等待用户参考图）、未改变整体架构、未修改 Go 后端/SQLite、未提交/推送 Git、未联系第三方作者。

## 1. 删除文件清单及依据

| 删除项 | 类型 | 依据 |
|---|---|---|
| `frontend/src/lib/pet2dEngine.ts` | 旧 2D 引擎 | 全局检索无任何 import/动态加载/资源 URL/配置引用；正式 PetLayer 已使用 `Pet2D.vue`；仅历史文档/history 提及 |
| `frontend/src/lib/petBear2DEngine.ts` | 旧 2D 演示引擎 | 同上；唯一用途为已移除的小熊演示入口，无运行时依赖 |
| `frontend/src/assets/pet/bear-2d/`（`bear.webp`） | 废弃 2D 素材 | 仅被 `petBear2DEngine.ts` 引用；旧引擎删除后无任何引用；旧小熊演示入口已移除 |
| `frontend/src/assets/pet/cat-2d/`（10 WebP + manifest） | 重复 2D 素材 | SHA-256 对比确认 10 张图与 `frontend/src/pet2d/assets/cat/` 完全一致；旧 manifest 仅元信息不同；正式唯一来源保留在 `frontend/src/pet2d/assets/cat/`，旧路径无代码引用 |
| `frontend/prototype/pet.html` | 旧 3D 行为原型 | 单文件内联迷你 WebGL 3D 机器人原型（M0），无外部依赖、不属于应用运行/构建路径；仅被 `frontend/prototype/index.html` 卡片与旧设计文档引用；已同步移除卡片 |

同时移除 `frontend/prototype/index.html` 中“桌面宠物/3D 伙伴”展示卡片；`frontend/src/assets/pet/` 现在仅保留 `CREDITS.md`。

## 2. 保留文件清单及原因

- **正式运行代码**：`frontend/src/components/pet/PetLayer.vue`、`frontend/src/pet2d/**`（`Pet2D.vue`、core/behavior/interaction、config、assets/cat、lab）、`petSound.ts`、`usePetUi.ts`、`App.vue`——正式 2D 桌宠与独立测试台所需。
- **唯一正式素材**：`frontend/src/pet2d/assets/cat/`（10 WebP + manifest，当前占位角色）；不得删除。
- **本地第三方测试素材**：`frontend/.local/sprite-pet-pets/`（`usagi`、`guga`、`trump`、`index.json` 等）——按用户要求保留用于本地非公开测试；已被 `.gitignore` 排除，不在 git/构建中。
- **开发隔离**：`frontend/vite.config.ts` 的 `pet2dLocalAssets`（`apply: 'serve'`）与 `frontend/pet2d-lab.html`（仅开发测试页）。
- **文档**：`docs/12-pet-design.md`、`frontend/src/pet2d/docs/README.md`、`../ASSET_SPEC.md`、`../THIRD_PARTY_NOTICES.md`、`frontend/src/assets/pet/CREDITS.md`、`STAGE4_REPORT.md` / `TEST_REPORT.md`（历史报告保留并加清理提示）、`docs/README.md`（其他既有修改保留）。
- **受保护项**：Go 后端、SQLite、现有 3D 退役结论（未重新引入 Three.js）；未修改 `App.vue`/`usePetUi.ts` 等非必要文件。

## 3. 全部文档更新清单

| 文件 | 更新内容 |
|---|---|
| `docs/12-pet-design.md` | 重写为纯 2D 桌宠设计：架构/职责边界、位置与行为/动画控制权、漫游/睡眠/点击竞争/菜单/静音/避让/位置记忆/窗口/可见性/路由恢复规则、原创素材规范入口、第三方素材隔离与发布前替换要求；删除失效 3D 设计说明 |
| `docs/README.md` | 更新 12 号文档目录描述为 2D 桌宠架构/原创素材规范/第三方边界（保留其余既有修改） |
| `frontend/src/pet2d/docs/README.md` | 重写为第五阶段现状：职责表、单一事实源、交互体验规则、引擎能力、角色替换、本地测试素材名单（usagi/guga/trump）、组件 API（含 controlled 受控 props）、文档索引 |
| `frontend/src/pet2d/docs/CHARACTER_DESIGN.md`（新增） | 基于用户参考图（Q 版三花小猫）的角色设计方案草案：特征拆解/近似色值/概念图路径与偏差自检/基础姿态与动作规划/菜单映射提案/待用户确认问题 |
| `frontend/src/pet2d/docs/ASSET_SPEC.md`（新增，随后按需求调整） | 基于用户参考图的专属角色素材规范：参考图为唯一外观依据、不擅自猫化/拟人化/改画风、先审核正/侧/背/基础姿态再制作动作、角色一致性与图集/透明边距/基线、可变帧数/非均匀时长/多 Sheet/同行多行、朝向、动作清单（P0 Idle/Walk/Run/Sleep/Look/Jump/Paw；P1 Sit/Groom/Stretch/Drag）、别名/fallback、中性 manifest 示例、技术验收与审核/接入流程 |
| `frontend/src/pet2d/docs/THIRD_PARTY_NOTICES.md` | 保留 Sprite Pet MIT 文本；明确 `pets/` 非 MIT、仓库/构建不含第三方素材、本地 `.local` 测试名单及限制、不联系作者、发布前替换要求 |
| `frontend/src/assets/pet/CREDITS.md` | 仅保留唯一正式占位素材来源（`pet2d/assets/cat`）、本地第三方测试素材限制、已清理历史素材/引擎/3D/原型记录 |
| `frontend/src/pet2d/docs/reports/STAGE4_REPORT.md`、`TEST_REPORT.md` | 顶部加入“第五阶段已清理旧文件，以当前文档为准”的提示条 |
| `frontend/src/pet2d/docs/reports/STAGE5_REPORT.md`（新增） | 本阶段完整交付报告 |
| `frontend/src/pet2d/assets/cat/manifest.json` | 更新 `source` 为唯一正式来源路径；为 `jump/paw/stretch` 增加 `fallback: "idle"` |
| `frontend/src/pet2d/config/manifest.json` | 更新 `cat` 注册 label/note（自有 2D 占位、唯一正式来源） |
| `frontend/src/pet2d/lab/LabApp.vue` | 更新默认素材说明文案（移除旧路径指向） |
| `frontend/prototype/index.html` | 移除旧 `pet.html` 桌面宠物 3D 原型卡片 |

## 4. 菜单和交互问题修复记录

1. **睡眠右键菜单逻辑一致**：`onContextMenu` 不再自动唤醒；睡眠时右键仅打开菜单并显示“叫醒它”，按 Esc/点击外部关闭菜单保持睡眠；点击“叫醒它”才醒来；唤醒气泡仅在 420ms 后仍为 `idle` 时显示，避免覆盖后续动作气泡。
2. **菜单状态与动作指令**：睡眠/坐下/漫游/静音标签按真实状态显示（叫醒它/让它休息、站起来/坐下、停止/继续漫游、静音/取消静音）；菜单动作前调用 `resetTransientAction()` 清理旧 `actionTimer`/`busy`，用户菜单指令可抢占进行中的一次性动作（如坐下中点击“跳一下”立即执行）；睡眠中点击其他动作静默唤醒并执行；`goSleep` 同步关闭菜单/下次调度并隐藏气泡。
3. **点击/双击/拖动事件竞争**：左键按下清理旧动作计时器与 `busy`；拖动超过 5px 取消待判定单击；220ms 内二次释放触发双击；双击/单击在动作播放中可抢占并重启对应动作；连续点击/拖动不会堆叠动作计时器。
4. **拖动结束恢复**：释放后按速度进入 `thrown` 或 `idle`；鼠标仍悬停时由 `look` 接管；拖动打断进行中动作后正确恢复；`pointercancel` 与页面隐藏时收尾为 `idle`，不再卡在 `drag`。
5. **漫游关闭彻底停止自主移动**：关闭 `roam` 时清除目标点与 `nextTimer`，立即停止 `walk/run` 并回 `idle`；关闭期间保留用户拖动、窗口 clamp 与 AI 面板/FAB 避让（明确为必要非自主位移）。
6. **静音彻底停止音效**：`petSound.ts` 新增 `stopMeow()`，`playMeow(muted)` 在静音时立即停止并返回；新猫叫前停止上一段避免重叠；`onMenuAction('mute')`、`watch(settings.muted)`、关闭宠物、禁用宠物、组件卸载、宿主隐藏均调用停止；静音时同时隐藏气泡。
7. **页面隐藏/路由切换/重新登录恢复**：
   - 页面隐藏：停止 PetLayer rAF、清除下次调度、若在拖动中则收尾 idle、保存位置；Pet2D 隐藏停 rAF/冻结时间轴；恢复不累积循环。
   - 路由切换/登出：`hostVisible=false` 时 `suspendForHostHidden()` 暂停循环、关闭菜单与设置弹窗、清理点击/动作/醒来计时器、停止音效、释放 Pet2D DOM、重置交互/idle、保存位置并保留设置；重新可见后 clamp 位置、重载所选角色、恢复调度与 rAF。实测睡眠+设置弹窗打开时登出再登录，返回 idle/ready、设置弹窗已关闭、位置保持。
8. **动画 fallback 支持**：`Pet2D.vue` 受控模式一次性 Clip 播完且宿主尚未切换行为时按 Clip `fallback` 淡入回退 Clip；`parsePet2DManifest` 增加 `fallback` 目标存在性校验；`assets/cat` 的 `jump/paw/stretch` 声明 `fallback: "idle"`。

## 5. 专属角色素材规范（2026-12-16 调整后）

完整规范见 `frontend/src/pet2d/docs/ASSET_SPEC.md`（基于用户提供的参考图片；原银灰白虎斑猫方案作废）：
- **唯一外观依据**：用户参考图片决定角色外形、轮廓、比例、颜色/配色、五官、材质、服装/配饰、线宽、光影与画风；当前参考图为 2026-12-16 提供的 Q 版三花小猫，已在 `../CHARACTER_DESIGN.md` 输出设计方案与概念图待审核；不再按旧“银灰白虎斑猫”方案制作素材。
- **角色保护红线**：保持角色原有特征，不擅自猫化、拟人化、兽化或改变画风/配色/比例/关键细节；参考图未明确处先出设计方案请用户确认，不得擅自定稿。
- **先设计审核、再做动作**：先提交《角色设计方案 + 正面/侧面/背面/基础姿态图》审核还原度，通过后制作动作；优先完成用户指定的 Idle、Walk、Run、Sleep、Look、Jump、Paw 等核心动作，再补齐适配现有引擎的 Sit、Groom、Stretch、Drag（或经确认的别名方案）。
- **一致性**：全部动作保持与参考图一致的造型、比例、颜色、细节、线宽与画风；锁定不可偏离特征；循环首尾无缝，一次性动作结束回退自然，锚点/中心不漂移。
- **技术规格**：推荐 `frameSize [352,352]`（技术占位默认，全动作统一）；左右透明边距 ≥8%、顶部/底部 ≥6%、默认落地锚点 94%±1%（特殊角色可在设计方案确认统一锚点）；透明 RGBA WebP/PNG；支持可变帧数、非均匀 `durations`/`fps`、`speed`、多 Sheet、同 Sheet 多行 `row`、`defaultFacing` 镜像、`aliases`、`fallback`；manifest 与引擎解耦，加载器校验尺寸/别名/fallback。
- **技术格式示例**：中性 `custom-pet` manifest 示例（11 Clip、共享 `locomotion.webp` 的 walk/run 两行）已通过实际 `parsePet2DManifest` 校验；非法别名/fallback 被拒绝。示例不绑定任何角色外观，待参考图确定后替换名称/来源/图集内容。
- **接入流程**：用户提供参考图 → 设计/姿态审核 → 动作图集与 manifest → `pet2d-lab.html` 验收 → 用户审核还原度/一致性/技术规格 → 注册新角色并切换默认角色，替换当前 `assets/cat` 技术占位（当前占位不再作为未来默认角色方向）。
- 本阶段只维护规范/流程，不生成图片、不替换正式角色。

## 6. 自动化回归测试结果

环境：Vite dev（4020）+ Headless Chrome（1440×1040，SwiftShader），伪造登录态 + `/api` mock，不触碰真实后端/DB；结果 `/tmp/pet2d_s5_formal_result.json`：**65/65 通过，控制台 0 error / 0 warning / 0 JS exception**。

| 验收项 | 结果摘要 |
|---|---|
| 桌宠显示与隐藏 | 通过：设置启用后 Canvas 非空（5,836 像素）、Pet2D `ready`；登出 `/login` 时 `.pet-host` 隐藏 |
| 刷新位置恢复 | 通过：拖动到 (342.5, 848) 保存，刷新后恢复同坐标，状态 idle |
| 自主漫游与睡眠 | 通过：观察到 run/walk 位移；漫游中关闭立即停止（坐标不变）；无操作约 30.4s 进入 sleep（Clip=sleep）；点击唤醒→paw |
| 点击/双击/悬停 | 通过：hover→look；单击→paw+气泡+音效；双击→jump+音效；静音后无新音效/无气泡 |
| 拖动/抛掷/重力/碰撞 | 通过：拖动打断坐下并恢复 idle；抛掷采样 31 点重力下落（yMin 724.16→yMax 848）与落地反弹且始终在边界内 |
| 菜单与设置 | 通过：12 项菜单；睡眠右键不唤醒且显示“叫醒它”、关闭保持睡眠、点击叫醒、其他动作静默唤醒；坐下中跳一下可抢占；坐下/伸懒腰/洗脸/扑/炸毛/睡眠/漫游/静音/设置/关闭均正常；无 3D 选项 |
| 音效与静音 | 通过：点击/双击振荡器启动；静音后点击无气泡无新启动；播放中静音 `stops` 3→4 立即停止且无新启动；取消静音正常 |
| 拖动结束/快速操作 | 通过：拖动中断动作后回 idle；paw 中双击抢占 jump；14 连击 + 4 连拖后 idle；无卡死 |
| AI 面板避让/窗口缩放 | 通过：注入 `.ai-panel` 自动推离并提示；1080×700 clamp 后 (402,508)，恢复窗口正常 |
| 页面隐藏与恢复 | 通过：真实标签页切换 3 轮；隐藏 activeRafs 2→0、rAF 增量 0、Pet2D running=false；恢复回 2 且 max=2 不累积 |
| 路由/登录恢复 | 通过：睡眠+设置弹窗打开时 SPA 登出，宿主隐藏且菜单/弹窗关闭；重新登录后 idle/ready、位置保持 |
| 本地测试角色切换 | 通过：开发模式列出 本地·咕嘎/本地·Trump/本地·Usagi；切换 Usagi 成功（Canvas 13,449 非零像素）并切回小猫 |
| 旧设置兼容 | 通过：`{character:'capybara',enabled:true,roam:false,muted:true}` 迁移为 `cat` 且保留启用/关漫游/静音，菜单/界面无 3D 项 |
| 原创素材规范校验 | 通过：示例 manifest 解析 11 Clip/352×352/right/click→paw/jump fallback idle/walk 8 帧/run row1；非法 alias、非法 fallback 被拒绝 |
| Pet2D 独立测试台 | 通过：默认 cat ready/idle；本地按钮咕嘎/Trump/Usagi；Usagi 加载 10 Clips/59 帧；0 error |

## 7. 构建结果

- `node scripts/check-ui-tokens.mjs`：通过
- `vue-tsc --noEmit`：通过（0 error）
- `pnpm build`：通过（最终 `✓ built in 14.24s`）
- 删除旧引擎/重复素材/原型后生产构建正常，仅输出 10 张 `frontend/src/pet2d/assets/cat` WebP。

## 8. 生产构建隔离检查

- `dist/`：无 `.glb`、无 `pet2d-lab.html`、无 `Pet2D Lab`/`pet2d-lab`；
- 无 `usagi`/`guga`/`trump`、无 `pet2d-local` 加载分支；
- 无 `three.module`/`THREE`/`GLTFLoader`/three chunk/`pet-capybara`/`水豚`/`小熊`；
- 无 `pet2dEngine`/`petBear2DEngine`/`bear-2d` 历史代码/素材；
- `dist` 仅包含 10 张正式占位 `cat` WebP 与 2D 引擎/业务代码。

## 9. Git 工作区保护情况

- 未执行 `git reset / checkout / stash`；未提交、未推送；未联系作者；未修改 Go 后端与 SQLite。
- 已有未提交修改保护：`.gitignore`、`CHANGELOG.md`、`docs/*` 其他内容、`AiChat.vue`、`useAIChat.ts`、`ai-chat.css`、`scales.css`、`MAI.vue`、`AiApprovalBar.vue`、`usePetUi.ts`、`petSound.ts`、`pet2d-lab.html`、`pet2d/**`、`vite.config.ts`、`package.json`/`pnpm-lock.yaml`、`assets.d.ts` 等均保留；`docs/12-pet-design.md` 按本阶段要求重写（覆盖其历史 3D 未提交内容）。
- 本阶段主动删除：旧引擎 2 个（untracked）、`bear-2d`/`cat-2d` 目录（untracked）、`frontend/prototype/pet.html`（tracked，现为 D）。
- 本地第三方素材 `frontend/.local/sprite-pet-pets/`（`usagi`、`guga`、`trump` 等）仍被 `.gitignore` 忽略，`git status` 不含 `.local`。
- 测试用 Vite/Chrome 已清理，原有 4000/8001 服务保留未动。

## 10. 遗留问题和第六阶段建议

1. **专属角色素材（已后续完成）**：原银灰白虎斑猫方案已作废；已收到用户参考图（Q 版三花小猫）、确认设计方案，并生成首版 `assets/calico-cat/` 11 动作图集；后续已将默认角色切换为 `calico-cat` 并移除 `assets/cat` 技术占位，文档/脚本/审核预览已整理到 `docs/`、`scripts/pet2d/`、`.local/calico-cat-review/`；本地 `.local` 仍保留第三方测试素材，正式发布前必须清理发布环境中的第三方素材与审核预览。
2. **占位动作映射**：`puff→idle`、`pounce→jump`、`thrown→jump`、`think→look`、`touch→paw` 仍为占位别名；新素材应补齐真实动作（规范已要求 `drag` 独立 Clip，建议后续增加真实 `thrown/puff/click` 等）。
3. **历史文本残留**：`capybara` 字符串在构建中保留 1 处（仅旧设置迁移白名单，无 3D 代码/资源）；历史报告 `STAGE4_REPORT.md`/`TEST_REPORT.md`、`docs/README.md` 历史版本日志与 `CHANGELOG.md` 仍含历史 3D/旧文件记录（后者为已有未提交修改，未改动）；`node_modules/.pnpm` 可能残留未链接的 three 缓存，可 `pnpm prune` 清理。
4. **测试自动化**：65 项回归目前为浏览器 CDP 脚本（不在仓库内）；建议第六阶段引入 Vitest/CI 固化 manifest 校验、行为优先级与回归测试。
5. **体验可选项**：睡眠阈值 28s、漫游速度/频率目前为常量（`Pet2D` 独立配置已有部分参数）；菜单唤醒音效/角色音效仍统一为合成猫叫；如需用户可配置可在后续设置中扩展。
6. **第六阶段建议**：用户审核首版 `calico-cat` 动作预览（`.local/calico-cat-review/previews/`）→ 按反馈微调（如需）→ 确认后将 `defaultCharacter` 切换为 `calico-cat`、淘汰 `assets/cat` 占位并跑完整回归/构建/隔离检查 → 清理 `.local` 第三方测试素材/概念稿与旧占位记录 → 再评估 AI 自主思考接入。

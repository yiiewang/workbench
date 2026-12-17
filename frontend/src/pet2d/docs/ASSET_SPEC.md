# Workbench 专属 2D 桌宠角色素材规范（参考图：三花小猫）

> 状态：**参考图已确认（用户 2026-12-16 提供的 Q 版三花小猫截图）；角色设计方案与首版 11 动作图集已获用户确认；`calico-cat` 已切换为默认角色，旧 `cat` 技术占位已移除**。  
> 重要变更：此前“原创银灰白虎斑猫”方案**已作废**。当前角色唯一外观依据为用户提供的参考截图中的 **Q 版三花小猫（calico kitten）**；角色外观、颜色、比例、斑纹、线条与画风、动作设计全部以该参考图及经用户确认的《角色设计方案》（`CHARACTER_DESIGN.md`）为准，不得擅自改变。  
> 当前正式默认角色：`frontend/src/pet2d/assets/calico-cat/`（11 动作 / 144 帧 / 352×352 透明 WebP / 约 2.30 MB）；生成脚本 `frontend/scripts/pet2d/gen-calico-cat-2d.py`；审核预览在 `frontend/.local/calico-cat-review/`（gitignore）。
>
> 适用对象：WorkBuddy / 美术制作方与 Workbench 前端接入人员；引擎实现见 `frontend/src/pet2d/core/`，正式接入见 `frontend/src/components/pet/PetLayer.vue`。  
> 关联文档：`docs/12-pet-design.md`、`frontend/src/pet2d/docs/CHARACTER_DESIGN.md`、`frontend/src/pet2d/docs/README.md`、`frontend/src/pet2d/docs/THIRD_PARTY_NOTICES.md`、`frontend/src/assets/pet/CREDITS.md`。

## 1. 唯一外观依据与红线

1. **参考图片是唯一角色外观依据**：当前参考图为用户提供的 Q 版三花小猫（`Bond with Your Sprites` 截图中的 calico kitten）；角色外形、轮廓、头身/身体比例、颜色与配色、斑纹方向、五官/表情、线条粗细、光影与整体画风，均以该参考图及经用户确认的《角色设计方案》（`CHARACTER_DESIGN.md`）为准；参考图未明确的细节（如背面斑纹、尾尖颜色）不得由制作方擅自定稿。
2. **保持原有特征**：
   - 不擅自改变角色物种/形态、不写实化/拟人化/兽化，也不改成其他角色或其他配色猫；参考图中的角色就是 Q 版三花小猫，必须保持该外观特征；
   - 不擅自改变画风（参考图为 2D 扁平卡通贴纸风、粗圆角深棕描边、极简软阴影，不改成写实/厚涂/其他画风）；
   - 不擅自改变主色/辅色/色相饱和度、关键图案、比例、服装、配饰、标志性细节；
   - 不擅自添加参考图中不存在的耳朵、尾巴、肢体、文字、道具或背景元素。
3. **需要补充设计时先出方案并审核**：参考图未提供标准正/侧/背三视图及完整色卡/背面细节；已按流程输出《角色设计方案》与概念图草案（`CHARACTER_DESIGN.md` + gitignored `.local/calico-cat-review/` 两张概念稿），并经用户 2026-12-16 确认；首版动作图集已按确认方案生成（未擅自变更外观/配色/斑纹）。后续任何外观或动作修订仍需用户确认。
4. **参考图权利**：用户提供的参考图片视为用户授权用于 Workbench 桌宠素材制作；正式发布前由项目方确认素材为原创重绘/用户自有权利或已获合法授权；不得直接嵌入第三方未授权素材或描摹受保护作品。

## 2. 制作流程（先设计审核，再动作图集）

1. **参考图交接**：已完成（2026-12-16 用户提供 Q 版三花小猫参考截图）；如需补充背面/侧视/色卡，可在审核意见中一并提供。
2. **角色特征拆解表（制作方输出）**：列出轮廓/比例、主色与色值、五官与表情、服装/配饰、材质/画风/线宽、禁止偏离项、需补充确认项。
3. **基础姿态图（制作方输出，必须先审核）**：
   - 正面（Front）
   - 侧面（Side，至少 90°；如角色有方向不对称需说明）
   - 背面（Back）
   - 基础站姿/待机姿态（Base Pose / Idle 首帧）
   - 视角/比例/基线一致，均以参考图为唯一依据。
   - 输出《角色设计方案 + 基础姿态图》交用户审核角色还原度；通过后再进入动作制作。
4. **动作图集制作**：先制作 P0 核心动作（Idle、Walk、Run、Sleep、Look、Jump、Paw 等），内部自检造型/比例/颜色/细节一致；再补齐 P1 动作适配现有引擎全部菜单/自主行为状态。
5. **技术打包**：按本规范输出 `manifest.json` + 多 Sheet/单 Sheet 图集 + 验收报告（帧数/时长/网格/别名/fallback/安全边距检查）。
6. **用户审核**：审核角色还原度、动作一致性、技术规格；通过后由 Workbench 接入并替换默认角色（见 §8）。

## 2.5 当前参考角色特征锁定（Q 版三花小猫）

> 详细拆解、近似色值、概念图与待确认问题见 `frontend/src/pet2d/docs/CHARACTER_DESIGN.md`；以下为制作必须保持的核心特征。

| 项目 | 参考图锁定特征 |
|---|---|
| 角色与比例 | 超 Q 三花小猫（calico kitten）；大头圆脸约占整体高度 50%–55%，短粗小短腿，圆滚滚紧凑身体；全动作/全视角保持同一比例与体量 |
| 白色基础 | 脸中央/口鼻、胸腹、四肢/脚爪、身体大面积纯白（略暖白） |
| 黑色斑块 | 正面观众左侧（角色右耳/右额头侧）深炭黑斑，延伸到同侧上背；暖调深炭黑，非纯蓝黑 |
| 橙色斑块 | 正面观众右侧（角色左耳/左额头侧）暖橙金斑，身体侧面有橙金斑块；与深色环纹尾巴呼应 |
| 眼睛 | 大而圆、深色近黑亮面 + 白色高光点；睡眠时闭眼弧线 |
| 口鼻 | 小粉鼻、小嘴；默认闭嘴微笑，不默认张口吐舌（个别动作是否微张嘴待用户确认） |
| 胡须/配饰 | 默认不画长胡须/脸颊线；无服装、无项圈、无饰品，不添加参考图没有的配件 |
| 尾巴 | 短粗向上卷尾，橙金与深色相间环纹（约 3 段；环数与尾尖颜色待确认） |
| 描边/画风 | 粗圆角深棕描边，2D 扁平卡通赛璐璐软阴影，贴纸感 Q 版；不写实、不厚涂 |
| 非本体元素 | 参考截图中的标题/深色菜单 UI/渐变背景/樱花瓣/星星/逗猫棒/Zzz 字母默认**不进入 Sprite**（Zzz/道具特效如需另做前景层） |
| 待用户确认 | 名称/id（暂定 `calico-cat` / 三花小猫）、背面斑纹延续、尾巴环纹/尾尖、眼睛颜色、胡须/脸颊线、表情口径、菜单动作映射 |

## 3. 美术还原与一致性规范

- **造型/比例一致**：同一角色全部动作及视角保持与参考图一致的体型、头身比、肢体/结构比例（如角色为非人形/无腿/漂浮类，按设计确认的结构与运动方式绘制，不套用其他物种模板）；不得某个动作突然变大/变小（除动作本身的主动伸缩/挤压）。
- **颜色/细节一致**：主/辅色色值、明暗关系、关键图案与配饰数量/位置/方向保持一致；不得某帧变色、漏画配饰、改变纹样。
- **画风一致**：线条粗细、笔触/质感到渲染方式、光影方向统一；不要混搭写实与扁平、或改变上色风格。
- **特征锁定清单**：在设计方案中列出“不可偏离特征”（N 项）与“允许随动作变化的部位”（如眨眼、嘴部开合、手臂摆动、尾巴/披风轻摆等），验收逐项对照。
- **动作过渡**：同一动作内姿态连续；循环动作首尾无缝；动作之间的状态切换（如从 idle 到 walk、一次性动作结束回 idle）不出现比例跳变、颜色跳变或角色中心/落地基准漂移。
- **背景**：全透明背景 RGBA；不画背景、地面投影、文字、水印、边框；地面接触阴影由 Workbench 外层 `.pet-shadow` 负责。

## 4. 图集与文件技术规格

> 技术数值以现有 `SpriteLoader` / `AnimationPlayer` / `SpriteRenderer` 为准；角色外观与角色内部比例以参考图/设计方案为准。

### 4.1 帧画布与对齐

- **统一 `frameSize`**：同一角色所有 Clip 共用 manifest 顶层 `frameSize`；推荐 `[352, 352]`（正式桌宠 176 CSS px、DPR 上限 2 时 1:1 像素映射），也可按设计评估使用其他正方尺寸，但必须全动作统一、一次定义。
- **透明安全边距**：左右 ≥ **8%**、顶部 ≥ **6%**、底部 ≥ **6%**（引擎有视线平移 ±1.2%、倾斜 ±3.2°、按压 1.035/0.955 缩放，安全边距防止裁切）；角色主体水平中心位于帧宽 **50% ± 1%**。
- **基准线/锚点**：默认按引擎旋转/倾斜锚点 **帧高 94%** 对齐脚底/落地接触线（±1%）；若角色为悬浮类、无脚、坐姿/盘绕类等，先在《角色设计方案》中确认统一锚点，并保证全动作使用同一锚点。`jump` 允许主体在帧内上下移动但起跳前/落地后回基准；`sleep`/`drag` 等保持中心与设计确认的锚点一致。
- **显示体量**：以 176 CSS px 正式尺寸下清晰可辨为准；主体在普通站姿下建议占帧高 70%–82%（非人形/宽体型按设计确认）；全动作保持与参考图一致的视觉体量。
- **无帧内漂移**：同一动作中静止部位逐帧抖动 ≤1px；线宽/斑纹/配饰不能逐帧闪烁或位移。

### 4.2 技术能力要求

- **格式与目录**：WebP（RGBA，推荐）或 PNG；放在 `frontend/src/pet2d/assets/<character-id>/`；`manifest.json` 与图集同目录；文件名为小写 kebab-case。单 Sheet 建议 ≤500 KB，全角色建议 ≤3 MB。
- **可变帧数**：每个 Clip 独立 `frames`；支持 1 帧到多帧。
- **非均匀帧时长**：每个 Clip 提供 `durations`（长度=`frames` 的正数毫秒数组，优先）或 `fps`（正数）；可用 `speed` 设置倍率。
- **多 Sheet（多文件）**：每个 Clip 的 `file` 可指向不同 Sheet；推荐按动作或动作组拆分；图集尺寸严格等于 `cols × frameWidth` × `rows × frameHeight`（加载器强校验）。
- **单 Sheet 多行（`row`）**：多个 Clip 引用同一 `file` 时必须声明一致的 `cols`/`rows` 且与图片尺寸匹配；`row` 指定起始行；为保证不越行/不重叠，要求 `frames ≤ cols` 且 `row × cols + frames ≤ cols × rows`。
- **循环/一次性**：`loop: true/false` 显式声明。循环动作首尾无缝；一次性动作（如 `jump`/`paw`/`stretch`）结束回到与 `fallback` 衔接的姿态；`fallback` 必须是已存在 Clip（加载校验）。
- **朝向**：`defaultFacing: "left" | "right"`；按参考图/设计方案选择角色最自然的主朝向；所有 Clip 均以该朝向绘制；另一侧由引擎整帧水平镜像 + 视线倾斜表现，不强制制作左右两套（若角色有非对称文字/道具需在设计方案中说明镜像表现）。不因镜像产生文字反字或关键特征错误。
- **别名（aliases）**：语义行为 → 现有 Clip key；目标必须存在；用于将 `click/touch/think/pounce/puff/thrown/crouch` 等映射到实际动作（示例 `click→paw`、`touch→paw`、`think→look`、`pounce→jump`、`puff→idle`、`thrown→jump`、`crouch→sleep`）；若制作了独立动作 Clip 可直接改指向，不必写死。
- **素材与引擎解耦**：引擎不得出现角色名/外观硬编码；新增角色只需新增 `assets/<id>/manifest.json` + 图集并在 `config/manifest.json` 登记即可运行。

## 5. 动作清单与验收标准

> 用户指定优先动作：**Idle、Walk、Run、Sleep、Look、Jump、Paw 等**；下表 P0 为核心必做，P1 为适配现有正式 `PetLayer` 菜单/自主行为/拖动交互的补充动作（若用户确认精简交互，需在接入前明确别名/移除约定；正式完整接入推荐补齐全部 11 项）。动作具体造型、运动方式与节奏必须服从角色参考图与设计方案（非人形/无腿角色按其可行运动方式设计），不得套用其他角色模板。

| Clip | 优先级 | loop | 建议帧数/时长 | 内容与验收要点 |
|---|---|---|---|---|
| `idle` | P0 | true | 24–36 帧 / 4–5s，含呼吸/眨眼/轻微动作停帧 | 待机自然循环；首尾无缝；锚点/中心稳定；造型与参考图一致 |
| `walk` | P0 | true | 12–16（或单行 8）帧 / 1.0–1.4s | 原地行走/移动循环（位置由 PetLayer 控制）；角色运动方式符合设定；循环无缝 |
| `run` | P0 | true | 8–12（或单行 8）帧 / 0.6–1.0s | 原地奔跑/加速运动；与 walk 区分明显；不裁切 |
| `sleep` | P0 | true | 10–16 帧 / 2.5–4s，慢呼吸非均匀时长 | 睡眠/休息姿态；安静呼吸或轻微抽动；循环无缝；锚点贴合设计 |
| `look` | P0 | true | 10–14 帧 / 2–2.5s | 张望/观察（可配合引擎 lookX/lookY 倾斜）；身体不大幅位移；循环平稳 |
| `jump` | P0 | false | 12–16 帧 / 1.0–1.4s | 蓄力→离地→顶点→下落→落地缓冲回正；起跳前/后回基准；`fallback: "idle"`；顶点不裁切 |
| `paw` | P0 | false | 8–12 帧 / 0.7–1.0s | 互动/抬手/点击反馈动作（按角色设定可表现为爪/手/其他肢体或表情反馈）；清晰可辨；`fallback: "idle"` |
| `sit` | P1 | true | 10–14 帧 / 2–2.6s | 坐/休息停留姿态；自然循环；与站姿体量一致 |
| `groom` | P1 | true | 14–20 帧 / 2.4–3.0s | 整理/清洁/自我打理类循环动作（按角色设定表现）；首尾无缝 |
| `stretch` | P1 | false | 12–16 帧 / 2.0–2.4s | 伸展/放松动作后回正；不超安全边距；`fallback: "idle"` |
| `drag` | P1 | true | 4–8 帧 / 0.8–1.2s | 被拖动/被拎起/悬空状态循环（按角色设定表现，如摇晃/无力/漂浮）；`loop: true` 避免拖动停帧 |

**参考图菜单动作映射提案**（详见 `CHARACTER_DESIGN.md` §4.3，待用户确认；不复制参考 UI）：`Poke`/`Stroke_Head`/`Scratch_Chin`→`paw`，`Run`/`Run!`→`run`/`walk`，`Cheer`→`jump`/`paw`，`Daydream`→`sit`/`look`，`Feed`→`groom`（或后续新增 `eat`），`Go_To_Sleep`→`sleep`，`Play`→`pounce`→`jump`/`paw`，`Smile`→`idle`/`look` 表情变体。

**别名与 fallback 验收**：
- `aliases` 目标必须存在；`fallback` 目标必须存在；加载器拒绝非法引用；
- 缺失行为按 `direct → aliases → idle → 首个 Clip` 回退；
- 正式 `PetLayer` 状态映射：`pounce→jump`、`puff→idle`、`think→look`、`touch→paw`；若新素材增加独立 Clip，可将相应行为改为直接 Clip 或更新别名；`drag`/`thrown` 建议有独立动作或明确 fallback 方案。

**动作验收细则**：
1. 角色特征锁定清单逐项对照参考图/设计方案，还原度经用户确认。
2. 每个动作抽查首/中/末帧：造型、比例、颜色、配饰、线宽、画风一致；无突然变体。
3. 循环动作至少播放 2 个周期无跳变/漂移；一次性动作完整播放并按 `fallback` 回退；边界不裁切。
4. 帧数/`durations`/`fps`/图集网格与 manifest 对应，加载校验通过。
5. 在 `pet2d-lab.html` 与正式 `PetLayer` 回归中测试动作切换、悬停/点击/双击/拖动/抛掷/睡眠/自主漫游/窗口缩放/隐藏恢复，无控制台错误与状态混乱。

## 6. Manifest 规范与示例

### 6.1 字段表

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `version` | number | 是 | 当前为 `1` |
| `id` | string | 是 | 角色 id，建议与 `assets/<id>/` 目录一致（示例用 `custom-pet` 占位，正式名称待设计方案确认） |
| `displayName` | string | 是 | 显示名（待角色名称确定后填写） |
| `description` / `source` / `license` | string | 否 | 角色说明/素材来源/授权（依据用户参考图制作后填写真实信息） |
| `frameSize` | number 或 `[w,h]` | 是 | 单帧像素尺寸；推荐 `[352,352]`，全角色统一 |
| `defaultFacing` | `"left"`/`"right"` | 否（默认 `left`） | 图集默认朝向（按角色设计确定） |
| `aliases` | `Record<string, clipKey>` | 否 | 语义别名；目标必须存在 |
| `clips` | `Record<string, Clip>` | 是 | 动作 Clip 定义 |
| `totalBytes` | number | 否 | 素材总体积元信息 |

**Clip 字段**：`file`、`frames`、`cols`、`rows`、`durations` 或 `fps`、`loop`；可选 `speed`、`row`、`fallback`、`bytes/width/height/duration`。校验规则：`frames ≥ 1`、`cols/rows ≥ 1`、`cols×rows ≥ frames`、`durations.length === frames` 且每项 >0、`row` 在 `0..rows-1`、`fallback`/`aliases` 目标存在、图片尺寸等于 `cols×frameWidth` × `rows×frameHeight`。

### 6.2 Manifest 示例（三花小猫技术格式样例，id/名称暂定）

> 角色代号暂定 `calico-cat` / 显示名暂定“三花小猫”，以用户审核确认为准；本示例用于验证与现有 Sprite Sheet 引擎的格式兼容性，具体动作帧数/图集内容在角色设计方案审核通过后制作。`locomotion.webp` 演示同 Sheet 多行动作（walk 第 0 行、run 第 1 行，8 列 × 2 行，每行 8 帧），其余演示多 Sheet 与非均匀帧时长。

```json
{
  "version": 1,
  "id": "calico-cat",
  "displayName": "三花小猫（暂定）",
  "description": "基于用户提供的 Q 版三花小猫参考图制作的专属 2D 桌宠素材（技术格式示例，角色名称/具体动作帧数待设计方案审核确认）",
  "source": "frontend/src/pet2d/assets/calico-cat（依据用户参考图制作）",
  "license": "Workbench Original Asset（依据用户参考图制作，发布前确认素材权利）",
  "frameSize": [
    352,
    352
  ],
  "defaultFacing": "right",
  "aliases": {
    "click": "paw",
    "touch": "paw",
    "think": "look",
    "pounce": "jump",
    "puff": "idle",
    "thrown": "jump",
    "crouch": "sleep"
  },
  "clips": {
    "idle": {
      "file": "idle.webp",
      "frames": 30,
      "cols": 8,
      "rows": 4,
      "durations": [
        220,
        180,
        160,
        160,
        180,
        200,
        260,
        320,
        320,
        300,
        220,
        180,
        160,
        160,
        160,
        180,
        200,
        240,
        260,
        280,
        280,
        240,
        200,
        180,
        160,
        160,
        180,
        200,
        240,
        300
      ],
      "loop": true,
      "bytes": 180000
    },
    "walk": {
      "file": "locomotion.webp",
      "frames": 8,
      "cols": 8,
      "rows": 2,
      "row": 0,
      "fps": 12,
      "loop": true,
      "bytes": 120000
    },
    "run": {
      "file": "locomotion.webp",
      "frames": 8,
      "cols": 8,
      "rows": 2,
      "row": 1,
      "fps": 14,
      "loop": true,
      "bytes": 120000
    },
    "sleep": {
      "file": "sleep.webp",
      "frames": 12,
      "cols": 4,
      "rows": 3,
      "durations": [
        240,
        220,
        210,
        210,
        220,
        240,
        300,
        340,
        360,
        340,
        300,
        260
      ],
      "loop": true,
      "bytes": 90000
    },
    "look": {
      "file": "look.webp",
      "frames": 12,
      "cols": 4,
      "rows": 3,
      "durations": [
        200,
        180,
        180,
        200,
        220,
        260,
        260,
        220,
        200,
        180,
        200,
        240
      ],
      "loop": true,
      "bytes": 85000
    },
    "sit": {
      "file": "sit.webp",
      "frames": 12,
      "cols": 4,
      "rows": 3,
      "durations": [
        220,
        200,
        200,
        220,
        240,
        260,
        280,
        260,
        240,
        220,
        200,
        200
      ],
      "loop": true,
      "bytes": 85000
    },
    "jump": {
      "file": "jump.webp",
      "frames": 14,
      "cols": 4,
      "rows": 4,
      "durations": [
        80,
        90,
        100,
        110,
        130,
        150,
        170,
        190,
        170,
        140,
        110,
        90,
        80,
        80
      ],
      "loop": false,
      "fallback": "idle",
      "bytes": 100000
    },
    "paw": {
      "file": "paw.webp",
      "frames": 10,
      "cols": 4,
      "rows": 3,
      "durations": [
        70,
        80,
        90,
        100,
        110,
        110,
        100,
        90,
        80,
        70
      ],
      "loop": false,
      "fallback": "idle",
      "bytes": 70000
    },
    "groom": {
      "file": "groom.webp",
      "frames": 16,
      "cols": 4,
      "rows": 4,
      "durations": [
        160,
        160,
        180,
        180,
        200,
        200,
        220,
        220,
        220,
        200,
        200,
        180,
        180,
        160,
        160,
        180
      ],
      "loop": true,
      "bytes": 110000
    },
    "stretch": {
      "file": "stretch.webp",
      "frames": 14,
      "cols": 4,
      "rows": 4,
      "durations": [
        130,
        140,
        150,
        170,
        190,
        210,
        230,
        230,
        210,
        190,
        170,
        150,
        140,
        150
      ],
      "loop": false,
      "fallback": "idle",
      "bytes": 100000
    },
    "drag": {
      "file": "drag.webp",
      "frames": 6,
      "cols": 3,
      "rows": 2,
      "fps": 8,
      "loop": true,
      "bytes": 60000
    }
  },
  "totalBytes": 1200000
}
```

## 7. 审核与接入流程（替代旧“替换流程”）

1. 参考图已由用户提供（Q 版三花小猫）；《角色设计方案》`CHARACTER_DESIGN.md` 与概念图已经用户审核确认（2026-12-16）；首版 11 动作图集与 manifest 已按规范生成于 `frontend/src/pet2d/assets/calico-cat/`，并完成测试台/正式接入验证；已切换为默认角色并移除旧 `cat` 占位。
2. 设计审核通过后，按 §5 制作 P0 动作（Idle/Walk/Run/Sleep/Look/Jump/Paw）及经确认的 P1 动作，按 §4/§6 打包 `manifest.json` + Sheet。
3. 将素材放入 `frontend/src/pet2d/assets/calico-cat/`（暂定 id，以用户确认为准），在 `frontend/src/pet2d/config/manifest.json` 的 `characters` 登记；先通过 `pet2d-lab.html` 做技术/动作验收（加载、动作、循环、别名、fallback、透明边距、朝向）。
4. 提交《角色设计方案 + 姿态图 + 动作图集 + 验收结果》给用户审核角色还原度、动作一致性和技术规格。
5. 已完成默认角色切换（`calico-cat`）、旧 `cat` 技术占位移除与 `README.md` / `docs/12-pet-design.md` / `CREDITS.md` 更新；正式发布前必须确认角色素材原创/授权记录，并确保所有第三方本地测试素材与审核预览不进入发布环境、生产 `dist/` 不包含第三方素材与测试页。

> 说明：`calico-cat`（三花小猫）为当前唯一正式默认角色；旧 `cat` 技术占位已从仓库与生产构建移除。

## 8. 授权与第三方素材边界

- 专属角色素材应基于用户提供的参考图片重新设计制作，保留参考图特征，不擅自改变外观/颜色/比例/风格。
- Sprite Pet 等第三方本地测试素材（`frontend/.local/sprite-pet-pets/`：usagi、guga、trump 等）仅限本地非公开开发验证，不提交、不推送、不部署、不打包、不分发、不商用；正式发布前必须替换为专属原创角色素材并清理。
- 代码思路的 MIT 许可与素材边界详见 `THIRD_PARTY_NOTICES.md`；素材来源与限制记录见 `frontend/src/assets/pet/CREDITS.md`；不再联系第三方素材作者。

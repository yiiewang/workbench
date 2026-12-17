# Workbench Pet assets credits

## 当前正式素材（唯一默认角色）

| 文件 | 来源 | 授权 | 说明 |
|---|---|---|---|
| `frontend/src/pet2d/assets/calico-cat/*.webp` + `manifest.json` | 由 Workbench 依据用户 2026-12-16 提供的参考图（`Bond with Your Sprites` 截图中的 Q 版三花小猫），使用内部原创绘制脚本 `frontend/scripts/pet2d/gen-calico-cat-2d.py` 生成（无第三方素材/无图像拼贴） | Workbench 自有原创角色素材；依据用户提供/授权参考图制作（正式发布前由项目方确认权利）；不得复制参考截图中的 UI/背景/道具/特效 | 三花小猫专属 2D 角色（当前正式默认 `calico-cat`）：11 Clip（idle/walk/run/sleep/look/sit/jump/paw/groom/stretch/drag）/ 144 帧 / 352×352 透明 WebP（约 2.30 MB） |

## 本地第三方测试素材（不在仓库/构建中，不属于生产资产）

| 素材 | 来源 / 授权 | 使用限制 |
|---|---|---|
| `usagi`、`guga`、`trump`（位于被 `.gitignore` 忽略的 `frontend/.local/sprite-pet-pets/`） | Sprite Pet 第三方宠物包（非 MIT；部分涉及第三方形象/公众人物） | 仅限本地非公开开发验证；不提交 Git、不推送、不部署、不打包、不分发、不商用；由 dev-only Vite 中间件提供；正式发布前必须移除/替换；不联系作者、不跟进邮件 |

## 角色参考图与审核材料（本地忽略目录）

- 用户于 2026-12-16 提供参考截图（`Bond with Your Sprites` 界面中的 Q 版三花小猫），作为 Workbench 专属 2D 桌宠角色外观依据；截图内第三方 UI/菜单/背景/特效/道具不复制进项目素材。
- 角色设计方案见 `frontend/src/pet2d/docs/CHARACTER_DESIGN.md`；概念稿与动作预览在 `frontend/.local/calico-cat-review/`（gitignore，仅审核用，不进入仓库/构建）：`turnaround-draft.png`、`base-poses-draft.png`、`previews/overview.png`、`previews/<action>.gif`。
- 正式发布前需确认角色素材原创/授权；本地审核预览与第三方测试素材不得随发布环境分发。

## 已清理的历史素材与代码

- `frontend/src/pet2d/assets/cat/`（旧 `cat-2d` 技术占位，由腾讯混元 3D 3.1 派生并离线渲染为 2D 序列帧；曾按腾讯混元服务条款生成）：默认角色切换为 `calico-cat` 后已移除，不再存在于仓库与生产构建。
- `frontend/src/assets/pet/cat-2d/`、`frontend/src/assets/pet/bear-2d/`（历史重复/演示 2D 素材，来源分别为旧占位与用户示例海报 Midea Family / Whitton）、旧 2D 引擎 `pet2dEngine.ts`/`petBear2DEngine.ts` 已删除。
- 3D 桌宠资产与引擎（`petEngine.ts`、`pet-capybara.glb`、`pet-cat.glb`、`three`/`@types/three` 依赖）已于第四阶段退役删除；历史 3D 原型 `frontend/prototype/pet.html` 已于第五阶段删除。
- 独立工作室目录 `pet-studio/` 已清理；Workbench 仅保留最终 2D 成品素材与运行代码。

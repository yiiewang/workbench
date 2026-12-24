# Workbench Pet assets credits

## 当前生产内置角色（guga / trump / usagi）

| 文件 | 来源 | 授权/说明 |
|---|---|---|
| `frontend/src/pet2d/assets/guga/` | 用户提供的 8×9 宠物包（原 `frontend/.local/sprite-pet-pets/guga/`），2026-12-24 按用户要求迁入生产内置素材 | 咕嘎（圆润 Q 版企鹅连帽女孩）2D 桌宠；10 Clip + aliases，1536×1872 图集（192×208/帧） |
| `frontend/src/pet2d/assets/trump/` | 用户提供的 8×9 宠物包（原 `frontend/.local/sprite-pet-pets/trump/`），2026-12-24 按用户要求迁入生产内置素材 | Trump 2D 桌宠；10 Clip + aliases，1536×1872 图集（192×208/帧） |
| `frontend/src/pet2d/assets/usagi/` | 用户提供的 8×9 宠物包（原 `frontend/.local/sprite-pet-pets/usagi/`），2026-12-24 按用户要求迁入生产内置素材 | Usagi（奶油色长耳兔）2D 桌宠；10 Clip + aliases，1536×1872 图集（192×208/帧） |

> 说明：`guga`、`trump`、`usagi` 原为第三方本地测试素材；用户明确要求将生产模式桌宠切换为这三个角色后迁入仓库作为生产内置素材。正式对外分发前请再次确认相关素材授权合规性。

## 已删除的历史角色

- `frontend/src/pet2d/assets/calico-cat/`（三花小猫）与生成脚本 `frontend/scripts/pet2d/gen-calico-cat-2d.py` 已按用户要求删除，不再属于生产角色；旧设置中的 `calico-cat` 会自动回退默认角色 `guga`。
- `frontend/src/pet2d/assets/cat/`（旧 `cat-2d` 技术占位）、`frontend/src/assets/pet/cat-2d/`、`frontend/src/assets/pet/bear-2d/`、旧 2D 引擎及 3D 桌宠资产/引擎已在此前阶段清理。

## 本地审核材料（gitignore，不在生产构建中）

- `frontend/.local/calico-cat-review/` 为三花小猫审核预览遗留目录（已被 `.gitignore` 排除），不属于生产素材。
- 本地临时素材目录 `frontend/.local/sprite-pet-pets/` 仍保留供开发调试使用；生产构建从 `frontend/src/pet2d/assets/` 读取内置角色，不依赖 `.local`。

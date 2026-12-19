# Living Pet 桌宠测试（Stage 9.2A）

本目录是阶段 9.2A 迁移的桌宠回归测试基础设施。**仅包含测试资产与测试运行脚本，不包含任何业务实现**；测试输入均来自仓库内文件（Vite 启动真实前端、Chrome 无头浏览器执行测试），不依赖仓库外未声明的脚本或数据文件。

## 目录结构

```text
frontend/tests/pet/
├── README.md
├── run_pet_tests.py                  # 统一测试入口（启动/清理 Vite + 无头 Chrome）
├── legacy/
│   ├── stage7_1/                     # 阶段 7.1 Runtime 基础
│   │   ├── pet7_runtime_test.js
│   │   ├── run_pet7_runtime_test.py
│   │   └── test_pet7_runtime_ui.py
│   ├── stage7_2/                     # 阶段 7.2 Activity/Business 感知
│   │   ├── pet7_2_core_test.js
│   │   ├── run_pet7_2_core_test.py
│   │   └── test_pet7_2_ui.py
│   ├── stage7_3/                     # 阶段 7.3 Behavior 建议协调
│   │   ├── pet7_3_core_test.js
│   │   ├── run_pet7_3_core_test.py
│   │   └── test_pet7_3_ui.py
│   ├── stage8_2/                     # 阶段 8.2 UIWorldObserver / 只读世界几何
│   │   ├── pet8_2_core_test.js
│   │   ├── run_pet8_2_core_test.py
│   │   └── test_pet8_2_ui.py
│   └── stage8_2_r1/                  # 阶段 8.2-R1 关闭桌宠门控与资源清理
│       ├── pet8_2_r1_core_test.js
│       ├── run_pet8_2_r1_core_test.py
│       └── test_pet8_2_r1_ui.py
├── stage10_2/                    # 阶段 10.2 感知开关控制面 UI
│   └── test_stage10_2_controls_ui.py
├── stage10_3/                    # 阶段 10.3 自然行为核心契约
│   └── test_stage10_3_natural_behavior_core.py
├── stage10_4/                    # 阶段 10.4 业务互动核心契约
│   └── test_stage10_4_business_reminders_core.py
├── stage10_5/                    # 阶段 10.5 AI 建议治理核心契约
│   └── test_stage10_5_ai_governance_core.py
└── stage10_6/                    # 阶段 10.6 视觉互动核心契约
    └── test_stage10_6_visual_interaction_core.py
```

## 运行方式

在仓库根目录执行：

```bash
make test-pet
```

等价直接调用：

```bash
python3 frontend/tests/pet/run_pet_tests.py
```

常用选项：

```bash
python3 frontend/tests/pet/run_pet_tests.py --list          # 列出测试与预期断言数
python3 frontend/tests/pet/run_pet_tests.py --only 7.1:core # 只跑指定测试（其余标记 NOT RUN）
python3 frontend/tests/pet/run_pet_tests.py --only 7.1:core,7.2:ui
python3 frontend/tests/pet/run_pet_tests.py --chrome /path/to/chrome
python3 frontend/tests/pet/run_pet_tests.py --timeout 240
```

- 统一入口会自行启动/停止本地 Vite（随机空闲端口）和每个测试独立的无头 Chrome（独立临时 user-data-dir），结束时清理进程和临时目录。
- 既有 `make test`（`go test`）语义不变；`make test-pet` 仅运行本目录测试。
- 测试脚本自身也可直接运行（用于排障）：
  `python3 frontend/tests/pet/legacy/stage7_1/run_pet7_runtime_test.py <chrome-cdp-port> <base-url>`
  （`PET_TEST_RESULT_DIR` 可指定结果输出目录；不指定时写入系统临时目录；JS 输入固定从脚本所在仓库目录读取，不再使用 `/tmp` 下的测试源文件。）

## 外部运行环境（非仓库依赖）

本目录不新增 npm/pnpm/Python 项目依赖，也不自动安装任何工具。运行需要：

| 依赖 | 用途 | 缺失时行为 |
|---|---|---|
| Python 3（当前开发环境 3.11.13） | 执行测试 runner | 无法运行，非零退出 |
| Python 模块 `websockets`（当前环境 16.0） | 测试脚本通过 CDP 连接 Chrome | preflight 报告缺失，全部测试 `UNKNOWN`，退出码非零 |
| Node 与仓库内 `frontend/node_modules/.bin/vite`（开发环境 Node 22.18.0、pnpm 10.32.1） | 启动 Vite 开发服务器 | preflight/启动失败，测试 `UNKNOWN`，退出码非零 |
| Google Chrome / Chromium（开发环境 `/usr/bin/google-chrome` 146） | 无头浏览器 CDP 执行浏览器测试 | preflight 报告缺失，全部测试 `UNKNOWN`，退出码非零；可用 `PET_TEST_CHROME` 或 `--chrome` 指定 |

可用环境变量：`PET_TEST_CHROME`（Chrome 路径）、`PET_TEST_TIMEOUT`（单测试超时，默认 180 秒）、`PET_TEST_RESULT_DIR`（单个脚本结果输出目录，由统一入口自动设置）。

> 若 CI/其他机器缺少上述外部环境，请先按审批流程准备环境，本 runner 不会自动安装。

## 测试状态与退出码

统一入口对每个测试输出明确状态：

| 状态 | 含义 |
|---|---|
| `PASS` | 测试在浏览器环境执行完成，失败断言数为 0，断言总数与迁移基线一致，result JSON 校验通过；UI 测试同时无 console error/JS exception |
| `FAIL` | 测试执行后断言失败、脚本异常/超时、runner 退出码非零、result JSON 缺失/非法，或断言总数与迁移基线不一致 |
| `UNKNOWN` | 外部运行环境缺失或基础设施未就绪（如 `websockets`/Node/Vite/Chrome 缺失、Vite 启动失败、Chrome 启动失败），测试未执行/结果无法判定；**不得视为通过** |
| `NOT RUN` | 未执行（如通过 `--only` 未选中该测试）；汇总中会显示数量 |

退出码：`0` = 所有被选中测试均 `PASS`；非零 = 存在 `FAIL` 或 `UNKNOWN`（缺少环境/基础设施失败通常为 `2`，测试失败为 `1`）。任一测试失败都会使 `make test-pet` 非零失败。

## 迁移清单与基线断言数

| 阶段 | 测试 | 迁移前 `/tmp` 来源 | 现仓库路径 | 预期断言数 |
|---|---|---|---|---:|
| 7.1 | Runtime core | `/tmp/pet7_runtime_test.js`、`/tmp/run_pet7_runtime_test.py` | `legacy/stage7_1/` | 50 |
| 7.1 | Runtime UI | `/tmp/test_pet7_runtime_ui.py` | `legacy/stage7_1/` | 14 |
| 7.2 | Core | `/tmp/pet7_2_core_test.js`、`/tmp/run_pet7_2_core_test.py` | `legacy/stage7_2/` | 83 |
| 7.2 | UI | `/tmp/test_pet7_2_ui.py` | `legacy/stage7_2/` | 29 |
| 7.3 | Core | `/tmp/pet7_3_core_test.js`、`/tmp/run_pet7_3_core_test.py` | `legacy/stage7_3/` | 91 |
| 7.3 | UI | `/tmp/test_pet7_3_ui.py` | `legacy/stage7_3/` | 20 |
| 8.2 | Core | `/tmp/pet8_2_core_test.js`、`/tmp/run_pet8_2_core_test.py` | `legacy/stage8_2/` | 58 |
| 8.2 | UI | `/tmp/test_pet8_2_ui.py` | `legacy/stage8_2/` | 18 |
| 8.2-R1 | Core | `/tmp/pet8_2_r1_core_test.js`、`/tmp/run_pet8_2_r1_core_test.py` | `legacy/stage8_2_r1/` | 84 |
| 8.2-R1 | UI | `/tmp/test_pet8_2_r1_ui.py` | `legacy/stage8_2_r1/` | 23 |
| **合计** | 10 个测试 | 15 个原 `/tmp` 文件 | — | **470** |

阶段 10.2 新增 `10.2:ui`（12 个断言）；阶段 10.3 新增 `10.3:core`（15 个断言）；阶段 10.4 新增 `10.4:core`（11 个断言）；阶段 10.5 新增 `10.5:core`（8 个断言）；阶段 10.6 新增 `10.6:core`（9 个断言）。五者由同一 runner 按 `--only` 或全量运行；预期断言总数为 667。

**迁移变更边界**：JS 测试断言文件逐字节保持原样；迁移的 Python 脚本仅做三类基础设施适配：① JS 路径改为相对脚本目录定位（不再读取 `/tmp`）；② result JSON 输出目录改为 `PET_TEST_RESULT_DIR`（缺省系统临时目录）；③ 失败/异常时返回非零退出码（核心：`ok!==true`/`total<=0`/`failed!=0`；UI：`ok!==true`/无检查项/失败列表非空/console errors/exceptions）。未修改任何业务代码、测试断言、FeatureFlags、设置、依赖或 CI 配置。

## 测试性质边界

- **Core 测试**：在无头 Chrome 中加载 `pet2d-lab.html` 夹具与前端真实源码，使用假时钟/假观察器/DOM fixture 做核心契约验证。
- **UI 测试**：无头 Chrome 加载 Vite 真实前端 App（真实 DOM/路由/PetLayer/RuntimeHost），业务 `/api/*` 请求使用 fetch mock；**不是**真实 Go/SQLite 后端端到端测试，也不是人工桌面浏览器验收。
- 本阶段（9.2A）仅迁移并验证既有测试，不包含阶段 9.2B 世界移动/双开关功能测试。
- `10.2:ui` 检查设置面板的 FeatureFlag 控件、关闭后的资源计数与事件投递、键盘可达性及 reducedMotion 门禁；使用既有 fetch mock，不等于真实 Go/SQLite 后端 E2E 或人工桌面验收。
- `10.3:core` 检查粗粒度时段桶、性格权重归一化、相邻动作去重、reducedMotion 门禁、Runtime 生命周期、AI 白名单不变；在 `pet2d-lab.html` 中加载真实源码模块，不做真实后端或人工桌面验收。
- `10.4:core` 检查业务提醒开关、旧 v1 缺字段默认关闭、匿名 job.run 成功候选、独立频率预算、非白名单拒绝、业务上下文无敏感字段与 AI 白名单不变；使用事件/模块级验证，不等于真实后端 E2E。
- `10.5:core` 检查 AI 9 动作白名单与 `sleep`/坐标拒绝、单飞与缓存消费、宿主拒绝冷却、Executor 放行前二次校验、冷却策略与 `dispose()` 清理；使用模块/事件级验证，不等于真实后端 E2E、真实用户拒绝或人工桌面验收。
- `10.5:core` 的拒绝冷却只覆盖 AI 建议路径；用户主动动作和本地自然行为仍由既有门卫处理，本测试不替代长跑采样。
- `10.6:core` 检查视觉恶作剧默认关闭、强度归一化、设置控件、非交互副本与点击穿透、关闭后立即清理、reducedMotion 下不播放；使用真实 Vite/Chrome DOM 验证，不等于人工视觉审美或真实面板边缘对齐验收。
- `10.3:core` 与 `10.4:core` 中的长跑无新增 timer/rAF 属于 `UNKNOWN`：当前仅通过源码审查确认自然行为没有新增调度器或行为层循环，未执行 2h/8h 长跑采样。

# 阶段 9.2A 实施报告：桌宠测试基础设施

> 日期：2026-12-17  
> 仓库根目录：`/data/workspace/tmp/workbench`  
> 授权范围：仅阶段 9.2A（测试基础设施），由人工批准后实施；**未进入阶段 9.2B**，未修改业务代码、测试断言、FeatureFlag、设置面板、`package.json`、依赖、CI、阶段 8.3 决策或 `docs/LIVING_PET_ARCHITECTURE_V2.md`；未提交、推送、部署。  
> 依据：`frontend/src/pet2d/docs/STAGE9_2_IMPLEMENTATION_ADMISSION_CHECKLIST.md` §11.3.1（9.2A 方案）及本次人工授权。

---

## 1. 实际新增和修改文件清单

### 1.1 修改的已有文件（仅 1 个）

| 文件 | 修改内容 |
|---|---|
| `Makefile` | 新增 `.PHONY: test-pet` target：`python3 frontend/tests/pet/run_pet_tests.py $(PET_TEST_ARGS)`；`help` 增加 `test-pet` 说明。**未修改**既有 `test`/`check`/`frontend`/`build` 等 target 语义。 |

### 1.2 新增文件（17 个测试基础设施文件 + 1 个报告）

```text
frontend/tests/pet/
├── README.md                                      (新增，说明/环境/状态/迁移映射)
├── run_pet_tests.py                               (新增，统一测试入口)
└── legacy/
    ├── stage7_1/
    │   ├── pet7_runtime_test.js                   (新增，从 /tmp 原样迁移)
    │   ├── run_pet7_runtime_test.py               (新增，迁移+路径/结果目录/退出码适配)
    │   └── test_pet7_runtime_ui.py                (新增，迁移+结果目录/退出码适配)
    ├── stage7_2/
    │   ├── pet7_2_core_test.js                    (新增，从 /tmp 原样迁移)
    │   ├── run_pet7_2_core_test.py                (新增，迁移+路径/结果目录/退出码适配)
    │   └── test_pet7_2_ui.py                      (新增，迁移+结果目录/退出码适配)
    ├── stage7_3/
    │   ├── pet7_3_core_test.js                    (新增，从 /tmp 原样迁移)
    │   ├── run_pet7_3_core_test.py                (新增，迁移+路径/结果目录/退出码适配)
    │   └── test_pet7_3_ui.py                      (新增，迁移+结果目录/退出码适配)
    ├── stage8_2/
    │   ├── pet8_2_core_test.js                    (新增，从 /tmp 原样迁移)
    │   ├── run_pet8_2_core_test.py                (新增，迁移+路径/结果目录/退出码适配)
    │   └── test_pet8_2_ui.py                      (新增，迁移+结果目录/退出码适配)
    └── stage8_2_r1/
        ├── pet8_2_r1_core_test.js                 (新增，从 /tmp 原样迁移)
        ├── run_pet8_2_r1_core_test.py             (新增，迁移+路径/结果目录/退出码适配)
        └── test_pet8_2_r1_ui.py                   (新增，迁移+结果目录/退出码适配)
```

- 报告：`frontend/src/pet2d/docs/STAGE9_2A_IMPLEMENTATION_REPORT.md`（本文件）。
- 未修改/新增其他文件；未创建 `__pycache__` 残留（验证后已清理）。

### 1.3 迁移 Python 脚本的改动边界（不修改任何测试断言/业务逻辑）

JS 测试断言文件与 `/tmp` 原文件 **SHA-256 逐一完全一致**（见 §2.1）。Python 脚本仅做三类基础设施修改：

1. **JS 输入路径**：`open('/tmp/<file>.js')` → `(Path(__file__).resolve().parent / '<file>.js').read_text(...)`，只读取仓库内路径。
2. **结果输出目录**：硬编码 `/tmp/<result>.json` → `Path(os.environ.get('PET_TEST_RESULT_DIR') or tempfile.gettempdir()) / '<result>.json'`；统一入口设置 `PET_TEST_RESULT_DIR` 为本次运行的临时目录。
3. **非零退出码**：
   - 核心 runner/脚本：`val.ok !== true` 或 `total <= 0` 或 `failed != 0` 或脚本异常/`exceptionDetails` → `sys.exit(1)`；校验 `total` 与迁移基线一致（由统一入口再次校验）。
   - UI 脚本：`result.ok !== true` 或 `total <= 0` 或 `failed` 非空或 `console_errors`/`exceptions` 非空 → `sys.exit(1)`。
   - 统一入口进一步校验 result JSON 的 `ok`、`total`（必须等于迁移基线断言数）、`checks` 数量、`failed`、UI 的 console_errors/exceptions 及子进程退出码；任一不通过标记 `FAIL` 并返回非零。

> 没有删除、跳过或弱化任何既有断言；原 `source_files_checked_separately`/`source_files_scanned` 等占位检查亦按原样保留。

---

## 2. `/tmp` 原有测试盘点及迁移映射

### 2.1 5 个阶段 / 15 个关键测试文件盘点

| 阶段 | 类型 | 原 `/tmp` 文件 | 现仓库文件 | 原大小(bytes) | 迁移状态 |
|---|---|---|---|---|---:|---|
| 7.1 | Runtime core JS | `/tmp/pet7_runtime_test.js` | `frontend/tests/pet/legacy/stage7_1/pet7_runtime_test.js` | 26989 | 原样迁移，SHA-256 一致 |
| 7.1 | Runtime core runner | `/tmp/run_pet7_runtime_test.py` | `frontend/tests/pet/legacy/stage7_1/run_pet7_runtime_test.py` | 2746 | 迁移并路径/结果/退出码适配 |
| 7.1 | Runtime UI | `/tmp/test_pet7_runtime_ui.py` | `frontend/tests/pet/legacy/stage7_1/test_pet7_runtime_ui.py` | 21905 | 迁移并结果/退出码适配 |
| 7.2 | Core JS | `/tmp/pet7_2_core_test.js` | `frontend/tests/pet/legacy/stage7_2/pet7_2_core_test.js` | 58972 | 原样迁移，SHA-256 一致 |
| 7.2 | Core runner | `/tmp/run_pet7_2_core_test.py` | `frontend/tests/pet/legacy/stage7_2/run_pet7_2_core_test.py` | 2477 | 迁移并路径/结果/退出码适配 |
| 7.2 | UI | `/tmp/test_pet7_2_ui.py` | `frontend/tests/pet/legacy/stage7_2/test_pet7_2_ui.py` | 45658 | 迁移并结果/退出码适配 |
| 7.3 | Core JS | `/tmp/pet7_3_core_test.js` | `frontend/tests/pet/legacy/stage7_3/pet7_3_core_test.js` | 53367 | 原样迁移，SHA-256 一致 |
| 7.3 | Core runner | `/tmp/run_pet7_3_core_test.py` | `frontend/tests/pet/legacy/stage7_3/run_pet7_3_core_test.py` | 2477 | 迁移并路径/结果/退出码适配 |
| 7.3 | UI | `/tmp/test_pet7_3_ui.py` | `frontend/tests/pet/legacy/stage7_3/test_pet7_3_ui.py` | 38723 | 迁移并结果/退出码适配 |
| 8.2 | Core JS | `/tmp/pet8_2_core_test.js` | `frontend/tests/pet/legacy/stage8_2/pet8_2_core_test.js` | 44413 | 原样迁移，SHA-256 一致 |
| 8.2 | Core runner | `/tmp/run_pet8_2_core_test.py` | `frontend/tests/pet/legacy/stage8_2/run_pet8_2_core_test.py` | 2457 | 迁移并路径/结果/退出码适配 |
| 8.2 | UI | `/tmp/test_pet8_2_ui.py` | `frontend/tests/pet/legacy/stage8_2/test_pet8_2_ui.py` | 28668 | 迁移并结果/退出码适配 |
| 8.2-R1 | Core JS | `/tmp/pet8_2_r1_core_test.js` | `frontend/tests/pet/legacy/stage8_2_r1/pet8_2_r1_core_test.js` | 55411 | 原样迁移，SHA-256 一致 |
| 8.2-R1 | Core runner | `/tmp/run_pet8_2_r1_core_test.py` | `frontend/tests/pet/legacy/stage8_2_r1/run_pet8_2_r1_core_test.py` | 2469 | 迁移并路径/结果/退出码适配 |
| 8.2-R1 | UI | `/tmp/test_pet8_2_r1_ui.py` | `frontend/tests/pet/legacy/stage8_2_r1/test_pet8_2_r1_ui.py` | 31787 | 迁移并结果/退出码适配 |

### 2.2 原运行命令与依赖

- 原命令：分别启动 `npx vite --port <port> --strictPort`、启动无头 Chrome `--headless=new --remote-debugging-port=<port>`，再运行：
  - 核心：`python3 /tmp/run_pet7_runtime_test.py <chrome_port> <vite_url>` 等（各自读取同目录外 `/tmp/*.js`，结果写 `/tmp/*_result.json`）；
  - UI：`python3 /tmp/test_pet*_ui.py <chrome_port> <vite_url>` 等（CDP + fetch mock，结果写 `/tmp/*_ui_result.json`）。
- 原依赖：Python 3、Python `websockets`、无头 Chrome/Chromium、Node/pnpm/Vite、仓库 `frontend/node_modules`；无 npm/Python 项目依赖清单声明这些工具（外部环境）。
- 覆盖范围：7.1 Runtime/EventBus/Adapter/Route；7.2 Activity/Business/API 过滤；7.3 Behavior 建议/Context/无定时器约束；8.2 UIWorldObserver/只读世界几何/白名单；8.2-R1 桌宠关闭门控/清理/旧回调隔离/双开关。

### 2.3 未迁移的 `/tmp` 文件说明

- 目标范围 **5 个阶段共 15 个关键测试文件已全部迁移**，无遗漏。
- `/tmp` 仍存在早期阶段/临时脚本（如 `test_pet2d_lab*.py`、`test_pet2d_s*.py`、Stage 6 AI/3D 相关脚本、patch/probe/清理脚本等），这些**不属于**本次 9.2A 要求的 7.1/7.2/7.3/8.2/8.2-R1 关键回归集合，未迁移、未修改；仓库测试不依赖它们（已 grep 验证仓库测试代码无 `/tmp/` 引用，README 中的历史来源仅作映射说明）。
- 原 `/tmp` 文件保留未删除，供对照追溯；仓库测试输入不再依赖 `/tmp`。

---

## 3. 测试目录结构

```text
frontend/tests/pet/
├── README.md
├── run_pet_tests.py
└── legacy/
    ├── stage7_1/{pet7_runtime_test.js,run_pet7_runtime_test.py,test_pet7_runtime_ui.py}
    ├── stage7_2/{pet7_2_core_test.js,run_pet7_2_core_test.py,test_pet7_2_ui.py}
    ├── stage7_3/{pet7_3_core_test.js,run_pet7_3_core_test.py,test_pet7_3_ui.py}
    ├── stage8_2/{pet8_2_core_test.js,run_pet8_2_core_test.py,test_pet8_2_ui.py}
    └── stage8_2_r1/{pet8_2_r1_core_test.js,run_pet8_2_r1_core_test.py,test_pet8_2_r1_ui.py}
```

- 统一入口 `run_pet_tests.py`：单次启动 Vite（随机本地空闲端口），每个测试独立无头 Chrome（独立临时 user-data-dir/profile），通过 `PET_TEST_RESULT_DIR` 收集 result JSON；`finally` 清理 Chrome/Vite 进程组与临时目录。
- 测试顺序固定为 `7.1:core → 7.1:ui → 7.2:core → 7.2:ui → 7.3:core → 7.3:ui → 8.2:core → 8.2:ui → 8.2R1:core → 8.2R1:ui`。
- 每个测试的结果状态为 `PASS` / `FAIL` / `UNKNOWN` / `NOT RUN`，并校验断言总数必须等于迁移基线（防止静默跳过/断言丢失）。

---

## 4. 测试运行命令

### 4.1 标准入口

```bash
cd /data/workspace/tmp/workbench
make test-pet
```

等价：

```bash
python3 frontend/tests/pet/run_pet_tests.py
```

### 4.2 辅助选项

```bash
python3 frontend/tests/pet/run_pet_tests.py --list
python3 frontend/tests/pet/run_pet_tests.py --only 7.1:core
python3 frontend/tests/pet/run_pet_tests.py --only 7.1:core,7.2:ui
python3 frontend/tests/pet/run_pet_tests.py --chrome /path/to/chrome
python3 frontend/tests/pet/run_pet_tests.py --timeout 240
make test-pet PET_TEST_ARGS="--only 7.1:core"
```

- 退出码：`0` = 被选中测试全部 PASS；非零 = 存在 FAIL/UNKNOWN 或环境/入口错误。
- 环境变量：`PET_TEST_CHROME`、`PET_TEST_TIMEOUT`、`PET_TEST_RESULT_DIR`（单个脚本用）；入口自动设置 `PET_TEST_RESULT_DIR`。

---

## 5. 外部环境依赖及未解决问题

### 5.1 实际环境（本次运行验证）

| 依赖 | 本次实测版本/路径 | 用途 |
|---|---|---|
| Python | 3.11.13 | 执行 runner / 测试脚本 |
| Python 模块 `websockets` | 16.0 | CDP 连接 Chrome |
| Node | v22.18.0 | Vite 运行 |
| pnpm | 10.32.1 | 既有前端依赖管理（本 runner 不调用 pnpm install） |
| Vite | 仓库内 `frontend/node_modules/.bin/vite` | 启动本地开发服务器 |
| Chrome | Google Chrome 146.0.7680.80（`/opt/google/chrome/google-chrome`） | 无头浏览器 CDP |

### 5.2 未解决问题/边界

1. **外部依赖未入项目依赖清单**：Python3、Python `websockets`、Node/pnpm、Chrome 属于系统/CI 外部运行环境；本任务未新增 npm/Python 依赖、未安装任何包。若换到缺少这些环境的机器，runner 会 preflight 报告并输出 `UNKNOWN`、非零退出；需按环境准备流程（或后续审批 CI 环境方案）解决，不能标记 PASS。
2. **CI workflow 未创建**：按 9.2A 边界未修改/新增 CI 配置，也未修改 `package.json`；`make test-pet` 为本地/后续 CI 可调用的仓库统一入口。CI 接入方式仍需单独审批（见 §8/§10）。
3. **测试结果产物**：统一入口写入临时目录并在结束时清理；独立脚本默认写入系统临时目录；不将关键测试源文件放在 `/tmp`，也不依赖仓库外未声明输入。若需要持久化报告，可在后续通过 `PET_TEST_RESULT_DIR` / CI artifact 配置实现。
4. **业务 API 边界**：UI 测试业务 `/api/*` 使用 fetch mock；Core 测试使用 `pet2d-lab.html` 夹具；未连接真实 Go/SQLite 后端，未执行人工桌面浏览器验收（沿用 8.2 保留项）。
5. **无 `__pycache__`/进程残留**：最终运行后检查无 pycache、无遗留 Vite/Chrome 进程。

---

## 6. 各阶段测试执行结果

### 6.1 最终全量执行（`make test-pet`）

命令：`cd /data/workspace/tmp/workbench && make test-pet`  
结果：**退出码 0，10/10 PASS，470/470 断言通过**

| 测试 | 状态 | 结果 |
|---|---|---|
| 7.1:core (`Stage 7.1 Runtime core`) | **PASS** | 50/50 assertions |
| 7.1:ui (`Stage 7.1 Runtime UI`) | **PASS** | 14/14 assertions |
| 7.2:core (`Stage 7.2 core`) | **PASS** | 83/83 assertions |
| 7.2:ui (`Stage 7.2 UI`) | **PASS** | 29/29 assertions |
| 7.3:core (`Stage 7.3 core`) | **PASS** | 91/91 assertions |
| 7.3:ui (`Stage 7.3 UI`) | **PASS** | 20/20 assertions |
| 8.2:core (`Stage 8.2 core`) | **PASS** | 58/58 assertions |
| 8.2:ui (`Stage 8.2 UI`) | **PASS** | 18/18 assertions |
| 8.2R1:core (`Stage 8.2-R1 core`) | **PASS** | 84/84 assertions |
| 8.2R1:ui (`Stage 8.2-R1 UI`) | **PASS** | 23/23 assertions |
| **汇总** | **PASS=10 FAIL=0 UNKNOWN=0 NOT_RUN=0** | **470/470 assertions** |

完整原始输出已保存在本次运行日志 `/tmp/stage9_2a_final_run.log`（临时证据；仓库测试本身不依赖该日志）。

### 6.2 失败传播验证（强制失败探针）

为验证“任意测试失败使整体命令非零”，临时将 `frontend/tests/pet/legacy/stage7_1/pet7_runtime_test.js` 的 `eventbus_basic_on_emit` 断言改为 `false`（探针前备份），执行：

```bash
PET_TEST_ARGS="--only 7.1:core" make test-pet
```

实测结果：

- 整体命令非零失败：`make` 返回非零（shell 记录 `FAILURE_PROBE_EXIT=2`，日志 `make: *** [Makefile:69: test-pet] Error 1`；嵌套测试 runner 返回 `1`）。
- 统一入口输出：`[FAIL] 7.1:core Stage 7.1 Runtime core — runner 退出码 1`，汇总 `PASS=0 FAIL=1 UNKNOWN=0 NOT_RUN=9 | assertions=0/50`；脚本输出包含 `FAIL eventbus_basic_on_emit` 与 `RESULT FAIL`。
- 探针后立即从备份恢复；恢复文件与 `/tmp/pet7_runtime_test.js` `cmp` 一致，SHA-256 同为 `a744d9f8ad49bdeb9aa9309d7645e48b4942692eb556d7b6a73578015b844485`；随后全量重跑恢复 10/10 PASS（470/470）。
- 检查无遗留 Vite/Chrome 进程。

### 6.3 UNKNOWN / NOT RUN 状态验证

- **NOT RUN**：执行 `python3 -B frontend/tests/pet/run_pet_tests.py --only 7.1:core`：退出码 0，`PASS=1 FAIL=0 UNKNOWN=0 NOT_RUN=9 | assertions=50/50`；未选中测试明确标记 `NOT RUN` 并说明“未通过 --only 选中”。
- **UNKNOWN**：使用 `python3 -S -B frontend/tests/pet/run_pet_tests.py --only 7.1:core` 模拟 Python site-packages 缺失（`websockets` 不可用）：退出码 2，输出 `UNKNOWN=10`（每项 `环境缺失，测试未执行`），无测试被标记 PASS，并提示环境缺失原因。
- **FAIL**：见 §6.2 探针；断言失败/脚本非零退出/结果异常会进入 FAIL 并整体失败。

---

## 7. 与实施前回归基线的对比

| 测试 | 实施前基线（原 `/tmp` 脚本结果，未改动业务） | 9.2A 仓库迁移后实测 | 对比 |
|---|---|---|---|
| 7.1:core | 50/50，ok=true | 50/50，PASS | 一致（断言总数/通过数一致） |
| 7.1:ui | 14/14，ok=true | 14/14，PASS | 一致 |
| 7.2:core | 83/83，ok=true | 83/83，PASS | 一致 |
| 7.2:ui | 29/29，ok=true | 29/29，PASS | 一致 |
| 7.3:core | 91/91，ok=true | 91/91，PASS | 一致 |
| 7.3:ui | 20/20，ok=true | 20/20，PASS | 一致 |
| 8.2:core | 58/58，ok=true | 58/58，PASS | 一致 |
| 8.2:ui | 18/18，ok=true | 18/18，PASS | 一致 |
| 8.2R1:core | 84/84，ok=true | 84/84，PASS | 一致 |
| 8.2R1:ui | 23/23，ok=true | 23/23，PASS | 一致 |
| **合计** | **470/470 断言通过** | **470/470 断言通过** | **一致；无断言减少/弱化** |

- 实施前基线读取自 `/tmp/pet*_result.json`（阶段 7.1/7.2/7.3/8.2/8.2-R1 原测试结果），并已核对原 `/tmp` 测试脚本的断言数；本报告仅记录基线数字，不依赖 `/tmp` 作为运行输入。
- 原测试脚本中 JS 断言文件 SHA-256 与仓库迁移版逐一相同（5 个 JS 全部 `SAME`），Python 脚本仅做基础设施适配（无断言变更）。

---

## 8. 未迁移、未执行及 UNKNOWN 项

| 类别 | 项 | 状态/说明 |
|---|---|---|
| **未迁移** | 5 个阶段的 15 个关键测试文件 | **无遗漏，15/15 已迁移**（见 §2.1） |
| **未迁移（范围外）** | `/tmp` 中早期阶段/临时脚本（`test_pet2d_lab*.py`、`test_pet2d_s*.py`、Stage 6 AI/3D、patch/probe/清理脚本等） | 不属于 9.2A 指定的 7.1–8.2-R1 关键回归集合；未迁移、未被仓库测试依赖 |
| **未执行** | 正常全量运行中无未执行测试（10/10 执行）；`--only` 过滤探针故意产生 9 个 `NOT RUN` 用于验证状态输出 | 全量验收不适用 `--only`；全量结果为 10 PASS |
| **UNKNOWN（环境/CI）** | CI workflow 接入与 CI 外部环境供应 | 本任务禁止创建 CI workflow/修改配置依赖；`make test-pet` 已可在本地/任意有环境机器调用，但 CI 侧尚未接入；需单独审批（与 9.2A 准入清单 §11.5 一致） |
| **UNKNOWN（真实环境）** | 真实 Go/SQLite 后端端到端、人工桌面浏览器验收 | UI 测试为无头 Chrome 真实前端 App + 业务 API mock；沿用阶段 8.2 保留项，未宣称已完成 |
| **UNKNOWN（其他机器环境）** | 其他机器/CI 的 Python `websockets`/Chrome/Node/Vite 版本差异 | 当前环境实测通过；runner preflight 会在依赖缺失时输出 UNKNOWN/非零，不自动安装；其他环境需按审批准备 |
| **UNKNOWN（9.2B 范围）** | 阶段 9.2B 世界移动/双开关/测试 | 未在本阶段实施，也不在 9.2A 验收范围；测试文件未包含 9.2B 功能测试（按拆分留待 9.2B 获批后新增） |
| **FAIL** | 无（最终全量 10/10 PASS；失败传播探针已恢复） | — |

---

## 9. 业务代码未修改核查结果

- **修改范围核查**：本次仅修改 `Makefile`，新增 `frontend/tests/pet/**` 与本报告。未修改任何业务文件、测试断言、配置（除 Makefile test-pet）、依赖、FeatureFlags、设置面板、`package.json`、`pnpm-lock.yaml`、Go/SQLite/API、`docs/LIVING_PET_ARCHITECTURE_V2.md`、阶段 8.3 决策或 CI。
- **基线 SHA-256 核对**：实施前对以下范围共 **200 个文件**记录 SHA-256 基线，实施后 `sha256sum -c` 全部 `OK`（退出码 0）：
  - `frontend/src/living-pet/**`
  - `frontend/src/pet2d/**`（排除本次 docs 目录）
  - `frontend/src/components/pet/**`
  - `frontend/src/platform/**`
  - `frontend/src/composables/**`
  - `frontend/src/App.vue`
  - `frontend/package.json`、`frontend/pnpm-lock.yaml`
  - `internal/server/**`
- 特别核对关键业务文件哈希在任务期间未变化：
  - `frontend/src/components/pet/PetLayer.vue`：`dfe65aea...` 不变；
  - `frontend/src/living-pet/runtime/PetRuntimeHost.ts`：`950d57ec...` 不变；
  - `frontend/src/living-pet/world/UIWorldObserver.ts`：`e2251008...` 不变；
  - `frontend/src/living-pet/runtime/FeatureFlags.ts`：`383aad17...` 不变；
  - `frontend/package.json`：`021c1d85...` 不变；`frontend/pnpm-lock.yaml`：`e134aec8...` 不变。
- 说明：工作区存在任务前已有的其他未提交修改/未跟踪文件（之前阶段产物），本任务未改动它们；上述基线核对专门覆盖业务代码/依赖/配置，确认 9.2A 未产生业务改动。
- `Makefile` 的实际 diff 仅新增 `test-pet` target 与 help 行，未改变既有 `test/check` 等目标。

---

## 10. 后续阶段 9.2B 的准入建议

**建议：阶段 9.2A 在本次授权范围内验收通过（测试基础设施落地、全量 470/470 PASS、失败传播/UNKNOWN/NOT RUN 状态机制验证通过、无业务改动）；但本阶段完成不自动进入阶段 9.2B，9.2B 仍需满足准入清单 §11.4 的全部额外条件并获人工明确授权。**

后续建议：

1. **人工审核本报告与 9.2A 交付物**（Makefile、`frontend/tests/pet/**`、迁移映射、环境依赖与 CI workflow 未接入的 UNKNOWN）；如认可本地仓库测试基础设施验收，可关闭 9.2A 验收。
2. **CI workflow 单独审批**：当前未创建 CI workflow；若要求 CI 可复现，需按准入清单审批 `.github/workflows/pet-tests.yml`（或组织平台等价配置）及 Python `websockets`/Chrome/Node 运行环境供应方案，再实施并验证。
3. **进入 9.2B 前仍需确认**（详见准入清单 §11.4/§11.5）：
   - 9.2A 已验收通过（本报告供审批）；
   - 9.2B 文件白名单（5 个业务文件 + `frontend/tests/pet/stage9_2/**` 等）批准；
   - `uiWorldGeometry` / `uiWorldMove` 双开关独立契约、设置面板两开关说明/用户主动入口/隐私文案批准；
   - 9.2B 测试/CI/环境方案明确（若 CI 尚未接入需约定可接受的最低验收基线）；
   - 剩余 UNKNOWN（真实用户价值、快照新鲜度/TTL/padding/性能阈值、reducedMotion 动态监听、真实后端/人工浏览器等）明确接受或验证方式；
   - 人工最终书面授权阶段 9.2B 实施（9.2A 授权不视为 9.2B 授权）。
4. 本任务不进入 9.2B、不修改 FeatureFlags/设置面板/业务代码、不修改 8.3/V2.1；已停止，等待人工审核 9.2A 实施报告，是否批准下一阶段由人工决定。

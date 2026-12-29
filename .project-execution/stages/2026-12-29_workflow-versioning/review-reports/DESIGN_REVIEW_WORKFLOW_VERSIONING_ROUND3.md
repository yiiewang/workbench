# 工作流版本化底座（P2-1）详细设计 V3 独立设计审查报告（第 3 轮）

## 首屏摘要（面向人）

- **一句话结论**：**CONDITIONAL PASS**。第 2 轮 3 项未关闭 BLOCKING 在 V3 均已实质关闭：**B-01** 全文 `Entries` 统一为 `70`（66 + 4 个 up/down 文件；全文无 `72` 残留）、`UpFiles=35`、`FinalVersion=35`；**B-03** 新增显式状态迁移表（`§4.2:206-217`），`Validate` 仅对 `draft` 版本调用 `MarkValidated`（Store 条件 `WHERE status='draft'`，`§4.2:214,221`），`published`/`superseded` 版本状态/定义不可变并明确 `ErrVersionImmutable`/`ErrInvalidTransition` 触发点（`§4.2:206,215-216,221`）；**B-05** `Step.Needs` 改为 `json:"needs"`（`§4.1:142`，与 `internal/pipeline/pipeline.go:26` 一致，无 omitempty，保护显式 `needs: []` 并行语义），canonical JSON/checksum 闭环不变（`§4.2:201-203`）。`B-02`/`B-04` 与 N-01/N-03/N-04 保持关闭；**无新增 BLOCKING**；仍有若干 NON-BLOCKING 文档/测试残余（`§1.1:30` 值类型写法、`Version` 缺 `ValidatedAt`、DDL 注释含 `archived`、迁移表未列自迁移行与 `§4.2:206` “任何状态改动”措辞过宽、T2/T3 缺 `needs:[]` 往返与已发布版本只读校验断言等），建议实施时一并修正，**无需再开一轮设计审查**。
- **当前状态**：`DEL-214` 第 3 轮独立设计审查完成（仅静态只读；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件）；`DEL-211` V3 可进入实施授权流程（授权本身仍由用户/上级流程给出）。
- **用户需要做什么**：可按治理流程对 `DEL-211` V3 进行实施授权；要求 Designer/Implementer 在实施中落实 N-12~N-16 的非阻断修正（尤其 `Version.ValidatedAt`、`*workflow.Service` 文档一致、迁移表自迁移行与测试断言）。
- **关键要点**：
  1. **B-01 已关闭**：`§首屏:11`（Entries 70、UpFiles 35）、变更记录 `§doc:16`、`§6:257`（`66→70`、`33→35`）、T1 `§7:270`（70/35/35）全文一致；只读检查设计文本 `72` 出现次数为 0；源码 `e2e_schema_digest.go:16-17` 当前 66/33（33 up + 33 down），新增 `000034`/`000035` 两对文件 → 70、UpFiles 35，`e2e_bootstrap.go:29` FinalVersion 33→35。
  2. **B-03 已关闭**：迁移表 `§4.2:208-217` 覆盖 definition `(新建)→draft`（CreateDraft）、`draft→published`（Publish，目标须 validated）、`published→draft`（SaveDraft）、version `(新建)→draft`、`draft→validated`（仅源 `draft`；已发布/已验证版本再次 `Validate` 只读不 `MarkValidated`）、`validated→published`（旧 published→superseded）、`published→superseded`（仅状态标记，`definition_json`/`checksum` 永不变）、`current_version_id` 切换（同 `definition_id`，Rollback 目标 `published|superseded`）；`§4.2:221` 明确 Store `MarkValidated` 条件 `WHERE status='draft'`、对已发布版本尝试 `MarkValidated`/`SaveDraft` 返回 `ErrVersionImmutable`；`§4.2:206` 明确非法迁移返回 `ErrInvalidTransition`。
  3. **B-05 已关闭**：`§4.1:142` `Needs []string` 配 json tag “needs”；对照 `pipeline.go:26` `Needs []string` 配 json tag “needs” 与 yaml tag “needs,omitempty” 与 `pipeline.go:225-231` “Needs 的 json tag 不能带 omitempty，否则空数组会在 marshal→unmarshal 往返中被吞掉、退化成 nil”，V3 与源码一致，`§4.1:133,165` “严格同构”现为真；canonical JSON（`§4.2:201`）沿用修正后的 tag，显式 `needs: []` 不会再被 canonical 吞掉。
  4. **B-02/B-04 保持关闭**：`§5:241-250` 守卫/冲突/版本分支/`AllowWrite` 后处理与 V2 一致未回退；`§4.2:170-183` 原子 Store 方法与 `§4.2:227-234` 六类事件矩阵不变，append-only 应用层约定不变（`§4.2:236`）。
  5. **N-01~N-11 复核**：N-01/N-03/N-04 保持合理处理；N-02 仍残留 `§1.1:30` 值类型写法（`§5:250` 为 `*workflow.Service`）；N-05/N-06 的 `ValidatedAt`、Service 签名省略号、DDL `archived` 注释、`needs:[]` 往返测试等未补（见 N-12~N-16，均 NON-BLOCKING）。
  6. **细微措辞（NON-BLOCKING）**：`§4.2:206` “对已 published/superseded 版本的任何状态或定义改动返回 `ErrVersionImmutable`”字面上与 `§4.2:216` “Publish 将旧 published 置 superseded”冲突，应限定为“除 Publish 的新版本发布导致旧 published→superseded 外”；迁移表未列 `definition draft→draft`（SaveDraft）与 `definition published→published`（Publish 新版本）自迁移行，`§4.2:220,223` 文字已允许，建议补行或注明表仅列状态变化边。

---

## 元数据

| 项目 | 内容 |
|---|---|
| Deliverable ID | `DEL-214` |
| Stage | `2026-12-29_workflow-versioning` |
| Task ID（若适用） | `TASK-001` |
| 日期 | 2026-12-29 |
| 文档类型 | `DESIGN_REVIEW`（第 3 轮复审） |
| 审查对象 | `DEL-211` 工作流版本化底座（P2-1）详细设计 V3 |
| 前序审查 | `DEL-212`（第 1 轮 FAIL：B-01~B-05）、`DEL-213`（第 2 轮 FAIL：B-01 残留、B-03 残留、B-05） |
| 前序决策 | `DEL-210` / `DEC-20261229-004` |
| Reviewer 独立性声明 | 本审查者为独立 Reviewer（非 Maintainer/Designer），未参与 P2-1 设计或实施；仅依据只读设计/治理文档、现状源码与只读命令独立审查；未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件。审查结论不代表用户批准、验收或实施授权。 |
| 本轮结论 | **CONDITIONAL PASS**（0 项 BLOCKING；3 项前轮残留已关闭；N-12~N-16 为 NON-BLOCKING 条件/建议，无需再开设计审查轮次） |

---

## 审查对象版本/路径

| 类别 | 路径 | 版本/状态 |
|---|---|---|
| Manifest | `/data/workspace/workbench/.project-execution/stages/2026-12-29_workflow-versioning/MANIFEST.md` | 登记 `DEL-211` V3 SUBMITTED、`DEL-212`/`DEL-213` VERIFIED、`DEL-214` NOT_CREATED；文件头部仍写 `Manifest Version：V1` |
| 详细设计（受审） | `.../design/DESIGN_WORKFLOW_VERSIONING.md` | `DEL-211` V3（290 行） |
| 第 1/2 轮审查报告 | `.../review-reports/DESIGN_REVIEW_WORKFLOW_VERSIONING.md`、`..._ROUND2.md` | `DEL-212`、`DEL-213` |
| 启动决策 | `.../decisions/DECISION_RECORD_WORKFLOW_VERSIONING_DESIGN_SCOPE.md` | `DEL-210` / `DEC-20261229-004` |
| 源码基线 | git `HEAD` = `3a7f75a`；工作区无源码改动（`git status` 过滤 `.project-execution` 后为空） | 只读 |
| 重点核对源码 | `internal/pipeline/pipeline.go:23-42,225-231`、`internal/server/aijob_target.go`、`internal/db/e2e_schema_digest.go:16-17`、`internal/db/e2e_bootstrap.go:29` | 只读 |

---

## 方法与限制

1. **静态只读核对**：逐条比对 V3 对 `DEL-213` 三项残留（B-01/B-03/B-05）的修订与设计行号，并重新读取源码确认 tag/常量/守卫（`pipeline.go:23-42,225-231`、`aijob_target.go:77-156,436-514`、`e2e_schema_digest.go:16-17`、`e2e_bootstrap.go:29`）。
2. **只读命令**：`grep`/`sed` 检查 V3 中 `72`、`needs,omitempty`、`workflow.Service`、`archived`、`Entries/UpFiles/FinalVersion`；`git rev-parse --short HEAD`、`git status --short --untracked-files=all`（过滤 `.project-execution` 无输出，确认无源码修改）；`grep -c "72"` 设计文件返回 0。未运行测试/构建（设计尚未实施）。
3. **限制**：设计尚未实施；结论针对 V3 文本自洽性、与现状源码的一致性与验收可执行性，不验证未来运行行为。

---

## B-01 / B-03 / B-05 关闭核对

### B-01：全文 `Entries=70`、`UpFiles=35`、`FinalVersion=35` —— **已关闭**

- **证据**：
  - `§首屏:11`：“E2E schema 摘要同步重算至 version 35（**Entries 70**、UpFiles 35）”，V2 的 `72` 残留已改。
  - `§doc:16` 变更记录：V3 “统一首屏 Entries=70”。
  - `§6:257`：`ExpectedMigrationSchemaEntries` 66→**70**；`ExpectedMigrationSchemaUpFiles` 33→**35**；`canonicalMigrationSchemaFiles` 追加两个 up.sql。
  - `§6:258`：`e2eExpectedMigrationNames` 追加两项；`E2EMigrationsFinalVersion` 33→**35**；顶部注释“31 个 up 迁移”改 35。
  - T1 `§7:270`：断言 `Entries=70、UpFiles=35、FinalVersion=35` 与 E2E 必跑。
  - 只读检查：`grep -c "72"` 设计文件 = 0（无残留）。
  - 源码：`e2e_schema_digest.go:16-17` 当前 `ExpectedMigrationSchemaEntries=66`、`ExpectedMigrationSchemaUpFiles=33`（实际 `*.up.sql` 33 + `*.down.sql` 33 = 66）；`e2e_bootstrap.go:29` `E2EMigrationsFinalVersion=33`；新增 2 个迁移（2 up + 2 down = 4 文件）→ 70、35、35，计算正确。
- **结论**：**关闭**。无影响/无建议。

### B-03：显式状态迁移表、Validate/MarkValidated 仅 `draft→validated`、已发布/被取代不可变、错误哨兵触发点 —— **已关闭**

- **证据**：
  - `§4.2:205` 状态域：definition `{draft, published}`（无 archived）、version `{draft, validated, published, superseded}`。
  - `§4.2:206`：明确“显式迁移表（Store/Service 强校验，非法迁移返回 `ErrInvalidTransition`；对已 `published`/`superseded` 版本的任何状态或定义改动返回 `ErrVersionImmutable`）”。
  - `§4.2:208-217` 迁移表：definition `(新建)→draft`（CreateDraft）、`draft→published`（Publish，目标须 validated）、`published→draft`（SaveDraft，同事务新增 draft 并切 `current_version_id`）；version `(新建)→draft`（CreateDraft/SaveDraft，`MAX+1`）、`draft→validated`（Validate→MarkValidated，**仅允许源状态 `draft`**；已验证/已发布版本再次 Validate 为只读、不调用 MarkValidated）、`validated→published`（Publish，旧 published→`superseded`）、`published→superseded`（仅状态标记变化，`definition_json`/`checksum` 永不变）；`current_version_id` 旧→新（SaveDraft/Publish/Rollback，目标须同 `definition_id` 且存在；Rollback 目标 `published|superseded`）。
  - `§4.2:221`：`Validate` 仅当 `version.Status == "draft"` 调用 `MarkValidated`（Store 单事务条件 `WHERE status='draft'` 置 `validated`/`validated_at` 并写 `workflow.validated`）；`validated`/`published`/`superseded` 只读校验不写状态/事件；对已发布版本尝试 `MarkValidated`/`SaveDraft` 返回 `ErrVersionImmutable`。
  - `§4.2:223` `Publish` 要求 `version.status=='validated'` 并重新 `ValidateFunc`；`§4.2:224` `Rollback` 目标 `published|superseded` 且不改写 `Version.Status`。
  - 对照源码：状态字段与 `pipeline.Definition` 无耦合；`validateAIJobDefinition`（`aijob_target.go:436-501`）为只读校验，符合“只读校验不写状态”。
- **结论**：**关闭**。遗留的表格自迁移行/措辞细节列入 N-13，非阻断。

### B-05：`Step.Needs` 为 `json:"needs"`、canonical JSON/checksum 闭环 —— **已关闭**

- **证据**：
  - `§4.1:142`：`Needs []string` 配 json tag “needs”（无 omitempty）；对照 `internal/pipeline/pipeline.go:26`：`Needs []string` 配 json tag “needs” 与 yaml tag “needs,omitempty”——json tag 一致，仅 yaml 带 omitempty。
  - `pipeline.go:225-231` 注释：“Needs 缺省（nil）时依赖数组中的前一步……显式 `needs: []` 表示无依赖，可并行。Needs 的 json tag 不能带 omitempty，否则空数组会在 marshal→unmarshal 往返中被吞掉、退化成 nil。” V3 修正后显式 `needs: []` 经 canonical JSON（`§4.2:201` `json.Marshal(def)`）保留，`buildAIJobDefinition` 反序列化为 `pipeline.Definition` 后仍为非 nil 空切片、保持并行语义。
  - 其余字段核对：`Name json:"name,omitempty"`、`AllowWrite json:"allowWrite,omitempty"`、`Steps json:"steps"`（`§4.1:135-137` vs `pipeline.go:38-40`）；`ID json:"id"`、`Uses json:"uses"`、`When json:"when,omitempty"`、`If json:"if,omitempty"`、`Retry int json:"retry,omitempty"`、`With map[string]any json:"with,omitempty"`（`§4.1:140-146` vs `pipeline.go:24-33`）全部一致。
  - canonical/checksum 闭环不变：`§4.2:201-203` Service 反序列化→canonical→Store 校验 `checksum == sha256(definitionJSON)` 且 `definitionJSON == canonical`（否则 `ErrChecksumMismatch`）；读取路径 `GetVersion/Validate/Simulate/Publish/buildAIJobDefinition` 每次复算比对、不一致返回 `ErrChecksumMismatch`；`§4.1:133,165` “严格同构”现与代码块一致。
  - 只读检查：设计文本无 `needs,omitempty`。
- **结论**：**关闭**。建议在 T2/T4 增加 `needs: []` 往返断言（并入 N-14），非阻断。

---

## B-02 / B-04 与 N-01~N-11 复核

| 项 | 状态 | 证据/残余 |
|---|---|---|
| B-02 | 保持关闭 | `§5:242-249` 与 V2 一致：`validate()` `pipeline` 分支 `Definition != nil || WorkflowVersionID != ""`、共存报错 `workflowVersionId cannot be combined with inline definition`、均空保留原文案；`buildAIJobDefinition` 守卫 `t.Type != pipeline || (t.Definition == nil && t.WorkflowVersionID == "")`；版本分支 `s.workflows == nil` 报错不回退、状态 `{published, superseded}`、checksum 校验、反序列化；汇合后 `def.AllowWrite = job.AllowWrite`。源码 `aijob_target.go:137` 已有 `ctx` 与 `AIJobWithOwner.OrgID/UserID`（`db/time_reminders.go`）。 |
| B-04 | 保持关闭 | `§4.2:170-183` 原子 Store 方法（`CreateDraft/SaveDraft/MarkValidated/RecordSimulation/Publish/Rollback` 带 `evt`）；`§4.2:227-234` 事件矩阵与 DDL 注释 `§3.2:99` 一致；`§4.2:236` append-only 应用层约定；T2 `§7:271` 含事务失败回滚与事件断言。 |
| N-01 | 保持合理处理 | `§5:249-250` 版本 `AllowWrite` 仅用于 Save/Validate/Simulate 结构/告警，执行期 job 级权威；`validateAIJobDefinition` 仍依赖 server 工具目录（`aijob_target.go:436-514`），T5 fake 注入可验证；非阻断。 |
| N-02 | 部分处理（残余） | `§2:49`、`§5:241,250` 为 `*workflow.Service`；`§1.1:30` 仍写值类型 `Server.workflows workflow.Service` → 并入 N-12，非阻断。 |
| N-03 | 保持关闭 | `§4.2:218` Store 每事务校验归属/存在；迁移表 `§4.2:217` Rollback 目标约束；T2/T3 跨 definition 断言。 |
| N-04 | 保持关闭 | `§4.2:236` 明示应用层 append-only、不加 trigger。 |
| N-05 | 保持基本处理 | T2/T3/T4/T5 覆盖失败路径（`§7:271-274`）；`§4.2:221` 已明确已发布版本再次 Validate 只读；残余：T2/T3 未显式断言 `needs:[]` 往返、`published`/`superseded` 版本 `MarkValidated`/`SaveDraft` 拒绝与 `ErrVersionImmutable` 返回；并入 N-14，非阻断。 |
| N-06 | 部分处理（残余） | `§5:250` 依赖方向明确；`§6:258` 注释修正；残余：`§4.2:197` Service 方法签名仍省略号、`Version` 缺 `ValidatedAt`、`config.yaml` 未说明；并入 N-12/N-15，非阻断。 |
| N-07 | 未处理（非阻断） | `Version` 结构体 `§4.1:154-158` 仍无 `ValidatedAt`，而 DDL `§3.1:78`、`§4.2:221` 写 `validated_at` → N-15。 |
| N-08 | 未处理（非阻断） | `applyPromptToDefinition`/`firstLLMPrompt`（`aijob_target.go:320,350,377`）对版本引用 job 仍为 no-op，P2-1 无创建路径 → 保留为 N-16。 |
| N-09 | 未处理（非阻断） | DDL `§3.1:63` 注释仍含 `archived`，与 `§4.2:205` “P2-1 无 archived”不一致 → 并入 N-12。 |
| N-10 | 未处理（非阻断） | canonical JSON 对 `With map[string]any` 数字 float64 往返（与现有内联解析同源）未注记 → 保留为 N-16。 |
| N-11 | 未处理（非阻断） | Manifest 头部 `Manifest Version：V1`，交付物表已 V3；`DEL-214` NOT_CREATED 待 Maintainer 登记 → 保留为 N-16。 |

---

## 新发现问题（均为 NON-BLOCKING）

### N-12（文档一致性，延续 N-02/N-06/N-09）

- **证据**：`§1.1:30` `Server.workflows workflow.Service`（值）vs `§5:250` `Server.workflows *workflow.Service`（指针）；`§3.1:63` 注释 `draft | published | archived` vs `§4.2:205` “P2-1 无 archived”；`§4.2:197` Service `GetWorkflow / ListWorkflows / GetVersion / ListVersions / ListDomainEvents ...` 仍省略完整签名。
- **建议**：实施时统一为 `*workflow.Service`、DDL 注释改 `draft | published`、补齐 Service 签名；不阻断实施。

### N-13（状态迁移表措辞/自迁移行）

- **证据**：`§4.2:206` “对已 `published`/`superseded` 版本的任何状态或定义改动返回 `ErrVersionImmutable`”字面与 `§4.2:216` “Publish 新版本发布时旧 published→superseded（仅状态标记变化）”冲突；迁移表未列 `definition draft→draft`（SaveDraft，`§4.2:220` 允许 definition 为 `draft` 或 `published` 均可）与 `definition published→published`（Publish 新版本，`§4.2:223` 设置 `definition.status='published'`）两条自迁移；`superseded` 终态未在表中显式声明“无出边”。
- **影响**：按表机械实现 Store 校验时可能误拒“连续 SaveDraft”或“published 定义上的恢复发布”，或误把 Publish 的 `published→superseded` 判为 `ErrVersionImmutable`。
- **建议**：`§4.2:206` 限定为“除 Publish 校验通过新版本导致的旧 `published→superseded` 外”；表中补 `definition draft→draft`（SaveDraft）、`definition published→published`（Publish 新版本）及“`superseded` 为终态、无出边”说明；不阻断实施。

### N-14（测试断言补强，延续 N-05）

- **证据**：T2 `§7:271` “发布不可变”未明确断言 `published`/`superseded` 版本被 `MarkValidated`/`SaveDraft` 拒绝且返回 `ErrVersionImmutable`、已发布版本再次 `Validate` 不写状态/事件；T2/T4 未列 `Step.Needs` 显式 `[]` 经 CreateDraft/SaveDraft canonical 存储→`buildAIJobDefinition` 读回后 `Needs != nil && len==0`、`Layers()` 并行层正确的往返断言。
- **建议**：在 T2/T3 补 `ErrVersionImmutable`/`ErrInvalidTransition`/只读 `Validate` 断言；T2/T4 补 `needs:[]` 与 `needs` 缺省（nil）两种定义的往返/层语义断言；不阻断实施。

### N-15（DTO 字段，延续 N-07）

- **证据**：`Version` 结构体 `§4.1:154-158` 无 `ValidatedAt` 字段；DDL `§3.1:78` `validated_at`、`§4.2:221` `MarkValidated` 写 `validated_at=now`。
- **建议**：`Version` 增 `ValidatedAt string` 并在 `MarkValidated`/`GetVersion`/`ListVersions` 映射、T2 断言非空；不阻断实施。

### N-16（延续 N-08/N-10/N-11）

- **证据**：① `aijob_target.go:320`（`applyPromptToDefinition`）、`:350`（更新 prompt 路径）、`:374-378`（`firstLLMPrompt`）在 `tgt.Definition == nil` 时不识别版本引用 job；`§5:251` 已说明 P2-1 无创建路径，属后续切片边界。② `§4.2:201` canonical JSON 经 `map[string]any` 的 float64 数字往返（大整数/`1.0` 字面量改写），与现有内联解析同源，未注记。③ `MANIFEST.md:13` 头部 `Manifest Version：V1`；`DEL-214` 状态待 Maintainer 更新。
- **建议**：实施/后续切片记录上述边界（或 canonical 解码用 `UseNumber`）；Maintainer 更新 Manifest 版本与 `DEL-214` 登记；均不阻断实施。

---

## 结论与是否可进入实施

- **整体结论**：**CONDITIONAL PASS**。
  - **BLOCKING**：**0 项**。第 2 轮 3 项残留（B-01/B-03/B-05）经核对设计行号与现状源码均**已关闭**；B-02、B-04 保持关闭；无新阻断。
  - **NON-BLOCKING**：N-12~N-16（文档一致性、迁移表自迁移行/措辞、测试断言补强、`Version.ValidatedAt`、兼容边界/数值 canonical/Manifest 登记），均为实施期可修正项，不要求再开一轮设计审查。
- **是否可进入实施**：**可以进入实施授权流程**（设计层面无阻断；`CONDITIONAL PASS` 条件为实施中落实 N-12~N-16，尤其 N-13 迁移表措辞/自迁移行与 N-14 测试断言、N-15 `ValidatedAt`）。是否批准实施仍由用户/治理流程决定，**本审查结论不代表用户批准、验收或实施/提交授权**。
- **声明**：本次仅静态审查与只读命令（`grep`/`sed`/`git rev-parse`/`git status`；设计未实施，无测试/构建可运行），未修改任何源码、测试、配置、文档或既有报告，仅创建本报告文件 `DESIGN_REVIEW_WORKFLOW_VERSIONING_ROUND3.md`（`DEL-214`）。Manifest 中 `DEL-214` 的登记与状态由 Maintainer 后续按治理流程更新。

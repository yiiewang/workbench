# STAGE11-1 Decision Record：阶段目录可读命名与 Manifest 按阶段拆分

## 决策元数据

- Decision ID：`DEC-20261224-009`
- 日期：2026-12-24（平台未提供具体时刻，按日期记录）
- Stage ID：`stage11-1` / Task ID：`TASK-002`
- 决策角色：User（决定/确认）/ Maintainer（记录与执行）
- Decision Type：治理产物结构迁移（Manifest 拆分、阶段目录可读命名、阶段索引建立）
- 状态：`ACTIVE`
- Deliverable ID：`DEL-038`（V1）

## 1. 背景与决策对象

原 `DELIVERABLE_MANIFEST.md` 持续追加所有阶段，已超过 1000 行；且阶段目录名 `stage10-1` 等不含主题信息，无法直接判断阶段内容。用户提出参考 `chainmaker-sop/.harness/plans` 的按任务目录隔离方式，并确认采用以下调整：

1. 每个阶段独立维护本阶段目录下的 `MANIFEST.md`，不再维护全局大 Manifest；
2. 新阶段目录名改为 `YYYY-MM-DD_<topic-slug>`（可读主题）；Stage ID 仍保留在文档与索引中；
3. 新增项目级 `.project-execution/project-management/STAGES.md` 作为阶段/任务索引（Stage ID、主题、目录、状态、基线、Manifest 路径）；
4. 阶段验收通过并基线冻结后，阶段目录与 `MANIFEST.md` 只读归档，不再追加新任务。

## 2. 用户决定内容

用户在对话中确认按上述方案修改 Project Execution Skill 并迁移 Workbench 治理产物。

## 3. 授权范围与执行内容（L2-DOC）

允许且实际执行：

- 将原 `DELIVERABLE_MANIFEST.md`（拆分前 SHA-256 `d86860826dc5b8e0bbcd7c3bcc7926ededdea090a8dedcd43480801a2d2c0f7e`，共 1046 行）按阶段原样拆分：
  - Stage 10.1（原第 1–878 行，内容原样保留）→ `.project-execution/stages/stage10/stage10-1/MANIFEST.md`；
  - Stage 11.1（原第 879–1046 行）→ `.project-execution/stages/2026-12-24_pet-ui-redesign/MANIFEST.md`；
- Stage 11.1 目录由 `.project-execution/stages/stage11/stage11-1/` 重命名为 `.project-execution/stages/2026-12-24_pet-ui-redesign/`，并同步更新 `DEL-033`、`DEL-035` 与 Manifest 中的路径引用，重新计算并核验对应文件哈希；
- 新增 `.project-execution/project-management/STAGES.md` 阶段索引；
- 原 `.project-execution/project-management/DELIVERABLE_MANIFEST.md` 保留为拆分说明与索引指针（避免既有引用断链）；
- 新增本 Decision Record（`DEL-038`）并登记到 Stage 11.1 `MANIFEST.md`。

明确排除：

- 不修改 Stage 10.1 已冻结基线产物内容（仅原样拆出 Manifest 段落，旧路径保持不变）；
- 不修改业务代码、测试资产、配置、`CHANGELOG.md`、遗留 `docs/` 与 `frontend/src/pet2d/docs/`；
- 不修改 `BASELINE.md`（保持冻结哈希；其引用的旧 Manifest 路径由保留的指针文件解析）；
- 不执行 Commit、Push、部署、验收、基线冻结或新实施授权。

## 4. 结论

阶段/任务隔离结构正式生效：后续阶段使用独立 `YYYY-MM-DD_<topic-slug>/` 目录与本阶段 `MANIFEST.md`，并更新 `STAGES.md` 索引；已验收并基线冻结的阶段只读归档。

---
name: sitefactory-pipeline-contract
description: SiteFactory 自动建站流水线的运行契约：pipeline 生成 plan+task DAG，PipelineRunner 按 task_key 依赖推进任务，执行器必须复用已有任务行并用 Checks（命令）而非 Acceptance（散文）作为门禁。
type: decision
---

## Why

首次真实端到端验证中暴露了四个执行器缺陷：①`ExecuteTask` 每次执行都 `CreateTask` 新行，同一 task_key 重复执行 20+ 次，原 pending 行永远不动，依赖判断失真；②服务重启后遗留 `running` 行无人回收，流水线永久停摆；③把 Acceptance 散文（"The selected framework…are explicit."）当命令执行导致任务误判失败；④Pi 偶尔把 `commands_run` 输出为字符串数组导致 JSON 解析失败。修复后真实跑通了 9 任务 DAG 全部 done。

## How to apply

- `PipelineRunner.advanceProject`：每项目同一时刻只跑一个任务；`running` 阻塞推进；`failed`/`blocked`/`cancelled` 任务会被重试（failed 可再选）但 `cancelled`/`blocked` 停线；tick 先 `RecoverStaleRunningTasks`（默认 1h stale 阈值）回收重启遗留的 running 行。
- `ExecuteTask`：`spec.ID > 0` 时必须 `GetTask` 复用并 `UpdateTask` 原行；只有 ad-hoc 任务才 `CreateTask`。
- 任务文件语义：`## Acceptance` 是散文验收标准（由 skill 审查）；`## Checks` 才是可执行命令（进命令白名单执行）。planner 用 `normalizeCommands(blueprint.Acceptance)` 从蓝图 Acceptance 提取命令渲染 Checks。
- `parseExecutionResult` 对 `commands_run` 兼容对象与纯字符串两种形状。
- Pi 单次 prompt 超时 `promptTimeout`（默认 25m 上限 30m），executor ctx 覆盖全部重试（TimeoutPerTask = promptTimeout×4）。
- 端到端耗时参考：9 任务 DAG（含真实 Astro 建站、85 个测试、Playwright 冒烟）约 4 小时；QA 产 PASS_WITH_WARNINGS 报告。

## Related

[[sitefactory-pi-task-contract]] [[open-source-pi-platform-scope]]

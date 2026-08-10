# PLAN-001：统一项目变更交付合同

## 目标与范围

把 `workflows/project-change-delivery.md` 与 `NOTES.md` 确认的 Fast / Standard 变更循环落实到 AutoGo 的共同规范资源、Codex / Claude Code 投影、相关 Skills、校验器、测试和用户文档。

范围不包括新增英文 locale、改变安装 CLI 或执行 merge、rebase、push、PR；现有外部资源迁移改动保持原 owner，不在本 Plan 中重写其无关部分。

## Phase 1：统一全局运行合同

- [x] 1.1 消解 `AGENTS-draft.md` 与 workflow 的旧风险等级和状态语义冲突
- [x] 1.2 使共同规范资源及 Codex / Claude Code 投影使用同一份当前合同

## Phase 2：收敛局部能力合同

- [x] 2.1 使 Intake、Plan、Review、Continue 和 Close Skills 服从 Standard 主循环
- [x] 2.2 使 Implement、Investigate、TDD、E2E、Deploy 等 Skills 按实际风险信号和局部触发工作

## Phase 3：建立语义回归门禁

- [x] 3.1 更新 Harness 校验器以拒绝 R0–R3、可选正式 Plan 和错误失败路由
- [x] 3.2 更新 Go 资源测试与安装验收以覆盖 Fast、Standard、Reconcile、状态和双 Agent 一致性
- [x] 3.3 同步 `pack.json` 资源摘要与用户文档

## Phase 4：验证与收口

- [x] 4.1 运行定向校验并修复发现的不一致
- [x] 4.2 运行完整验证并完成 Change Review
- [x] 4.3 对账 Progress、Diff 和 Git；能安全隔离时创建原子 Commit

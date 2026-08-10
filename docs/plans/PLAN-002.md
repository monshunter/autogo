# PLAN-002：收敛 Skill 发现与正文职责

## 目标与范围

把 AutoGo 全部 Skills 的必要使用条件收敛到 frontmatter `description`，删除只有 Skill 加载后才可见的正文“触发条件”章节，并同步严格校验、资源摘要与相关测试。

范围不包括改变 Skill 执行步骤、重构 Harness 安装拓扑、修改英文 locale，或执行 merge、rebase、push、PR；现有工作树中的其他 Harness 迁移改动保持原 owner。

## Phase 1：建立发现契约

- [x] 1.1 盘点全部 Skill 的正文触发条件与现有 description 覆盖差异
- [x] 1.2 明确 description 与正文的职责边界并通过 Plan Review

## Phase 2：收敛 Skill 内容

- [x] 2.1 将加载前必须可见的使用条件和排除边界整合到各 Skill description
- [x] 2.2 删除正文“触发条件”章节并保留触发后仍有执行价值的约束

## Phase 3：更新回归门禁

- [x] 3.1 更新 Harness 校验器与资源测试，拒绝正文触发条件章节和缺少使用语境的 description
- [x] 3.2 同步资源摘要及受影响的安装验收预期

## Phase 4：验证与收口

- [x] 4.1 运行 Skill 定向校验并修复发现的不一致
- [x] 4.2 运行完整验证并完成 Change Review
- [x] 4.3 对账 Progress、Diff 和 Git；能安全隔离时创建原子 Commit

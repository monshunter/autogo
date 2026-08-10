# PLAN-003：补充 Standard 主循环与 Skill 路由图

## 目标与范围

在 AutoGo 根运行合同中保留 `Observe → Understand → Decide → Act → Verify → Reconcile → Close` 内层工程循环，并补充符合当前 Fast / Standard、正式 Plan、Review、Reconcile、Deploy 和 Close 语义的精简 Skill graph。

范围包括共同 `root-contract.md`、根 `AGENTS.md` 投影、README、SPEC、Harness 说明、校验器、资源摘要和相关测试；不恢复旧 graph 的可选正式 Plan、Fast 调用 Intake/Close、Evidence 写入 Progress 或固定局部 Skill 触发判断，也不修改各 Skill 的当前执行合同。用户实际运行 `make install` 证明整文件投影一致性是本 Plan 的强制验收，因此 Reconcile 以本轮生效的根 `AGENTS.md` 为当前合同，将共同资源恢复为除 Host Adapter token 外的同一正文。

## Phase 1：补充根合同

- [x] 1.1 对账共同根合同与当前 `AGENTS.md`，锁定本次 graph 一致性边界并保留无关 dirty 差异
- [x] 1.2 增加内层工程循环和只表达强制主干、能力分组、失败回流的精简 Skill graph

## Phase 2：同步消费者

- [x] 2.1 更新根 `AGENTS.md` 的 graph 片段并与共同资源保持一致
- [x] 2.2 对账 README、SPEC 与 Harness 说明中的 Skill graph owner 和边界

## Phase 3：建立回归门禁

- [x] 3.1 更新 Harness 校验器以要求当前 graph 关键节点并拒绝旧可选 Plan / 错误 Fast 路由
- [x] 3.2 更新资源测试、安装验收和 `pack.json` 摘要

## Phase 4：验证与收口

- [x] 4.1 运行定向验证并修复发现的不一致
- [x] 4.2 Reconcile 共同 `root-contract.md` 与根 `AGENTS.md` 的整文件投影
- [x] 4.3 直接运行 `make install`、完整验证并重新完成 Change Review
- [x] 4.4 对账 Progress、Diff 和 Git；能安全隔离时创建原子 Commit

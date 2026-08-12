# REVIEW-031：根治理文件覆盖安装 Plan Review

## 审查对象

- Objective：`OBJ-012`
- 父 Plan：[PLAN-012](../plans/PLAN-012.md)
- 当前产品合同：[SPEC.md](../../SPEC.md)
- 当前实现：`harness/pack.json`、`internal/install/` 与 `Makefile`

## 审查范围

检查 Plan 是否完整覆盖用户明确要求的语义：`autogo -i` 直接替换所选 Agent 的根 `AGENTS.md` 或 `CLAUDE.md`，不再把 `ROOT-CONTRACT` 追加到既有内容末尾；同时保持用户当前 `root-contract.md` 变更、docs 混合所有权文件、project seed 和未选择 Agent 的根文件不变。

## 结论

PASS

## 事实 owner

- [SPEC.md](../../SPEC.md) 继续拥有资源类型、安装生命周期、Manifest 与验收合同，不需要新建独立 Spec 或 Design。
- `harness/pack.json` 应把 `ROOT-CONTRACT` 从 block 改为完整管理文件；`root-contract.md` 正文仍是唯一内容 owner，且本 Plan 不修改该文件。
- 安装 Manifest 需要继续接受上一版记录的根 `ROOT-CONTRACT` block，使升级安装可以收敛为完整文件所有权。

## 发现

- Plan 先固定合同和失败回归，再修改资源与迁移，最后执行黑盒验收，顺序成立。
- 整文件替换会删除根治理文件中的项目自有内容，但该破坏性语义已由用户原请求明确决定，不需要额外 Human Gate。
- docs 治理文件和 `docs/README.md` 仍是混合所有权边界，不能随根文件一起改为整文件覆盖。
- Codex 与 Claude Code 使用同一资源正文但不同目标路径；测试必须覆盖两种 Adapter，并证明安装一个 Agent 不改写另一个 Agent 的根文件。
- 现有资源结构测试、旧 Manifest 测试、事务失败测试和 acceptance 都含 `ROOT-CONTRACT` block 假设，应在实现时按新的事实 owner 对账，不能只改资源声明。
- 每个 Phase Item 都是单次可领取的结果，没有写入执行日志、实现细节或额外状态。

## 下一路由

进入 Phase 1，使用 `autogo-tdd` 先建立当前实现必然失败的已有根文件覆盖测试，再更新产品合同；若发现迁移需要改变 docs block 或另一 Agent 所有权，回到 Plan 修订并重新 Review。

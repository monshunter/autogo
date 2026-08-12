# PLAN-012：修正根治理文件覆盖安装语义

## 目标与范围

让 `autogo -i` 把所选 Agent 的根 `AGENTS.md` 或 `CLAUDE.md` 作为 AutoGo 管理的完整文件，路径已存在时直接替换为当前 `ROOT-CONTRACT`，不再把托管区块追加到项目内容末尾。

范围包含资源声明、安装与 Manifest 迁移语义、产品文档、定向测试和黑盒安装验收。保留当前 `root-contract.md` 正文变更，不修改其内容；docs 治理文件与 `docs/README.md` 继续使用 managed block，project seed 与未选择 Agent 的根治理文件继续保持现有边界；不修改用户个人全局 Harness，不执行 merge、rebase、push 或 PR。

## Phase 1：固定根治理文件契约

- [x] 1.1 对齐完整文件所有权、旧托管区块迁移和双 Agent 隔离的产品合同
- [x] 1.2 建立可复现末尾追加缺陷的失败测试

## Phase 2：实现覆盖安装

- [x] 2.1 使所选 Agent 的根治理文件按完整管理文件收敛到当前资源
- [x] 2.2 保持旧 Manifest 可迁移且其他混合所有权文件继续保留区块外内容

## Phase 3：验证与收口

- [x] 3.1 完成定向回归与完整黑盒安装验收
- [x] 3.2 完成 Change Review、Progress 对账与原子 Commit

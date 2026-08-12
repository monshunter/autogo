# PLAN-009：实现 Spec 与 Design 生命周期 Harness

## 目标与范围

根据 [Spec 与 Design 生命周期 workflow](../../workflows/spec-design-lifecycle.md)，把长期 `Boundary ID` owner、Spec/Design 正交四态决策、默认 `UPDATE`、多目标矩阵、触碰即迁移和 strict close 机械合同落实到发行 Harness、参考资料、产品合同与验收。

范围包含发行根合同、相关 Skills、关闭校验脚本、参考样例、workspace 规则、产品文档、资源测试和 Codex / Claude Code 隔离安装验收；不批量迁移未触碰的历史文档，不修改仓库根 `AGENTS.md` 或用户个人全局 Harness，也不执行 merge、rebase、push 或 PR。

## Phase 1：统一长期 owner 合同

- [x] 1.1 对账长期 Spec owner，并统一根合同与相关 Skills 的四态决策语义
- [x] 1.2 同步参考样例、workspace 规则和产品合同的稳定身份与迁移边界

## Phase 2：建立机械关闭门禁

- [x] 2.1 使 strict close 校验决策矩阵、Git 基线、身份、Diff、active 唯一性和替代关系
- [x] 2.2 覆盖四态、多目标、重复 owner、旧文档收编、superseded 和历史 audit 正反例

## Phase 3：验证与收口

- [x] 3.1 验证资源结构、产品测试和 Codex / Claude Code 隔离安装投影
- [x] 3.2 完成 Change Review、Session Review、Journal、Progress、strict close 与原子 Commit 前对账

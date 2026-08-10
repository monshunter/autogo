# REVIEW-008：根合同整文件投影 Reconcile Plan Review

## 审查对象

- Objective：`OBJ-003`
- revision：`docs/plans/PLAN-003.md` 接受用户 `make install` 失败后的 Reconcile 修订
- 父 Plan：[PLAN-003](../plans/PLAN-003.md)

## 审查范围

检查用户当前门禁证明整文件投影漂移会阻断 `make install` 后，Plan 是否选择了明确的事实 owner、最小修复和可复核验收，而不是继续以隔离验证替代原工作树结果。

## 结论

PASS

## 发现

- `TestRepositoryAgentsFileProjectsRootContract` 是 `make install → resource-check` 的强制门禁，不能降级为不影响完成的 note；`REVIEW-007` 的收口结论已被当前失败否定。
- 本轮实际生效且由用户再次提供的根 `AGENTS.md` 是当前运行合同；共同 `root-contract.md` 应只用 `{{INSTRUCTIONS_FILE}}` 替代 Host 文件名，不保留另一套 graph 外正文。
- 修复只涉及共同根合同正文与对应摘要；新增 graph、Skills、校验器和其他既有改动不需要重写。
- 验收必须在原工作树直接运行 `make install` 和完整门禁，不能再用隔离副本替代。

## 下一路由

将当前根 `AGENTS.md` 机械反投影到共同 `root-contract.md`，更新摘要，直接重跑用户失败的命令并完成新的 Change Review。

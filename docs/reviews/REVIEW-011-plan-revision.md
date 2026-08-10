# REVIEW-011：移除无效资源 checksum 与综合校验入口 Plan Revision Review

## 审查对象

- Objective：`OBJ-004`
- revision：`docs/plans/PLAN-004.md` 投影对账范围修订
- 父 Plan：[PLAN-004](../plans/PLAN-004.md)

## 审查范围

检查删除资源 checksum 后，`make install` 继续执行并暴露的共同根合同投影漂移是否属于当前成功标准，以及 Plan 是否将其限制为机械对账而非删除独立语义门禁。

## 结论

PASS

## 发现

- 原 checksum 失败消除后，`TestRepositoryAgentsFileProjectsRootContract` 报告共同 `ROOT-CONTRACT` 与仓库当前 `AGENTS.md` 不一致；若不处理，用户要求复跑的 `make install` 仍无法完成。
- 该测试验证发行给目标项目的根合同与 AutoGo 仓库自身合同一致，不依赖摘要，也不应随 `make verify` 或 checksum 删除。
- 修订只允许将共同资源机械对账为当前仓库 `AGENTS.md` 的 Host Adapter 投影，不扩大到修改 graph、Skills 或其他工程语义。
- 其余 Phase、结构安全校验和安装生命周期边界不变。

## 下一路由

完成 schema 2 旧 `catalog_digest` 兼容测试，然后重新执行定向测试、直接安装和各独立发布检查。

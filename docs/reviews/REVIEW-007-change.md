# REVIEW-007：补充 Standard 主循环与 Skill 路由图 Change Review

## 审查对象

- Objective：`OBJ-003`
- Plan：[PLAN-003](../plans/PLAN-003.md)
- 范围：共同根合同与根 `AGENTS.md` 的 graph 片段、README、SPEC、Harness 说明、校验器、资源摘要和相关测试

## 审查范围

检查新增 graph 是否符合当前 Fast / Standard、正式 Plan、Review、Reconcile、Deploy、Close 和多 Plan 语义，是否保持 Skill description 的局部触发 owner，并区分本次结果与既有 graph 外投影漂移。

## 结论

PASS_WITH_NOTES

## 发现

- 内层 `Observe → Understand → Decide → Act → Verify → Reconcile → Close` 被明确限定为执行纪律，不建立第二状态机，也不要求调用全部 Skills。
- Fast 分支不经过 Intake 或 Close；条件失效后才保留 Evidence 升级 Standard。
- Standard 固定经过 `autogo-change-intake`、正式 Plan、`autogo-plan-review`、所需能力、`autogo-change-review` 和 `autogo-change-close`；Plan Review 与 Change Review 的失败分别返回真实 owner。
- Investigation、Spec、Design、Implement、TDD、Env 与 E2E 只作为能力分组出现，具体调用仍由各 Skill frontmatter `description` 和当前事实决定。
- Deploy 位于 Change Review PASS 之后并包含预检、Human Gate 与部署后验证；失败进入 Reconcile，不以命令退出码直接关闭 Plan。
- README、SPEC 与 Harness 说明已使用同一 graph owner 边界；校验器、资源测试、安装验收和 `pack.json` 摘要已同步。

## Evidence

- graph 片段直接 Diff：共同 `root-contract.md` 与根 `AGENTS.md` 一致。
- graph 定向资源测试、完整 `internal/install` 测试、JSON / Python 语法检查与 `git diff --check`：PASS。
- 负向测试把 `autogo-plan-write` 改回“需要正式 Plan?”后，严格校验以 `ROOT_RETIRED_WORKFLOW` 拒绝。
- 隔离副本中将共同根合同机械投影为 `AGENTS.md` 后运行 `make verify`：PASS；覆盖全部 Go 测试、race、vet、四平台构建、双 Agent 黑盒安装、重装保护和严格 Harness 校验，Codex / Claude Code 均为 `0 errors, 0 warnings`。

## Notes

- 原工作树的 `go test ./internal/resources ./internal/install` 仍因既有 `TestRepositoryAgentsFileProjectsRootContract` 失败：共同 `root-contract.md` 有未投影到根 `AGENTS.md` 的 graph 外“系统思维”章节。该差异早于本 Objective，来源和去留未获授权，本次只新增并验证独立的 graph 片段投影测试，没有删除或发布无关内容。
- 根 `PROGRESS.md` 样例区后的既有字符 `z` 不属于本 Objective，保持不动。
- 当前分支在本 Objective 前已有大量且与本次文件重叠的 Harness 改动，无法安全隔离本次原子 Commit；不暂存、不提交、不 stash、不 reset。

## 下一路由

关闭 `PLAN-003` 并更新 `PROGRESS.md`；向用户交付 graph、验证边界和保留的整文件投影 note。

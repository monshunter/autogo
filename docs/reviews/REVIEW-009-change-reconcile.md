# REVIEW-009：根合同整文件投影 Reconcile Change Review

## 审查对象

- Objective：`OBJ-003`
- Plan：[PLAN-003](../plans/PLAN-003.md)
- 失败 Evidence：用户直接运行 `make install` 时 `TestRepositoryAgentsFileProjectsRootContract` 失败
- Reconcile 范围：共同 `root-contract.md`、根 `AGENTS.md` 投影、`pack.json` 摘要和原工作树完整门禁

## 审查范围

检查本次修复是否真正消除阻断 `make install` 的整文件投影漂移，是否保留新增 Skill graph 与当前 Trigger / Fast / Standard 语义，并以原工作树当前结果替代上一轮隔离验证结论。

## 结论

PASS_WITH_NOTES

## 发现

- 上一份 `REVIEW-007` 把强制资源门禁失败当作 graph 外 note 后关闭 Plan，结论不成立；用户当前失败已触发同一 Objective 的 Reconcile。
- 本轮以实际生效且由用户再次提供的根 `AGENTS.md` 为当前合同，将共同 `root-contract.md` 恢复为只含 `{{INSTRUCTIONS_FILE}}` Host Adapter 差异的同一正文；此前未投影的“系统思维”平行正文不再保留。
- 新增内层工程循环和精简 Skill graph 完整保留；Fast、正式 Plan、Plan Review、Change Review、Deploy、Reconcile、Close 和多 Plan 语义未改变。
- `harness/pack.json` 已使用修复后共同根合同的 SHA-256，资源加载与安装不再报告摘要或投影错误。

## Evidence

- 整文件 `diff`：共同 `root-contract.md` 替换 Host token 后与根 `AGENTS.md` 无差异。
- 原工作树 `make install`：PASS；安装二进制为 `/Users/tanzhangyu/go/bin/autogo`，Harness 为 `/Users/tanzhangyu/.autogo/harness`。
- 原工作树 `make verify`：PASS；覆盖 gofmt、全部 Go 测试、race、vet、四平台构建、Codex / Claude Code 黑盒安装、重装保护、严格 Harness 校验和 `git diff --check`。
- Codex / Claude Code 严格校验：均为 `Harness validation: 0 errors, 0 warnings`。

## Notes

- 当前分支在本 Objective 前已有大量且与本次文件重叠的 Harness 改动，仍无法安全隔离本次原子 Commit；本次不暂存、不提交、不 stash、不 reset。
- 根 `PROGRESS.md` 样例区后的既有字符 `z` 不属于本 Objective，保持不动。

## 下一路由

重新关闭 `PLAN-003`、更新 `PROGRESS.md`，并以本 Review 和原工作树当前门禁作为最终 Evidence。

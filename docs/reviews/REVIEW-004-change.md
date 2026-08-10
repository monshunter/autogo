# REVIEW-004：收敛 Skill 发现与正文职责 Change Review

## 审查对象

- Objective：`OBJ-002`
- Plan：[PLAN-002](../plans/PLAN-002.md)
- 范围：24 个 Skill 的 frontmatter 与正文、Harness 校验器、资源测试、安装负向测试、资源摘要和说明文档

## 审查范围

检查所有加载前使用条件是否只由 `name` / `description` 提供，命中后的正文是否保留完整执行合同，以及校验器、测试和安装产物能否拒绝正文触发章节与缺少使用语境的 description。

## 结论

PASS_WITH_NOTES

## 发现

- 24 个 Skill 均已删除独立 `## 触发条件` 章节；必要使用场景、排除条件和授权边界已进入 frontmatter `description`。
- 正文仍保留输入、输出、副作用、Human Gate、执行、验证和失败恢复；`autogo-harness-evolve` 与 `autogo-doc-index` 额外明确了未授权时只读报告、不写文件的边界。
- 严格校验新增 `SKILL_TRIGGER_SECTION` 与 `SKILL_DESCRIPTION_CONTEXT`，Go 资源测试和 Codex / Claude Code 安装测试覆盖正向及负向场景。
- 独立前向检查仅凭 metadata 正确路由 7 个典型请求；首轮发现的两处授权歧义修订后复查为 PASS。

## Evidence

- 24 个 Skill 的 `quick_validate.py`：PASS；正文 `## 触发条件` 数量为 0。
- 本次涉及的 24 个 `SKILL.md`、Harness README 和校验脚本与 `harness/pack.json` 摘要一致。
- 原工作树：定向资源测试曾 PASS；`gofmt`、`git diff --check` 和本次范围静态对账 PASS。
- 隔离副本中仅用当前根 `AGENTS.md` 替换既有漂移的 `root-contract.md` 后，`go test ./...`、`go test -race ./...`、`go vet ./...`、四平台构建和完整黑盒安装验收 PASS；Codex / Claude Code 均为 `Harness validation: 0 errors, 0 warnings`。

## Notes

- 原工作树直接运行 `make verify` 为 FAIL：既有 `harness/locales/zh-CN/blocks/root-contract.md` 缺少测试要求的 `Fast 不创建 Objective`，且与根 `AGENTS.md` 投影不一致。该漂移早于本 Objective 且不属于本次 Skill 发现职责变更，因此未擅自覆盖；隔离验证只用于证明本次 Diff，不代表原工作树全量门禁已通过。
- 当前分支在本 Objective 前已有大量且与本次文件重叠的 Harness 迁移改动，无法安全隔离原子 Commit；本次不暂存、不提交、不 stash、不 reset。

## 下一路由

关闭 `PLAN-002` 并交付；根合同投影漂移应作为独立 Objective 对账。

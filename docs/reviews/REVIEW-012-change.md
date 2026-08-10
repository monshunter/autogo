# REVIEW-012：移除无效资源 checksum 与综合校验入口 Change Review

## 审查对象

- Objective：`OBJ-004`
- 父 Plan：[PLAN-004](../plans/PLAN-004.md)
- 范围：Makefile、资源 catalog 与加载器、安装 Manifest、测试、README、SPEC、项目上下文样例和共同根合同投影

## 结论

PASS

## 范围与契约

- `make verify` 已从 `.PHONY` 和 Makefile 规则中删除；`make -n verify` 返回 `No rule to make target 'verify'`。
- `harness/pack.json` 的 66 个资源条目均不再声明 `digests`，加载器不再计算或比对资源正文 checksum；资源正文文件是唯一内容 owner。
- `Catalog.Digest` 和项目 Manifest 的 `catalog_digest` 已删除；带旧 `catalog_digest` 的 schema 2 Manifest 可被重装读取，并在新 Manifest 中移除该字段。
- 项目 Manifest 的 `managed_files` 和 `managed_blocks` 内容哈希保持不变，继续保护本地修改、冲突处理和安全迁移。
- 路径逃逸、普通文件类型、symlink、重复 ID/目标、未登记文件、缺失资源、locale 和严格 JSON 校验保持不变。
- 共同 `ROOT-CONTRACT` 已重新与当前仓库 `AGENTS.md` 机械投影一致；该语义门禁没有被 checksum 清理削弱。

## Evidence

- `make install`：PASS；安装二进制到 `/Users/tanzhangyu/go/bin/autogo`，Harness 到 `/Users/tanzhangyu/.autogo/harness`。
- 定向测试：`go test -count=1 ./internal/resources ./internal/install ./internal/cli` PASS；新增正文免摘要加载与旧 `catalog_digest` 清理回归。
- 独立发布检查：`make format-check`、`make test`、`make race`、`make vet`、`make cross-build`、`make acceptance`、`git diff --check` 全部 PASS。
- 黑盒 acceptance：默认 Codex、Claude Code、双 Agent 共存、重装保护、dry-run、非法 Agent/locale/缺失资源拒绝均 PASS；两种 Agent 严格 Harness 校验均为 `0 errors, 0 warnings`。
- 资源清单审计：`resources=66`、`entries_with_digests=0`；当前 Go 资源模型和加载器无 `CatalogDigest`、`catalog.Digest` 或 `checksum mismatch` 路径。

## Reconcile

- 首轮并行独立检查时，acceptance 正在重建 `temp/`，与同时遍历 `./...` 的 test、race 和 vet 发生瞬时目录竞争；acceptance 完成后按顺序重新执行，三项均 PASS。该失败条件已通过调整验证顺序消除，不属于产品缺陷。
- 当前分支在本 Objective 前已有大量且与本次文件重叠的 Harness、安装器、测试和文档改动，无法安全隔离一个只包含 OBJ-004 的原子 Commit；本次不暂存、不提交、不 stash、不 reset。
- 历史 Review 中关于当时 `make verify` 的 PASS/FAIL 记录保持原样；当前 Makefile、README、SPEC 和 Harness 参考样例均不再提供该入口。

## 下一路由

关闭 `PLAN-004`，按 Plan 汇总 `OBJ-004` 为已完成。

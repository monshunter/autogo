# REVIEW-032：根治理文件覆盖安装 Change Review

## 审查对象

- Objective：`OBJ-012`
- 父 Plan：[PLAN-012](../plans/PLAN-012.md)
- 范围：资源声明、根文件投影、Manifest 迁移、产品文档、安装测试与黑盒 acceptance
- revision：`opt/simplify-harness-install` 当前完整任务 Diff，不包含用户现有 `root-contract.md` 变更

## 结论

PASS

## 正确性与边界

- `ROOT-CONTRACT` 已从 block 变为 `0644` 完整管理文件；`renderAssetRelative` 只把当前 Adapter 的 `InstructionsFile` 投影到项目根，Skills 和其他 file 仍进入原有 Agent 或 `.autogo/` 边界。
- 已有 `AGENTS.md` / `CLAUDE.md` 的全部旧内容、`ROOT-CONTRACT` marker 和 Claude legacy bridge 会被所选 Agent 的当前资源直接替换；未选择 Agent 的根文件保持不变。
- 当前 schema 3 与旧 schema 1/2 Manifest 仍接受上一版根 `ROOT-CONTRACT` block tombstone，安装完成后收敛为 `managed_files`，不残留根 block ownership。
- 已删除对旧 Claude bridge 的冗余预解析；即使旧 marker 不平衡，完整管理文件仍可按新合同直接收敛。
- `DOCS-CONTRACT` 与 `DOCS-README` 继续使用 managed block，区块外内容和文件权限保持不变；project seed、事务回滚、symlink 拒绝和双 Agent locale/owner 边界未改变。
- catalog 仍为 65 个资源，结构调整为 42 个 file、2 个 block、21 个 seed；SPEC、README 与发行 Harness 说明已同步。

## 当前 Evidence

- TDD Red：`TestInstallReplacesPreexistingRootInstructionsFile` 的 Codex / Claude 子用例在旧实现下均观察到原内容保留和 `ROOT-CONTRACT` marker 末尾追加。
- TDD Green：`go test ./internal/resources ./internal/install -count=1` PASS；覆盖已有根文件替换、两种 Adapter、当前/旧 Manifest 根 block 迁移、畸形 Claude bridge、docs 区块保护、幂等与回滚。
- `make format-check`、`make test`、`make race`、`make vet`、`make cross-build`：PASS。
- `make acceptance`：PASS；通过隔离安装二进制验证预置 Codex / Claude 根文件首次替换、Codex 二次覆盖、docs seed、双 Agent 共存、dry-run 与失败路径。
- 从 `HEAD` 导出的隔离树只应用本任务 Diff、明确排除 `harness/locales/zh-CN/blocks/root-contract.md` 后，`go test ./internal/resources ./internal/install -count=1` 与 `make acceptance` 再次 PASS，证明本次提交不依赖或改写用户 dirty 正文。
- `git diff --check` 与资源类型/目标断言 PASS；用户文件 SHA-256 始终为 `d0f4f3530bbfdcfdbf108ed2a0f25912881d86c88be5aab726c1f8126b66bac7`。

## 剩余边界

- 整文件替换会删除所选 Agent 根治理文件中的项目自有内容，这是用户明确要求的产品语义；docs 层仍可保存项目自有区块外规则。
- 本次只修改 AutoGo 源项目和隔离验收环境，没有覆盖安装用户个人 `~/.autogo` Harness，也没有执行 push、merge 或发布。

## 下一步

进入 `autogo-change-close`，只提交本 Objective 的文件，保留且不暂存用户现有 `root-contract.md` 变更。

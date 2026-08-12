# REVIEW-030：简化 Harness 安装与任务能力边界 Change Review

## 审查对象

- Objective：`OBJ-011`
- 父 Plan：[PLAN-011](../plans/PLAN-011.md)
- 范围：安装 CLI、Manifest、安装事务、发行资源、根合同、Skills、模板、workspace、产品与 workflow 文档及测试
- revision：`opt/simplify-harness-install` 当前完整 Diff

## 结论

PASS

## 正确性与边界

- `autogo -i` 对 AutoGo 管理文件执行覆盖，对 managed block 只替换区块正文，对 project seed 只执行 create-if-missing；三类 owner 没有混用。
- Manifest schema 3 只保存管理路径和区块名称。schema 1/2 兼容读取后升级，旧内容哈希不参与当前覆盖决策。
- 管理文件与托管区块写入后、Manifest 发布前执行安装结果验证；失败仍进入既有事务回滚。
- `--force`、partial/conflict 报告、Harness 自检 Skill 与 delivery trace 已从 CLI、发行包和直接测试 consumer 中移除；旧 Manifest 中的对应路径保留 tombstone，可在下一次安装安全退休。
- Journal、Session Review、Spec、Design、Scenario 与 Harness Evolution 改为按任务价值调用；Change Review 与 Close 不再检查 Harness 安装、固定 Skill 文案或无关元流程制品。
- 路径规范化、symlink/非普通文件拒绝、资源登记完整性、双 Agent locale 与共享 owner、project seed、区块外内容、文件权限和事务恢复边界保持不变。

## 当前 Evidence

- `go test -count=1 ./internal/resources ./internal/install ./internal/cli`：PASS；覆盖 schema 1/2 升级、管理文件覆盖、managed block 覆盖与区块外内容/权限保护、已退役资源清理。
- `make acceptance`：PASS；Codex 与 Claude Code 各安装 65 个资源、24 个 Skills、3 个 Python 脚本；schema 3 无 hash 字段；二次安装覆盖被修改的 Skill 与 managed block，并保留 seed、区块外内容和权限；双 Agent、dry-run 与失败路径成立。
- `make format-check`、`make test`、`make race`、`make vet`、`make cross-build`：PASS。
- 发行 ROOT-CONTRACT 与当前 `AGENTS.md` 除 `{{INSTRUCTIONS_FILE}}` token 外一致；`git diff --check`：PASS。

## 剩余边界

- 本 Plan 只修改 AutoGo 源项目，没有把新版本安装到 Askme；Askme 的实际更新应在发布或安装新 AutoGo 后单独验证。
- 旧 schema 的 checksum 解析只保留在历史布局迁移代码中，用于识别旧格式和安全迁移，不写入 schema 3，也不参与当前安装覆盖决策。

## 下一步

完成 Plan、Progress 与 Git 对账，在可安全隔离时创建一个原子 Commit。

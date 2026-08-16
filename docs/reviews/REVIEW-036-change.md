# REVIEW-036：裸 autogo 默认安装 Change Review

## 审查对象

- Objective：`OBJ-014`
- 父 Plan：[PLAN-014](../plans/PLAN-014.md)
- 范围：`internal/cli/cli.go`、`internal/cli/cli_test.go`、`README.md`、`SPEC.md`、`harness/locales/{zh-CN,en-US}/templates/{documents/operation.md,project/PROGRESS.md}`、`Makefile` acceptance
- revision：`feat/bare-command-install` 当前完整任务 Diff

## 结论

PASS

## 正确性与边界

- 裸 `autogo` 现在直接执行唯一安装/更新动作：`parse` 不再要求 `--install`，空参数解析成功且默认 `codex`/`zh-CN`/`.`；帮助文本首行为 `autogo [options] [target]`，Action 区标注 `(default)` 为安装/更新。
- `-i`/`--install` 保留为等价兼容别名：重复提供、未知选项、未知 Agent、多个位置参数、位置参数与 `--target` 同用等既有错误全部保留；`--help`/`--version` 单独使用规则未变。
- 安装、迁移、事务、Manifest、资源加载与双 Agent 共存逻辑零改动；`-i` 仅从“必需”降为“可选”，旧脚本与文档中的 `autogo -i` 调用继续可用。
- 产品文档与发行资源对账一致：`README.md` 全部示例、`SPEC.md` §5 命令形式与选项表、`AC-HAR-007`、两种 locale 的 `operation.md` 与 `PROGRESS.md` 模板中不再存在 `autogo -i` / `--install` 必需语义；历史 `PROGRESS.md` Objective 记录（OBJ-011/012）与历史 Review 不修改。
- `Makefile` acceptance 主路径全部改为裸 `autogo`（codex 首装、重装覆盖、coexist、dry-run、en-US、resource-root），并保留三条 `-i` 兼容路径（claude-code 首装、coexist 第二 Agent、cursor 拒绝）验证别名仍可用。

## 当前 Evidence

- `make format-check`、`go vet ./...`、`make race`、`go test ./...`：全部 PASS；新增 `TestParseBareInvocationDefaultsToInstall` 断言裸调用默认动作，`TestRunHelpShowsDefaultInstallAction` 断言新帮助文本。
- `make acceptance`：PASS（exit 0）；`temp/codex-project` 与 `temp/en-project` 安装结果中的 `PROGRESS.md` 与 `operation.md` 均为 `autogo` 新文案，zh-CN 与 en-US 对等。
- 手工冒烟：`./bin/autogo --help` 输出新用法；裸 `--dry-run` 与 `-i --dry-run` 对同一目标产生相同安装预览。
- `git diff --check`：PASS；`git status` 无未登记资源或残留文件（`temp/` 不入库）。

## 剩余边界

- `-i` 兼容别名是保留选择而非删除：本 Objective 只要求裸调用可用，未要求移除旧旗标；如后续需要彻底删除 `-i`，属于新的独立变更。
- 本次只修改 AutoGo 源项目，未覆盖安装用户个人 `~/.autogo` Harness，未执行 push、merge 或发布。

## 下一步

进入 `autogo-change-close`：勾选 PLAN-014 全部 Item、更新 PROGRESS.md 汇总并创建单一工程意图的原子 Commit。

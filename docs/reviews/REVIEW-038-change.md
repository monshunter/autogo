# REVIEW-038：彻底移除 -i/--install 旗标 Change Review

## 审查对象

- Objective：`OBJ-015`
- 父 Plan：[PLAN-015](../plans/PLAN-015.md)
- 范围：`internal/cli/cli.go`、`internal/cli/cli_test.go`、`README.md`、`SPEC.md`、`harness/locales/{zh-CN,en-US}` 模板复核、`Makefile` acceptance
- revision：`feat/remove-install-flag` 当前完整任务 Diff（基于 OBJ-014 的 `feat/bare-command-install`）

## 结论

PASS

## 正确性与边界

- `-i`/`--install` 解析分支与 `options.install` 字段已彻底删除；`-i`/`--install` 自然落入 `unknown option` 错误分支，退出码 2，无新增特判或兼容路径。
- 裸 `autogo` 仍是唯一命令形式：空参数解析成功且默认 `codex`/`zh-CN`/`.`，帮助文本 Action 区只保留 `(default) 安装或更新 Harness`，不再包含 `-i, --install` 行。
- `--help`/`--version` 单独使用规则不变（`-i` 已从“与 help 冲突”集合中自然消失，因字段已删除）。
- 安装、迁移、事务、Manifest、资源加载与双 Agent 共存逻辑零改动；OBJ-014 的裸调用默认动作全部保留。
- 产品文档与发行资源零残留：`README.md` 删除“等价兼容别名”句；`SPEC.md` §5.1 命令形式说明与 §5.2 选项表删除 `-i`/`--install` 行；两种 locale 的发行模板在 OBJ-014 已改为裸 `autogo`，本次复核确认无 `-i`/`--install` 引用。
- `Makefile` acceptance 中全部 `-i` 调用移除，新增两条 `-i`/`--install` 被拒绝的黑盒断言；历史 `PROGRESS.md` OBJ-014 记录与历史 Review 不回填改写，仅新增 OBJ-015 记录。

## 当前 Evidence

- `make format-check`、`go vet ./...`、`make race`、`go test ./...`：全部 PASS；新增 `TestParseRejectsInstallFlagAsUnknownOption` 与 `TestRunRejectsInstallFlag`（exit 2 + `unknown option`），帮助文本负向断言确认无 `-i, --install`。
- `make acceptance`：PASS（exit 0）；两条新拒绝断言（`autogo -i`、`autogo --install` 均非零退出）与全部裸调用安装路径通过。
- 手工冒烟：`./bin/autogo --dry-run --target …` 正常输出安装预览；`./bin/autogo -i` 与 `./bin/autogo --install` 均输出 `ERROR: unknown option: -i/--install` 且 exit 2。
- `git diff --check`：PASS；`git status` 无未登记资源或残留文件（`temp/` 不入库）。

## 剩余边界

- 破坏性影响已由用户原话“移除 -i 命令，不用兼容”明确决定：旧脚本与文档中遗留的 `autogo -i` 调用将以 `unknown option` 失败，这是预期行为。
- 本次只修改 AutoGo 源项目，未覆盖安装用户个人 `~/.autogo` Harness，未执行 push、merge 或发布。

## 下一步

进入 `autogo-change-close`：勾选 PLAN-015 全部 Item、更新 PROGRESS.md 汇总并创建单一工程意图的原子 Commit。

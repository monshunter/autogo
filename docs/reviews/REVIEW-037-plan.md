# REVIEW-037：彻底移除 -i/--install 旗标 Plan Review

## 审查对象

- Objective：`OBJ-015`
- 父 Plan：[PLAN-015](../plans/PLAN-015.md)
- 当前产品合同：[SPEC.md](../../SPEC.md) §5 CLI 合同（含 OBJ-014 后“兼容别名”表述）
- 当前实现：`internal/cli/cli.go`、`internal/cli/cli_test.go`、`README.md`、`harness/locales/{zh-CN,en-US}`、`Makefile`

## 审查范围

检查 Plan 是否完整覆盖用户原话“移除 -i 命令，不用兼容”：`-i`/`--install` 从“可选兼容别名”进一步彻底删除，裸 `autogo` 是唯一命令形式，`-i`/`--install` 一律按未知选项拒绝；CLI 帮助、定向测试、产品文档、两种 locale 的发行模板与黑盒验收同步，不改变安装/迁移/事务/资源加载语义。

## 结论

PASS

## 事实 owner

- [SPEC.md](../../SPEC.md) §5 继续拥有 CLI 合同，本 Plan 将其 §5.1 命令形式与 §5.2 选项表改为无旗标形态。
- `internal/cli` 是唯一行为 owner：删除 `-i`/`--install` 解析分支与 `install` 字段后，`-i`/`--install` 自然落入 `unknown option` 错误分支，无新增特判。
- `harness/locales/{zh-CN,en-US}/templates/` 是发行模板 owner：OBJ-014 已把模板改为裸 `autogo`，本 Plan 只需复核零残留。
- `Makefile` acceptance 是黑盒验收 owner：移除全部 `-i` 调用并新增 `-i` 被拒绝断言。

## 发现

- Plan 先移除 CLI 旗标与定向测试，再同步文档与模板，最后黑盒验收并收口，顺序成立。
- “移除、不用兼容”是用户原话的直接要求，破坏性（旧脚本中的 `autogo -i` 将失败）已由用户明确决定，无需额外 Human Gate。
- `-i`/`--install` 删除后必须确认落入未知选项错误路径（退出码 2），且帮助文本、README、SPEC 选项表、模板与 acceptance 五处零残留，缺一即出现漂移。
- 历史 `PROGRESS.md` OBJ-014 记录与历史 Review 不回填改写，只新增 OBJ-015 记录。
- 每个 Phase Item 都是单次可领取的结果，没有写入执行日志或实现细节。

## 下一路由

进入 Phase 1，使用 `autogo-tdd` 先改写 `internal/cli` 定向测试建立“`-i` 被拒绝”契约，再删除解析分支与帮助文本；若发现删除后与其他错误分支冲突，回到 Plan 修订并重新 Review。

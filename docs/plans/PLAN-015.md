# PLAN-015：彻底移除 -i/--install 旗标

## 目标与范围

按用户原话“移除 -i 命令，不用兼容”，彻底删除 `-i`/`--install` 旗标：裸 `autogo` 是唯一命令形式，`-i`/`--install` 一律按未知选项拒绝；同步更新 CLI 帮助、定向测试、产品文档、两种 locale 的发行模板与黑盒验收。

范围包含 `internal/cli` 的用法文本与参数解析、`internal/cli` 定向测试、`README.md`、`SPEC.md` 的 CLI 合同、`harness/locales/zh-CN` 与 `harness/locales/en-US` 发行模板、`Makefile` acceptance。这是对 OBJ-014“保留兼容别名”设计的用户决定修订：安装、迁移、事务、Manifest 与资源加载逻辑不变；历史 `PROGRESS.md` Objective 记录（OBJ-014）与历史 Review 不回填改写；不修改用户个人全局 Harness，不执行 merge、rebase、push 或 PR。

## Phase 1：移除 CLI 旗标与定向测试

- [x] 1.1 更新 `internal/cli/cli.go`：删除 `-i`/`--install` 解析分支与 `install` 字段，`-i`/`--install` 落入未知选项错误；帮助文本移除 `-i, --install` 行
- [x] 1.2 更新 `internal/cli/cli_test.go`：现有测试改用裸调用；`-i`/`--install` 加入拒绝用例并断言 `unknown option`；帮助文本断言不再包含该旗标

## Phase 2：同步产品文档与发行模板

- [x] 2.1 更新 `README.md` 与 `SPEC.md`：删除“兼容别名”表述，命令形式只保留裸 `autogo`，选项表移除 `-i`/`--install` 行
- [x] 2.2 复核 `harness/locales/zh-CN` 与 `harness/locales/en-US` 发行模板：不再存在 `-i`/`--install` 引用

## Phase 3：黑盒验收与收口

- [x] 3.1 更新 `Makefile` acceptance：移除全部 `-i` 调用，新增 `-i` 被拒绝的黑盒断言
- [x] 3.2 完整回归：`make format-check`、`go test ./...`、`make race`、`make vet`、`make acceptance`
- [x] 3.3 完成 Change Review、Progress 对账与原子 Commit

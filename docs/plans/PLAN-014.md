# PLAN-014：让裸 autogo 默认安装并保留 -i 兼容别名

## 目标与范围

让裸 `autogo` 直接执行唯一的安装/更新动作，`-i`/`--install` 从必需动作降级为可选兼容别名，降低用户心智负担；同步更新 CLI 帮助、产品文档、两种 locale 的发行模板与黑盒验收。

范围包含 `internal/cli` 的用法文本与参数解析、`internal/cli` 定向测试、`README.md`、`SPEC.md` 的 CLI 合同、`harness/locales/zh-CN` 与 `harness/locales/en-US` 中引用 `autogo -i` 的发行模板，以及 `Makefile` acceptance。`-i`/`--install` 继续被解析接受（兼容旧脚本与文档），不再要求；安装、迁移、事务、Manifest 与资源加载逻辑不变；不修改用户个人全局 Harness，不执行 merge、rebase、push 或 PR。

## Phase 1：建立 CLI 合同与定向测试

- [x] 1.1 更新 `internal/cli/cli.go`：用法文本改为 `autogo [options] [target]`，默认动作即安装/更新，`-i`/`--install` 标注为可选兼容别名；移除“必须提供 --install”的校验，保留重复提供与未知选项等既有错误
- [x] 1.2 更新 `internal/cli/cli_test.go`：裸调用解析成功且默认动作成立；`-i`/`--install` 兼容路径仍可用；帮助文本断言同步

## Phase 2：同步产品文档与发行模板

- [x] 2.1 更新 `README.md` 与 `SPEC.md`：命令形式改为裸 `autogo`，`-i`/`--install` 描述为可选兼容别名，示例与验收条款同步
- [x] 2.2 更新 `harness/locales/zh-CN` 与 `harness/locales/en-US` 的 `templates/documents/operation.md`、`templates/project/PROGRESS.md`：`autogo -i` 引用改为 `autogo`

## Phase 3：黑盒验收与收口

- [x] 3.1 更新 `Makefile` acceptance：主安装路径使用裸 `autogo`，保留至少一条 `-i` 兼容验收路径
- [x] 3.2 完整回归：`make format-check`、`go test ./...`、`make race`、`make vet`、`make acceptance`
- [x] 3.3 完成 Change Review、Progress 对账与原子 Commit

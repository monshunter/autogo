# REVIEW-035：裸 autogo 默认安装 Plan Review

## 审查对象

- Objective：`OBJ-014`
- 父 Plan：[PLAN-014](../plans/PLAN-014.md)
- 当前产品合同：[SPEC.md](../../SPEC.md) §5 CLI 合同
- 当前实现：`internal/cli/cli.go`、`internal/cli/cli_test.go`、`README.md`、`harness/locales/{zh-CN,en-US}`、`Makefile`

## 审查范围

检查 Plan 是否完整覆盖用户原话“autogo -i 命令简化成 autogo，因为本身就只有 autogo -i 单一操作，降低用户心智”：裸 `autogo` 直接执行唯一安装/更新动作，`-i`/`--install` 降级为可选兼容别名，且 CLI 帮助、产品文档、两种 locale 的发行模板与黑盒验收同步，不改变安装/迁移/事务/资源加载语义。

## 结论

PASS

## 事实 owner

- [SPEC.md](../../SPEC.md) §5 继续拥有 CLI 合同，本 Plan 修改其命令形式与 `-i` 行，不新建独立 Spec。
- `internal/cli` 是唯一行为 owner：解析入口去掉“必须提供 --install”校验，`-i`/`--install` 保留为兼容接受路径。
- `harness/locales/{zh-CN,en-US}/templates/` 是发行模板 owner：`operation.md` 与 `PROGRESS.md` 中的 `autogo -i` 引用改为 `autogo`，两 locale 对等修改。
- `Makefile` acceptance 是黑盒验收 owner：主路径改用裸 `autogo`，保留至少一条 `-i` 兼容路径。

## 发现

- Plan 先固定 CLI 合同与定向测试，再同步文档与发行模板，最后黑盒验收并收口，顺序成立。
- 移除“必须提供 --install”校验是用户原请求的直接要求；保留 `-i`/`--install` 接受是兼容性选择而非必需，二者都由用户原话“单一操作”与“降低心智”支持，无需额外 Human Gate。
- 帮助文本断言、SPEC 表格行、README 示例、locale 模板与 acceptance 五处 `-i` 引用必须对账一致，缺一即出现漂移。
- 每个 Phase Item 都是单次可领取的结果，没有写入执行日志或实现细节。

## 下一路由

进入 Phase 1，使用 `autogo-tdd` 先改写 `internal/cli` 定向测试建立新契约，再更新帮助文本与解析；若发现 `-i` 兼容路径与其他错误分支冲突，回到 Plan 修订并重新 Review。

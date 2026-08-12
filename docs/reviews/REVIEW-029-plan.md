# REVIEW-029：Harness 安装与任务能力边界 Plan Review

## 审查对象

- Objective：`OBJ-011`
- 父 Plan：[PLAN-011](../plans/PLAN-011.md)
- 当前产品合同：[SPEC.md](../../SPEC.md)
- 当前交付 workflow：[project-change-delivery.md](../../workflows/project-change-delivery.md)

## 审查范围

检查 Plan 是否完整覆盖用户确认的边界：`autogo -i` 对安装结果全权负责，安装后的 Skills 不自证、不自检、不强制项目服从 Harness 元流程；同时确认覆盖安装只作用于 AutoGo-owned 文件和 managed block，不覆盖项目 seed 或混合文件中的非托管内容。

## 结论

PASS

## 事实 owner

- [SPEC.md](../../SPEC.md) 继续拥有安装 CLI、Manifest、发行资源与安装后治理能力。
- [project-change-delivery.md](../../workflows/project-change-delivery.md) 继续拥有 Fast / Standard 固定主干。
- 继续复用现有资源加载、managed block、seed 与事务回滚组件，不需要新增 Design。

## 发现

- Plan 先固定 ownership 与流程边界，再修改安装生命周期和发行 Skills，最后执行回归与完整验收，顺序成立。
- “覆盖安装”被限定为 AutoGo-owned 文件和 managed block；项目根非托管内容、`PROGRESS.md`、docs seed 与正式项目制品保持项目所有权。
- 删除 checksum 后，旧 Manifest 仍需一次性读取并升级为路径所有权记录；兼容读取不能继续影响新安装的覆盖语义。
- Harness 安装正确性应在 `autogo -i` 的同一事务内成立，失败直接回滚，不交给目标项目的 Objective、Review、Journal 或 Close 修复。
- 每个 Item 都表达一个可验证结果，没有预设代码写法、执行日志或第二套状态。

## 下一路由

进入 Phase 1，先更新两个既有事实 owner；若 ownership、安全边界或 Manifest 迁移目标变化，更新 Plan 后重新 Plan Review。

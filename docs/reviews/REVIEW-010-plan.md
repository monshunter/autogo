# REVIEW-010：移除无效资源 checksum 与综合校验入口 Plan Review

## 审查对象

- Objective：`OBJ-004`
- revision：`docs/plans/PLAN-004.md` 初始版本
- 父 Plan：[PLAN-004](../plans/PLAN-004.md)

## 审查范围

检查 Plan 是否准确区分无效的资源发布摘要与安装生命周期必需的本地修改所有权哈希，并覆盖 `make verify`、资源加载、Manifest、测试、文档和直接安装验收。

## 结论

PASS

## 发现

- 用户报告的失败来自 `pack.json` 资源正文摘要与当前 `root-contract.md` 不一致；删除该声明和加载时比对可以直接消除双写。
- `catalog_digest` 只记录 `pack.json` 字节摘要，加载 Manifest 时不与当前 catalog 比较，不参与安装或恢复决策，应随资源 checksum 合同删除。
- `managed_files` 与 `managed_blocks` 的内容哈希用于判断项目文件是否被用户修改，并直接支撑冲突保护、安全迁移和 tombstone 清理，不属于本次无效发布摘要。
- 删除聚合目标后仍保留 gofmt、单元测试、race、vet、交叉构建、黑盒 acceptance 与 `git diff --check` 的独立入口，失败可分别定位。
- Plan 明确保留路径逃逸、symlink、重复项、未登记文件和缺失资源校验，没有扩大到安装事务或本地修改保护重构。

## 下一路由

进入 Phase 1，先删除资源摘要数据模型和加载时比对，再同步 Manifest 与 Makefile。

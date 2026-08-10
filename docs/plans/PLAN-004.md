# PLAN-004：移除无效资源 checksum 与综合校验入口

## 目标与范围

删除 `make verify` 聚合目标，以及 `harness/pack.json` 对资源正文 SHA-256 的声明和加载时比对，使 Harness 正文修改不再依赖同步维护摘要；保留资源路径、类型、登记完整性、symlink 和重复项校验。

同步移除只用于资源包来源摘要的 `catalog_digest`，但保留项目 Manifest 中用于识别本地修改、冲突和安全迁移的托管文件与区块内容哈希。本 Plan 覆盖 Makefile、资源模型与加载器、安装 Manifest、测试、README、SPEC 和项目上下文参考样例；删除 checksum 后若直接安装暴露共同根合同与仓库 `AGENTS.md` 投影漂移，则按当前仓库合同机械对账该投影。不削弱安装事务、本地修改保护或黑盒 acceptance。

## Phase 1：删除无效合同

- [x] 1.1 从 `pack.json`、资源模型与加载器删除资源正文 digest 声明和 checksum 比对
- [x] 1.2 从资源 catalog 与项目 Manifest 删除不参与安装决策的 `catalog_digest`
- [x] 1.3 从 Makefile 删除 `make verify` 聚合目标

## Phase 2：同步消费者

- [x] 2.1 更新资源与安装测试，证明正文变化无需更新摘要且结构风险仍 fail closed
- [x] 2.2 更新 README、SPEC、Harness 项目上下文样例与 acceptance 断言
- [x] 2.3 对账共同根合同与仓库 `AGENTS.md` 投影，保留独立语义门禁

## Phase 3：验证与收口

- [x] 3.1 运行资源、安装和 CLI 定向测试并修复不一致
- [x] 3.2 直接运行 `make install` 和原聚合入口的各独立有效检查
- [x] 3.3 完成 Change Review，对账 Progress、Diff 和 Git；能安全隔离时创建原子 Commit

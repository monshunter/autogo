# PLAN-011：简化 Harness 安装与任务能力边界

## 目标与范围

让 `autogo -i` 独立负责发行资源校验、AutoGo 管理内容的覆盖安装、项目内容保护和失败回滚；安装成功后，Skills 只处理用户任务，不检测 Harness 是否安装完整、固定文案是否存在或交付流程是否符合 Harness 自身预设。

范围包含安装 CLI、Manifest、升级与清理语义、发行资源、根合同、相关 Skills、产品与 workflow 文档以及测试。AutoGo-owned 文件每次覆盖，混合所有权文件只替换 managed block，项目 seed 继续只在缺失时创建。不新增替代校验器、后台服务、外部依赖或第二套状态机，不修改用户个人全局 Harness，不执行 merge、rebase、push 或 PR。

## Phase 1：收敛产品合同

- [x] 1.1 明确安装器与任务 Skills 的单向责任边界
- [x] 1.2 移除过期的自检、强制 Journal、Session Review 与 delivery trace 合同

## Phase 2：简化安装生命周期

- [x] 2.1 使 `autogo -i` 默认覆盖 AutoGo 管理的文件与区块
- [x] 2.2 使 Manifest 只记录版本、适配器和管理路径
- [x] 2.3 保持项目 seed、非托管内容、路径安全与事务回滚不变量

## Phase 3：释放任务 Skills

- [x] 3.1 移除 Harness 自检和 delivery trace 发行能力
- [x] 3.2 使 Journal、Session Review 与 Harness Evolution 只按用户任务需要调用
- [x] 3.3 对齐根合同、Skills、模板和资源清单

## Phase 4：验证与收口

- [x] 4.1 建立覆盖安装、旧 Manifest 升级和项目内容保护的定向回归
- [x] 4.2 完成资源、安装、CLI 与完整发行验收
- [x] 4.3 完成 Change Review、Progress 对账与原子 Commit

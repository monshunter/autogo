# AutoGo 与 Personal Agent Harness 规范

## 1. 文档定位

本文定义 AutoGo 当前可交付行为，覆盖：

- `autogo` 命令行合同；
- Harness 资源包的组织、加载和完整性校验；
- Codex 与 Claude Code 的项目安装结果；
- 安装、覆盖更新、事务回滚和多 Agent 共存；
- 安装后 Harness 的治理模型、Progress、Skill、docs 工作域和参考样例；
- 构建、测试和黑盒验收标准。

本文只描述当前产品合同，不承担发布记录或实现过程说明。正式实现、资源 catalog、测试和运行结果必须与本文保持一致。

AutoGo 的定位是：

> Native Agent First，Human Control；Intent-Driven，Skill-Guided；Progressive Formalization，Evidence-Closed。

原生 Agent 是项目工作的唯一控制面。AutoGo 只负责安装生命周期；治理文件和 Skill 约束 Agent 的工作方式；脚本只提供机械辅助。

## 2. 产品边界

### 2.1 目标

AutoGo 必须满足以下目标：

1. 将同一套 Agent-neutral Harness 安装到 Codex 或 Claude Code 的原生发现路径；
2. 默认安装 Codex，允许显式选择 Claude Code，并允许二者在同一项目共存；
3. 将 Harness 正文作为外置资源维护，不把 Skill、治理区块或参考样例嵌入 Go 源码；
4. 在写入项目之前验证资源身份、路径、文件类型和登记完整性；
5. 为目标项目一次性提供完整根治理文件、docs 治理区块、24 个 Skill、12 份参考样例、全局 Progress 入口和 10 个 docs 工作区；
6. 对已有项目采用明确的所有权模型：管理文件覆盖，托管区块只替换区块正文，project seed 只在缺失时创建；
7. 用项目 Manifest 只记录安装 owner、管理路径和托管区块名称，不保存内容 checksum，也不建立任务 Runtime 或第二状态机；
8. 发行 `zh-CN` 与 `en-US` 两套对等 Harness；
9. 支持 macOS 与 Linux 的 amd64、arm64 构建；
10. 安装和更新只依赖 Go，Skill 内包的辅助脚本只依赖 Python 3 标准库。

### 2.2 非目标

AutoGo 不负责：

- 替代 Codex 或 Claude Code 的推理、计划、工具调用和上下文管理；
- 提供项目根 `./harness`、`.harness/` 或其他常驻 Runtime；
- 提供 Work、Doc、Component 或 Progress CRUD；
- 在安装阶段创建真实 Objective、Plan、Spec、Bug、Review 或业务组件治理文件；
- 强制 Fast 创建 Objective、Plan 或 Review，强制每次交付创建 Session Review、Journal、delivery trace，或强制只读请求创建任何持久制品；
- 在目标项目发行 Harness 自检 Skill，或让任务 Skill 检查 Harness 安装、固定文案和元流程完整性；
- 自动执行生产部署、数据删除、Secret、权限或其他高风险副作用；
- 替代 Git、CI、测试框架、Issue Tracker 或项目管理平台；
- 支持 Codex、Claude Code 之外的 Agent；
- 提供 Windows 安装合同；
- 修改用户的 `PATH`、Shell 配置或项目无关文件；
- 提供项目 Harness 卸载动作。

## 3. 系统架构

AutoGo 由三个相互独立的部分组成：

```text
AutoGo 源码与资源
├── Go CLI：参数、Agent Adapter、资源加载、安装事务
└── harness/：治理区块、Skill、参考样例、docs seed、pack.json

个人安装
├── autogo 二进制
└── AUTOGO_HOME/harness/ 资源包

目标项目
├── Agent 原生 Skill
├── 项目治理文件与 docs
├── .autogo/ 共享资源和安装 Manifest
└── PROGRESS.md 项目进度入口
```

运行职责如下：

```text
Human                 = Intent Provider + Human Gate
Codex / Claude Code   = Control Plane
Governance / Skills   = Workflow Contract
Project Tools         = Execution Plane
Skill-Bundled Scripts = Optional Mechanical Assistance
AutoGo                = Install Lifecycle
```

`autogo` 在安装或更新完成后退出，不参与目标项目的任务选择、状态推进或完成判断。

## 4. AutoGo 自身安装

### 4.1 构建要求

- Go module 声明 Go `1.22`；
- `autogo` 正式 Go 代码只使用标准库；
- `make build` 生成 `bin/autogo`；
- `make cross-build` 生成 Linux/macOS 的 amd64、arm64 四个二进制；
- `make install` 必须先通过资源检查，再发布二进制和 Harness 资源包。

### 4.2 安装位置

执行：

```bash
make install
```

默认结果为：

- Harness：`$HOME/.autogo/harness/`；
- 二进制：`go env GOBIN`；若为空，则使用第一个 `GOPATH` 的 `bin/autogo`。

调用者可以覆盖：

```bash
make install AUTOGO_HOME=/path/to/autogo-home
make install BINDIR=/path/to/bin
```

`AUTOGO_HOME`、Harness 目录和 `BINDIR` 不能为空或为 `/`。安装过程先构建临时二进制并暂存完整资源包，再发布到目标位置。成功输出必须只有三行：

```text
AutoGo installed successfully
  binary: <absolute-or-configured-binary-path>
  harness: <AUTOGO_HOME>/harness
```

安装器不修改 `PATH`。调用者负责保证二进制目录可被 Shell 找到。

## 5. CLI 合同

### 5.1 命令形式

CLI 只有安装或更新动作，不使用子命令。安装/更新是唯一动作，裸调用 `autogo` 即执行，不需要动作参数；`-i`/`--install` 仍被接受为等价兼容别名：

```text
autogo [options] [target]
```

`target` 默认是当前工作目录。也可使用：

```text
-t, --target DIR
```

位置参数和 `--target` 不能同时使用，且最多只能提供一个位置参数。

### 5.2 选项

| 选项 | 合同 |
|---|---|
| `-i`, `--install` | 可选兼容别名，等价于裸调用；同一次调用只能出现一次 |
| `-a`, `--agent NAME` | `codex` 或 `claude-code`，默认 `codex` |
| `--lang LANG` | 支持 `zh-CN` 与 `en-US`；`zh`、`zh_CN` 规范化为 `zh-CN`，`en`、`en_US` 规范化为 `en-US` |
| `--resource-root DIR` | 显式指定 Harness pack 根，用于开发和调试 |
| `-t`, `--target DIR` | 指定目标项目，默认 `.` |
| `--dry-run` | 生成完整预览和报告，不创建目录、不写文件 |
| `-v`, `--version` | 输出 `autogo <VERSION>`，必须单独使用 |
| `-h`, `--help` | 输出帮助，必须单独使用 |

参数解析错误返回退出码 `2`，安装失败返回 `1`，成功返回 `0`。未知选项、未知 Agent、空 target、空语言、空资源根以及不合法组合必须明确报错。

### 5.3 资源根优先级

运行时按以下顺序选择资源包：

1. `--resource-root DIR`；
2. `AUTOGO_RESOURCE_ROOT`；
3. `AUTOGO_HOME/harness`；`AUTOGO_HOME` 默认 `$HOME/.autogo`。

资源根不存在、不是目录、路径不安全、Manifest 无效、资源缺失、资源不是普通文件或包含未登记内容时，安装必须失败。资源加载失败发生在目标目录创建之前。

### 5.4 安装报告

成功报告必须包含：

- 目标绝对路径、Agent 和 locale；
- `complete` 状态；
- created、updated、unchanged、removed 数量；
- 根 `PROGRESS.md` 是项目进度入口且重装保留现有内容的提示。

## 6. Harness 资源包

### 6.1 目录

发行资源直接维护在仓库 `harness/`：

```text
harness/
├── pack.json
└── locales/
    ├── zh-CN/
    │   ├── blocks/
    │   ├── skills/
    │   ├── templates/
    │   ├── workspaces/
    │   ├── README.md
    │   └── INDEX.md
    └── en-US/
        ├── blocks/
        ├── skills/
        ├── templates/
        ├── workspaces/
        ├── README.md
        └── INDEX.md
```

`pack.json` 是资源 catalog 的唯一 owner。当前 pack：

- `schema_version`：`1`；
- `name`：`core`；
- `default_locale`：`zh-CN`；
- `supported_locales`：`zh-CN` 与 `en-US`；
- 资源总数：65（每种语言各一套对等资源）；
- 资源类型：2 个 block、42 个 file、21 个 seed。

### 6.2 资源条目

每项资源必须声明：

- 唯一 `id`；
- `file`、`seed` 或 `block` 类型；
- `common` 或 `locale` 作用域；
- 规范化且不能逃逸资源根的 `source`；
- 规范化且不能逃逸目标项目的 `target`；
- file/seed 的 `0644` 或 file 的 `0755` 模式；
- block 的唯一名称。

资源含义：

- `file`：AutoGo 管理的完整文件；
- `seed`：仅在目标路径缺失时创建，创建后归项目所有；
- `block`：插入项目文件的 AutoGo 托管区块，区块外内容归项目所有。

资源包不声明独立 Harness 版本，也不在 `pack.json` 复制资源正文 checksum。资源正文以登记的 `source` 文件为唯一 owner。

### 6.3 校验

发布前资源校验必须确认：

- Manifest 使用严格 JSON，不接受未知字段或多个 JSON 值；
- pack 名称、schema、默认 locale 和支持 locale 合法；
- ID 和渲染后目标不重复；
- 所有登记资源存在且是普通文件；
- 资源树不包含 symlink、未登记文件或缺失文件；
- Agent 路径 token 只出现在允许渲染的位置；
- 所有 Skill frontmatter、内包脚本和参考样例满足资源结构合同。

## 7. Agent Adapter 与项目布局

### 7.1 Adapter

| Agent | 原生目录 | 根治理文件 | docs 治理文件 | Manifest |
|---|---|---|---|---|
| Codex | `.agents` | `AGENTS.md` | `docs/AGENTS.md` | `.autogo/manifests/codex.json` |
| Claude Code | `.claude` | `CLAUDE.md` | `docs/CLAUDE.md` | `.autogo/manifests/claude-code.json` |

Adapter 只负责 Agent 名称、原生目录和治理文件名映射。两种 Agent 使用同一套 Harness 正文，不维护两套流程内容。

### 7.2 安装结果

以 `<agent-dir>` 和 `<instructions-file>` 表示所选 Adapter：

```text
project/
├── <instructions-file>
├── PROGRESS.md
├── <agent-dir>/
│   └── skills/
│       └── autogo-<name>/
│           ├── SKILL.md
│           └── scripts/              # 仅三个 Skill 存在
├── .autogo/
│   ├── README.md
│   ├── INDEX.md
│   ├── templates/
│   │   ├── component/
│   │   ├── documents/
│   │   └── project/
│   └── manifests/<agent>.json
└── docs/
    ├── <instructions-file>
    ├── README.md
    ├── architecture/{README.md,INDEX.md}
    ├── bugs/{README.md,INDEX.md}
    ├── decisions/{README.md,INDEX.md}
    ├── harness/evolution/{README.md,INDEX.md}
    ├── journal/{README.md,INDEX.md}
    ├── operations/{README.md,INDEX.md}
    ├── plans/{README.md,INDEX.md}
    ├── reviews/{README.md,INDEX.md}
    ├── scenarios/{README.md,INDEX.md}
    └── specs/{README.md,INDEX.md}
```

Agent 原生目录根只能包含 `skills/`。Harness 说明、参考样例和 Manifest 必须位于 `.autogo/`。

项目安装不得创建：

```text
harness
harness.cmd
.harness/
WORKGRAPH.yaml
.autogo/backups/
业务组件治理文件
真实任务制品
```

## 8. 安装与更新生命周期

### 8.1 前置检查

安装器必须先完成：

1. 解析 Agent；
2. 解析并加载资源包；
3. 规范化 locale；
4. 渲染资源路径和 Agent token；
5. 规范化目标项目根；
6. 检查所有管理路径，不允许绝对路径、`..`、非规范路径或已有 symlink；
7. 读取并校验当前 Agent Manifest；
8. 检查同项目另一 Agent 的 locale 是否一致。

### 8.2 project seed

当前 21 个 seed 为根 `PROGRESS.md` 和 10 个 docs 工作区的 20 个 `README.md` / `INDEX.md`。

seed 合同：

- 路径缺失时以 catalog 内容和模式创建；
- 路径存在时必须是普通文件；
- 已有文件的内容和权限无条件保留；
- 重复安装和安装另一 Agent 都不得覆盖；
- seed 不写入 Agent Manifest，也不由 AutoGo 更新或删除。

### 8.3 管理文件

对于 catalog 中的 file：

- 路径缺失时创建；
- 内容等于当前资源时保持不变，否则直接覆盖为当前资源；
- 所选 Agent 的根 `AGENTS.md` 或 `CLAUDE.md` 是完整管理文件，已有内容和旧 `ROOT-CONTRACT` marker 均被当前资源直接替换；
- 当前 catalog 不再包含的管理文件直接删除，但仍被另一 Agent Manifest 持有的共享文件保留；
- 路径为 symlink、目录或其他非普通文件时 fail closed；
- 不创建备份或冲突候选，不根据旧 checksum 猜测本地修改意图。

### 8.4 托管区块

当前两个托管区块为：

- docs 治理文件的 `DOCS-CONTRACT`；
- `docs/README.md` 的 `DOCS-README`。

区块使用 `AGENT-HARNESS` begin/end marker。安装器必须：

- 保留区块外全部项目内容和文件权限；
- 拒绝不平衡或重复 marker；
- 每次安装都用当前资源替换托管区块正文；
- 删除不再属于 catalog 的区块时移除该区块，但保留区块外内容和另一 Agent 仍持有的共享区块。

### 8.5 事务与恢复

一次非 dry-run 安装中的 seed、管理文件、托管区块、安装后验证和 Manifest 写入属于同一内存事务。任一步骤失败时，安装器必须按逆序恢复：

- 原文件内容和权限；
- 原有空目录和目录权限；
- 本轮新建文件和可安全删除的空目录。

安装器不得为事务回滚创建 `.autogo/backups/`。写入完成后、Manifest 发布前必须验证全部管理文件等于当前资源、全部托管区块正文等于当前资源；失败回滚。`--dry-run` 必须执行同等发现、判断和报告逻辑，但不创建目标目录或修改任何文件。

### 8.6 Manifest

每个 Agent 的 Manifest 使用 schema `3`，至少记录：

```text
owner
schema_version
autogo_version
harness_pack
locale
agent
installed_at
managed_files
managed_blocks
notes
```

Manifest 只拥有当前 catalog 允许的管理路径和托管区块名称；`managed_files` 是路径列表，`managed_blocks` 是目标路径到区块名称的映射，不保存内容 checksum。schema 1/2 只用于兼容读取和迁移，旧哈希不参与新安装决策；上一版 Manifest 中根治理文件的 `ROOT-CONTRACT` block 仍可读取，并在安装时收敛为完整文件所有权。Manifest 是安装生命周期元数据，不是 Agent Memory、Progress 或任务编排状态。

### 8.7 多 Agent 共存

同一项目可以依次安装 Codex 与 Claude Code：

```bash
autogo -a codex
autogo -a claude-code
```

共存合同：

- `.agents/skills/` 与 `.claude/skills/` 分别归各自 Agent；
- 根 `AGENTS.md` 与 `CLAUDE.md` 分别归对应 Agent；其余非 Skill file、seed 和 `docs/README.md` 托管区块共享；
- 每个 Agent 使用独立 Manifest；
- 更新一个 Agent 不得删除另一 Agent 专属内容；
- 两个 Agent 必须使用同一 locale；
- `PROGRESS.md` 全局唯一并归项目所有；
- Progress 只由主 Agent 写入，Worker 返回结果供主 Agent 对账。

## 9. 安装后的 Harness 合同

### 9.1 Agent 治理树

治理文件按路径逐层生效：

```text
个人全局治理
→ 项目根治理文件
→ 父组件治理文件
→ 当前组件治理文件
```

局部治理文件只在组件存在独立职责、构建/测试/部署边界、领域不变量、语言运行时、数据安全约束、输入输出契约或特殊验证方式时创建。局部规则只能描述增量，不能削弱根规则的真实性、风险、Human Gate、Evidence 和不可逆操作约束。

`autogo-harness-init` 可以参考 `.autogo/templates/project/project-context.md`，但必须从目标项目的 README、源码、测试、配置和运行结果重新取证，不能复制样例事实。

### 9.2 Native-Agent-First

Harness 必须遵循：

- 用户以自然语言或显式 Skill 名称表达意图；
- Agent 负责理解、Fast / Standard 路由、风险信号判断、拆解、工具调用、状态维护和完成判断；
- Skill 定义工作合同，不拥有独立运行循环；
- 辅助脚本只处理确定性机械动作；
- Review Skill 默认只读；
- Review、测试或实现失败必须进入 Reconcile，修订对应 owner、修复并重新验证；普通失败不自动回滚；
- 同一失败重复出现时停止机械重试；
- Fast 条件失效时升级 Standard；Standard 的目标或授权范围变化时重新 Intake，Plan 实质变化时重新 Plan Review；
- 未执行的验证不得报告为通过。

### 9.3 Progress

根 `PROGRESS.md` 是全局唯一的上层恢复视图。安装 seed 包含：

1. 使用规则；
2. 明确标注为非真实状态的格式样例；
3. 空的真实 `Objectives` 区域。

真实进度只使用两层结构：

```text
Objective
├── Plan
└── Plan
```

每个 Objective 区块记录：

```text
ID
Objective
Status
Plans Checklist
```

状态合同：

- Objective 只允许 `还没开始`、`正在处理`、`已完成`；
- Plan 只使用 `[ ]` 和 `[x]`；
- 全部 Plan 未开始时，Objective 为 `还没开始`；
- 任一 Plan 已开始且仍有未完成 Plan 时，Objective 为 `正在处理`；
- 全部 Plan 完成时，Objective 为 `已完成`；
- `Waiting` 时 Objective 保持 `正在处理`，当前 Plan 不勾选，等待原因与精确恢复条件写入产生等待的唯一事实 owner；
- `Cancelled` 时记录已有资产、未完成事实和清理状态，再从活动 Progress 移除 Objective；跨会话保留有价值时再写 Journal；
- Progress 不保存 Phase、Item、Spec AC、Evidence、Blocker、Human Gate 或执行过程。

Standard 的每个 Plan 都使用一份 Markdown Checklist：

- 开头写目标与范围；
- 使用 `## Phase N：标题` 表示边界清楚的小目标；
- 使用 `- [ ] N.M 任务` 表示可一次领取和完成的原子 Item；
- Item 只描述要完成什么，不展开实现过程；
- Plan 与 Checklist 不拆分；
- Spec 链接只放在相关 Phase；
- Item 实际完成后才能勾选；
- 全部 Item 完成并通过当前必要验证后，才能在 Progress 勾选上层 Plan。
- 新建或实质调整后必须 Plan Review，通过后才执行第一条 Item。

### 9.4 Fast / Standard 路由

```text
Fast = 明确 AND 局部 AND 可逆 AND 可验
```

Fast 四项都必须有当前 Evidence。Fast 不创建 Objective、正式 Plan 或正式 Review；执行最小改动、定向验证和对账后，直接执行原子 Commit 和 brief。任一条件失效立即升级 Standard。

部署、重部署、滚动更新、重启或通过已有入口应用已批准的镜像和配置，只要不改变产品定义行为，且目标、作用域、恢复与验证明确，就一律使用 Fast；本地、测试、预发或生产环境名称和运行状态变化本身不构成 Standard 信号。产品契约、持久数据语义、跨边界拓扑、外部依赖、Secret、权限、破坏性或不可逆边界变化仍按自身事实判断，不能借“部署”绕过 Standard 或 Human Gate。

Standard 是 Fast 任一条件为否或未知时的持久化路由。第一次写入前建立或确认语义分支，Intake 立即创建 Objective 和至少一份正式 Plan，Plan Review 在第一条 Phase Item 前通过；实现后必须 Change Review，`FAIL` 进入 Reconcile。Change Review 通过后，对账必要 Evidence、Progress 与 Git，关闭 Plan、原子提交并自动推进同一 Objective 的下一 Plan。

Spec、Design、Scenario、Journal、Session Review 与 Harness Evolution 只在当前任务确有长期合同、复用、恢复或演进价值时调用，沿用项目既有文档约定，不是固定关闭门禁。前端功能、交互、视觉、响应式或真实用户旅程需要 UI Evidence 时，E2E Skill 从当前 Agent 可用能力中选择最小充分的浏览器控制或桌面 UI 控制；显式指定的工具不可替代，能力、授权、认证或环境不足时 `BLOCKED`。

根治理文件使用 `Observe → Understand → Decide → Act → Verify → Reconcile → Close` 作为每个 Phase Item、修复和恢复动作的内层工程循环，并维护一张精简 Skill graph。graph 表达 Fast 收口与升级边界、Standard 固定门禁、能力分组、部署顺序、失败回流和多 Plan 推进，不复制各 Skill 的细分触发条件。

Standard 不使用风险分数或等级，直接从实际信号选择控制：目标未知时调查，跨组件/公共契约/数据语义时做系统与兼容验证，并发容量时验证阈值和恢复，新增或切换外部依赖、跨边界拓扑或未知环境变化时检查超时幂等与降级，Secret/权限时安全审查，未获授权的生产动作、破坏性、计费或公开影响时准备 Diff、备份、止损、回滚和 Human Gate，普通局部风险使用定向测试。部署类型和目标环境本身不替代这些事实判断。

## 10. Skill 体系

### 10.1 Skill 清单

当前安装 24 个完整 Skill：

```text
入口与恢复
  autogo-change-intake
  autogo-instruction-resolve
  autogo-work-continue
  autogo-investigate

规范与设计
  autogo-spec-write
  autogo-spec-review
  autogo-solution-design
  autogo-design-review

计划与实现
  autogo-plan-write
  autogo-plan-review
  autogo-change-implement
  autogo-tdd

验证与交付
  autogo-change-review
  autogo-e2e-run
  autogo-env-manage
  autogo-deploy

闭环与知识
  autogo-session-review
  autogo-work-journal
  autogo-change-close
  autogo-bug-report
  autogo-doc-index

Harness
  autogo-harness-init
  autogo-harness-evolve
  autogo-rally
```

每个 Skill 目录名必须使用 `autogo-` 前缀。`SKILL.md` 的 frontmatter 只包含 `name` 和 `description`，其中 `name` 必须等于直接父目录名。跨 Skill 主路径和失败回流只在根治理文件的精简 Skill graph 维护，Skill 内不复制路由章节；graph 不替代各 Skill description 的加载前触发判断。

### 10.2 Skill 自包含资源

Skill 是其脚本、样例、资料和静态资源的 owner。资源只能位于相应 Skill 的：

```text
scripts/
examples/
references/
assets/
```

不得安装多个 Skill 共享的 `internal/` 辅助目录。

当前三个可执行脚本为：

| Owner Skill | 脚本 | 职责 |
|---|---|---|
| `autogo-doc-index` | `scripts/build_index.py` | 根据 Markdown 文件名和一级标题更新 docs `INDEX.md` 托管区块 |
| `autogo-instruction-resolve` | `scripts/resolve_agents.py` | 根据受影响路径列出应加载的 Agent 治理文件 |
| `autogo-rally` | `scripts/rally.py` | 在排除真实 Blocker 后输出一句短促鼓励 |

脚本只使用 Python 标准库，不拥有风险、路由、状态或完成判断权。Python 不可用时，Agent 必须直接完成等价操作。

## 11. docs 工作域与参考样例

### 11.1 docs 工作域

安装器创建 10 个标准工作域：

| 工作域 | 主要内容 |
|---|---|
| `docs/architecture/` | Solution Design 与架构说明 |
| `docs/bugs/` | Bug 记录与根因 |
| `docs/decisions/` | ADR 与关键决策 |
| `docs/harness/evolution/` | Harness 复盘与演进 Proposal |
| `docs/journal/` | 工作闭环与 Journal |
| `docs/operations/` | 环境、部署与运行手册 |
| `docs/plans/` | 正式 Plan |
| `docs/reviews/` | Spec、Design、Plan、Code Review |
| `docs/scenarios/` | 集成与真实 E2E 场景 |
| `docs/specs/` | 行为 Spec |

每个工作域的 `README.md` 定义稳定边界，`INDEX.md` 保存动态索引。两者是 project seed；具体任务制品只能由 Agent 根据真实工作创建。

### 11.2 参考样例

`.autogo/templates/` 安装 12 份固定名称的中文完整参考样例：

```text
component/component-agent-contract.md
documents/adr.md
documents/bug.md
documents/design.md
documents/evolution.md
documents/journal.md
documents/operation.md
documents/plan.md
documents/review.md
documents/scenario.md
documents/spec.md
project/project-context.md
```

参考样例必须：

- 能被 Agent 直接阅读并理解合格内容深度；
- 使用完整、内部一致的中文实例；
- 不包含 `.tmpl` 后缀、双花括号变量、开头 YAML Front Matter、空章节或脚本填充依赖；
- 不在不同 Agent 安装之间复制或改写；
- 只作为写作参照，不能替代目标项目事实。

根 `PROGRESS.md` 是 project seed，不在 `.autogo/templates/` 保存副本。

## 12. 安全与完整性约束

安装生命周期必须满足：

1. 所有资源源路径和项目目标路径均经过规范化与根边界校验；
2. 已有管理路径的任一层包含 symlink 时拒绝操作；
3. 只读取普通资源文件，只写普通目标文件；
4. 资源树包含未登记、缺失或非普通文件时 fail closed；
5. Manifest 不能认领 catalog 之外的项目文件或区块；
6. 根治理文件和其他管理文件按当前资源整文件覆盖，托管区块只覆盖正文，project seed 与 docs 托管区块外内容保持项目所有权；
7. 安装后结果验证失败时必须在 Manifest 发布前回滚；
8. 事务失败必须恢复本轮开始前状态；
9. dry-run 不得产生文件系统副作用；
10. 安装一个 Agent 不得消费另一 Agent 的专属 owner；
11. 任何安装报告都不得把未执行或失败的验证描述为通过；
12. 资源、日志、Manifest、测试 fixture 和提交信息不得包含 Secret。

## 13. 完成定义

AutoGo 交付满足以下条件才算完成：

1. CLI、资源包、Adapter、安装器和 Harness 内容使用同一套当前语义；
2. 资源 catalog 与资源树的路径、类型和登记关系一致；
3. Codex 与 Claude Code 均能获得完整且相互隔离的原生 Skill；
4. 项目共享内容可安全共存，seed 和 docs 托管区块外内容得到保护；
5. 重复安装结果幂等；
6. 覆盖、dry-run、symlink、损坏资源、迁移和事务失败路径有当前测试；
7. Progress、正式 Plan、Skill 路由和 docs 边界由源仓库测试覆盖，不向目标项目发行 Harness 自检；
8. macOS/Linux 的 amd64、arm64 构建通过；
9. 黑盒验收只通过已安装二进制和已安装资源包运行；
10. 未验证范围被明确报告，不用非当前结果替代当前证据。

## 14. 验收标准

### 14.1 CLI 与资源

- AC-CLI-001：无安装动作时拒绝执行；help/version 只能单独使用。
- AC-CLI-002：默认 Agent 为 Codex，显式 Claude Code 可安装，未知 Agent 被拒绝。
- AC-CLI-003：`zh`、`zh_CN` 和 `zh-CN` 解析为 `zh-CN`，`en`、`en_US` 和 `en-US` 解析为 `en-US`，其他语言被拒绝。
- AC-CLI-004：资源根遵循显式参数、环境变量、个人安装目录的优先级。
- AC-CLI-005：资源缺失、未登记、路径不安全、symlink 或非普通文件时拒绝安装。
- AC-CLI-006：dry-run 对存在和不存在的 target 都不写入。
- AC-RES-001：catalog 固定包含 2 个 block、42 个 file、21 个 seed。
- AC-RES-002：24 个 Skill、3 个脚本和 12 份参考样例均由 catalog 登记。
- AC-RES-003：资源树不存在未登记文件、缺失文件和非法路径。

### 14.2 项目安装

- AC-INS-001：Codex 只创建 `.agents/skills/` 和 Codex 治理文件，不创建 `.claude/`。
- AC-INS-002：Claude Code 只创建 `.claude/skills/` 和 Claude 治理文件，不创建 `.agents/`。
- AC-INS-003：Agent 原生目录包含 24 个 `SKILL.md` 和 3 个内包 Python 脚本，根下只有 `skills/`。
- AC-INS-004：`.autogo/` 包含共享说明、12 份参考样例和当前 Agent Manifest，不包含 `backups/`、workflows 或 Progress 副本。
- AC-INS-005：根 `PROGRESS.md` 与 20 个 docs seed 在缺失时创建，真实 Objectives 区域为空。
- AC-INS-006：安装不创建 Runtime、WORKGRAPH、真实任务制品或业务组件治理文件。
- AC-INS-007：重复安装保持幂等；seed 的内容和权限在重装下保持不变。
- AC-INS-008：同一项目安装两个 Agent 后，两个 Manifest、两个 Skill 根和一份共享 Progress 同时存在。
- AC-INS-009：所选 Agent 的根治理文件已存在时，安装结果整文件等于当前 `ROOT-CONTRACT`，不保留原内容或 managed block marker；另一 Agent 的根治理文件保持不变。

### 14.3 更新与恢复

- AC-UPD-001：管理文件和托管区块正文每次安装都收敛到当前资源。
- AC-UPD-002：docs 托管区块外内容和已有 project seed 内容、权限保持不变；根治理文件按完整管理文件覆盖。
- AC-UPD-003：安装不创建持久化备份或冲突候选。
- AC-UPD-004：不再属于 catalog 的管理内容在未被另一 Agent 持有时删除。
- AC-UPD-005：任一步骤失败后恢复文件、权限和原有空目录。
- AC-UPD-006：Manifest 路径逃逸、未知 owner 和未知管理路径均被拒绝；schema 1/2 可兼容迁移到无哈希 schema 3。

### 14.4 Harness 行为

- AC-HAR-001：根治理文件覆盖 Trigger、Fast / Standard、内层工程循环、Skill graph、Objective / 正式 Plan、Plan Review、Change Review、Evidence、Reconcile、Human Gate、Waiting、Cancelled 和完成定义。
- AC-HAR-002：Progress 只包含规则、格式样例和 Objective 区域，不包含独立 Plans/Specs/Blockers/Evidence 章节。
- AC-HAR-003：正式 Plan 使用单文件 Phase Checklist，不保存执行过程、Evidence 或额外状态。
- AC-HAR-004：Skill frontmatter 只包含匹配目录名的 `name` 和 `description`。
- AC-HAR-005：Skill 内不重复根路由章节，不引用另一 Agent 的原生目录。
- AC-HAR-006：参考样例不存在 `.tmpl`、双花括号变量、开头 Front Matter 和空章节。
- AC-HAR-007：`autogo` 在同一事务内验证管理文件和托管区块安装结果；失败回滚，安装后不依赖 Harness 自检 Skill。
- AC-HAR-008：共同资源和全部 Skill 不包含会影响路由的历史风险等级，也不允许“Standard 可无正式 Plan”或普通失败自动回滚语义。
- AC-HAR-009：Codex `AGENTS.md` 与 Claude Code `CLAUDE.md` 从同一 ROOT-CONTRACT 渲染，除 Host Adapter token 外正文一致。
- AC-HAR-010：Change Review 与 Close 只检查当前用户任务、必要 Evidence、Progress 和 Git，不检查 Harness 安装、固定 Skill 文案或无关元流程制品。
- AC-HAR-011：Session Review、Journal 和 Harness Evolution 只在当前任务确有复盘、恢复或演进价值时调用，不是 Commit 门禁。
- AC-HAR-012：真实 UI E2E 能自主识别前端验收信号，按显式约束和场景选择 Agent-neutral 的浏览器或桌面 UI 控制能力；必需能力、授权、认证或环境不足时 fail closed，真实 PASS 保留可见结果与 console/page/network、API/后台和清理 Evidence。
- AC-HAR-013：不改变产品定义行为且明确、局部、可逆、可验的部署一律使用 Fast；部署类型、目标环境和受控运行状态变化不自动触发 Standard，独立的契约、数据、拓扑、依赖、安全、破坏性与不可逆风险仍 fail closed。

### 14.5 综合验证

发布前必须分别运行：

```bash
make format-check
make test
make race
make vet
make cross-build
make acceptance
git diff --check
```

这些独立入口分别覆盖 gofmt、Go 单元测试、竞态检查、静态检查、Linux/macOS amd64/arm64 交叉构建，以及隔离 `AUTOGO_HOME` 与 `BINDIR` 的黑盒 acceptance。

黑盒 acceptance 必须从仓库根构建并安装，再进入仓库根 `temp/`，仅通过 `PATH` 调用已安装的 `autogo`，并验证其读取已安装资源包而不是源码目录。

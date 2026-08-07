---
id: SPEC-HARNESS-001
kind: spec
title: AutoGo v0.3.0 与 Personal Agent Harness
status: approved
version: 0.3.0
created_at: 2026-08-04
updated_at: 2026-08-07
---

# AutoGo v0.3.0 与 Personal Agent Harness 规范

## 1. 文档目的

本文定义 AutoGo v0.3.0 的命令行合同、Agent 适配、安装生命周期、外置资源包、语言边界、迁移与验收标准，同时保留 Personal Agent Harness 的治理树、风险工作流、Skill 契约、渐进式项目状态和 docs 孪生工作域。

v0.2.0 已把 Python 发行安装器改为 Go CLI，并统一 Codex 与 Claude Code 安装。v0.3.0 将 Harness 材料从 Go raw string 中移出，作为独立资源包整体安装到 `~/.autogo/harness`；运行时显式加载并验证资源包。当前 MVP 默认且仅发行 `zh-CN`，英文翻译不属于本版本交付。

核心定位：

> **Native Agent First，Human Control；Intent-Driven，Skill-Guided；Progressive Formalization，Evidence-Closed。**

中文表达：

> **原生 Agent 是唯一控制面；用户表达意图，Agent 自主决策，Skill 约束流程，工具只做机械辅助；按风险渐进形式化，以证据完成闭环。**

---

## 2. 背景与 v0.1.0 问题

v0.1.0 建立了根与组件 `AGENTS.md`、R0-R3 风险模型、20 个 Skill、Spec/Design/Plan 分层、docs 工作域、项目进度和确定性校验，方向总体正确。

但其运行时实现出现了架构偏差：

```text
用户
→ ./harness CRUD
→ Workgraph/Workflow 状态机
→ Agent 执行
```

这在 Codex、Claude Code 已经拥有原生 Agent Loop 的情况下形成第二控制面：

```text
Native Agent 控制循环
+
Harness CLI 编排与状态循环
```

主要后果：

1. 用户被要求学习 `work create/start/close`、`doc new`、`component init`；
2. Agent 原生 Todo 与 `WORKGRAPH.yaml` 重复；
3. CLI 状态可能与代码、测试和 Agent 实际判断漂移；
4. Skill 围绕 CLI 工作，而不是围绕用户目标工作；
5. 所有任务被迫登记，低风险工作也承担完整治理成本；
6. 安装阶段创建大量空目录和状态文件；
7. Harness 从增强 Agent 变成约束和接管 Agent。

v0.1.1 已完成第二控制面的移除。v0.3.0 不改变这一运行模型，只重构 Harness 材料的安装、加载和语言边界。

---

## 3. 设计目标

### 3.1 核心目标

1. Codex 与 Claude Code 是当前支持的原生 Agent，也是项目工作的唯一运行控制面；
2. 用户通过自然语言或显式调用 `autogo-work-continue`、`autogo-harness-evolve` 表达意图；
3. Agent 根据上下文和 R0-R3 风险自主选择 Skill、制品和验证强度；
4. `PROGRESS.md` 由 Agent 在首次真实工作开始时创建并作为循环入口；Plan、Spec、Doc 和组件治理文件由 Agent 自动创建和更新；
5. `autogo` 只负责 Harness 的安装、更新和迁移；
6. 目标项目不安装用户可见 Harness Runtime 或 CRUD CLI；
7. 所有真实项目工作在 Progress 中保持最小 Objective → Plan → Spec 状态；低风险工作不创建长篇制品，复杂工作才逐渐引入正式 Spec、Design、Plan、Review 和可选 Workgraph；
8. 保留分层治理树、Skill Graph、风险工作流、Evidence 和受控演进；
9. 确定性工具只处理机械问题，不能拥有策略和编排权；
10. 体系可安全安装到已有项目，保留用户内容和本地修改；
11. 默认安装 Codex 适配，用户可显式选择 Claude Code，同一项目允许二者共存；
12. Harness 材料作为独立资源包在 Go 源码外维护，运行时从固定安装目录加载并严格校验；
13. 语言是资源包内的一级路由维度，MVP 默认且仅支持 `zh-CN`，结构允许后续增加 `en-US`；
14. 支持 macOS 和 Linux，不维护 Windows 安装路径。

### 3.2 质量目标

- **AI-Native**：日常入口是自然语言目标，而不是项目管理命令；
- **一致性**：Progress 是原生 Agent 维护的可恢复工作视图，不建立独立于原生 Agent 的第二控制面；
- **完备性**：复杂任务能从目标追溯到实现和 Evidence；
- **简洁性**：不因模板存在而创建无价值制品；
- **可验证性**：完成结论可复核；
- **可逆性**：安装、升级和高风险工作都有备份或恢复路径；
- **可移植性**：`autogo` 使用 Go 标准库，安装和更新不依赖 Python；
- **独立性**：已安装二进制和资源包离开源码仓库后仍能完成完整安装；
- **可维护性**：Skill、模板和治理正文作为原生材料文件维护，Go 只负责加载、校验和安装行为；
- **可演进性**：Harness 可受控优化，但不能削弱自我保护内核。

---

## 4. 非目标

v0.3.0 不负责：

1. 替代 Codex 或 Claude Code 的推理、计划、工具调用和上下文管理；
2. 提供项目根 `./harness` Runtime；
3. 提供用户 Work、Doc、Component、Progress CRUD；
4. 强制所有任务使用 `WORKGRAPH.yaml`；
5. 替代 Git、CI、测试框架、Issue Tracker 或项目管理平台；
6. 为每个目录创建治理文件；
7. 在安装阶段理解业务架构或生成项目任务；
8. 自动执行生产、数据删除、Secret、权限等高风险副作用；
9. 绑定特定语言、框架、数据库或部署平台；
10. 假定所有 Agent 客户端都支持相同的 Slash Command 注册协议；
11. 支持 Codex 与 Claude Code 之外的 Agent；
12. 支持 Windows，或提供 PowerShell 安装脚本；
13. 自动修改用户的 `PATH` 或 Shell 配置。
14. 在中文 MVP 阶段提供英文或中英混合 Harness 内容。

---

## 5. 核心运行架构

`autogo` 位于项目运行循环之外。它从已安装或显式指定的 Harness 资源包加载材料，验证 catalog 和文件哈希后写入目标项目并维护安装元数据，完成后退出，不参与后续任务决策。

```text
┌────────────────────────────────────────────┐
│ Human                                      │
│ 自然语言目标、反馈、关键决策              │
└───────────────────┬────────────────────────┘
                    ▼
┌────────────────────────────────────────────┐
│ Native Agent: Codex / Claude Code          │
│ 理解、风险评估、拆解、编排、工具调用       │
└───────────────────┬────────────────────────┘
                    ▼
┌────────────────────────────────────────────┐
│ Agent Governance File + Skills             │
│ 原则、作用域、流程、Human Gate、Done       │
└───────────────────┬────────────────────────┘
                    ▼
┌────────────────────────────────────────────┐
│ Project Tools + Optional Internal Helpers  │
│ 代码、测试、浏览器、Docker/K8s、索引/校验 │
└────────────────────────────────────────────┘
```

职责：

```text
Human             = Intent Provider + Human Gate
Native Agent       = Control Plane
Governance / Skills = Governance + Workflow Contract
Project Tools      = Execution Plane
Internal Helpers   = Optional Mechanical Assistance
AutoGo             = Install Lifecycle Only
```

内部辅助不得反向变成任务调度器或项目状态机。

---

## 6. 核心原则

### 6.1 Native Agent First

Harness 增强原生 Agent，不复制其控制循环。Agent 决定做什么、为什么做、何时做；Skill 定义怎样做；脚本只保证机械操作准确。

### 6.2 Intent-Driven, Not Command-Driven

用户通过自然语言表达目标。Agent 自动维护任务、文档和状态，不要求用户先登记 Work Item、创建文档或切换状态。

### 6.3 Agent-Decided, Tool-Assisted

风险评估、架构、任务拆解、流程选择和完成判断属于 Agent。工具只处理原子写入、索引、格式和规则链解析等确定性操作。

### 6.4 Progressive Formalization

首次真实项目工作始终创建最小 `PROGRESS.md` 状态；独立的 Spec、Design、Plan、Review、Journal 和 Workgraph 只在风险与复杂度需要时增加。形式化程度随任务升级，不是安装时一次性强加。

### 6.5 自顶向下分解、自底向上验证、逐层收敛

从目标、价值、边界和不变量逐层细化到能力、组件、契约、状态和实施；下层证据反向验证上层假设。小任务从最近稳定层开始，避免 Big Design Up Front。

### 6.6 真实性、最小充分、系统论、生态优先、可验证/可逆/可审计

详细可执行规则由所选 Agent 的根治理文件托管区块定义。Codex 使用 `AGENTS.md`，Claude Code 使用 `CLAUDE.md`。

---

## 7. 安装模型

### 7.1 AutoGo 自身安装

源码构建使用 `go.mod` 声明的 Go 版本。`autogo` 只依赖 Go 标准库。

```bash
make install
```

二进制默认写入 `go env GOBIN`；当 `GOBIN` 为空时写入第一个 `GOPATH` 的 `bin/autogo`。Harness pack 固定写入 `~/.autogo/harness/`。可以分别覆盖资源安装根或二进制目录：

```bash
make install AUTOGO_HOME=/path/to/autogo-home
make install BINDIR=/usr/local/bin
```

`make install` 校验源码资源包，完整暂存后整体替换 `AUTOGO_HOME/harness/`，最后发布二进制。安装不保留多版本目录或激活指针，也不修改 `PATH` 或 Shell 配置；用户必须自行保证 Go binary 路径或自定义 `BINDIR` 位于 `PATH`。

从旧布局升级时，默认安装必须移除 AutoGo 管理的 `AUTOGO_HOME/bin/autogo` 与 `AUTOGO_HOME/packs/`。如果调用者显式将 `BINDIR` 设为 `AUTOGO_HOME/bin`，则该目录是当前发布目标，不得作为旧布局删除。

支持平台为 macOS 和 Linux。项目不提供 Windows 二进制合同、PowerShell 脚本或 Windows 验收。

### 7.2 CLI 合同

安装使用动作选项，不使用子命令：

```text
autogo -i|--install [target]
```

- `target` 可省略，默认使用当前工作目录；
- `-i` 与 `--install` 等价；
- 除帮助和版本查询外，每次调用必须明确指定安装动作；
- `-t|--target DIR` 与位置参数等价，二者不能同时出现。

Agent 通过以下参数选择：

```text
-a, --agent codex|claude-code
```

默认值为 `codex`。目前只接受 `codex` 和 `claude-code`，未知值必须报错并以非零状态退出。

Harness 语言通过全局参数选择：

```text
--lang zh-CN
```

省略时默认 `zh-CN`，别名 `zh` 规范化为 `zh-CN`。中文 MVP 的 pack 只声明 `zh-CN`；`en-US` 必须以非零状态明确拒绝，不得静默回退。CLI 不根据操作系统 locale 自动切换语言。

开发和调试可以使用 `--resource-root DIR` 显式加载未安装的 pack。正常运行优先使用该参数，其次使用 `AUTOGO_RESOURCE_ROOT`，否则加载 `AUTOGO_HOME/harness`（`AUTOGO_HOME` 默认 `~/.autogo`）。资源根不存在、pack Manifest 无效、哈希不匹配、包含 symlink 或 locale 不可用时，在创建目标项目前失败。

安装和更新同时支持 `--dry-run`、`--force` 与 `--no-migrate-legacy`。

### 7.3 AutoGo 负责的工作

1. 从固定资源根加载并校验所选语言的 Harness pack；
2. 根据 Agent 适配器选择目标路径和治理文件名；
3. 安全插入根和 docs 治理区块；
4. 安装 20 个完整 Skill、工作流说明、模板和可选辅助；
5. 写入二进制版本、pack provenance、locale 和 Agent 独立 Manifest；
6. 在升级时保护本地修改并输出冲突候选；
7. 迁移可安全识别的旧 Harness 控制面；

### 7.4 AutoGo 禁止承担

- 项目分析和架构判断；
- 风险评估；
- 创建任务、Spec、Plan 或 Progress；
- 扫描目录并机械创建组件治理文件；
- 安装长期 Runtime；
- 管理 Git、部署或环境；
- 要求用户通过 AutoGo 管理日常任务状态。

`autogo` 是安装生命周期 CLI，不是项目任务控制面。目标项目中不会复制该可执行文件。

---

## 8. 安装后的完整 Harness

`autogo -i` 没有“简洁版/完整版”模式。每次都物化 catalog 中的全部治理区块、Skill、工作流、模板和辅助脚本；项目任务状态和项目专属规则仍由 Agent 根据真实工作创建，不属于另一种 Harness 版本。

### 8.1 Codex

未指定 Agent 时安装 Codex：

```text
project/
├── AGENTS.md
├── .agents/
│   ├── README.md
│   ├── INDEX.md
│   ├── skills/autogo-<name>/SKILL.md
│   ├── workflows/
│   ├── templates/
│   └── internal/
├── .autogo/
│   └── manifests/codex.json
└── docs/
    ├── AGENTS.md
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

### 8.2 Claude Code

显式指定 `--agent claude-code` 时安装：

```text
project/
├── CLAUDE.md
├── .claude/
│   ├── README.md
│   ├── INDEX.md
│   ├── skills/autogo-<name>/SKILL.md
│   ├── workflows/
│   ├── templates/
│   └── internal/
├── .autogo/
│   └── manifests/claude-code.json
└── docs/
    ├── CLAUDE.md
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

### 8.3 单一内容源与 Agent 适配器

- 20 个 Skill 的正文、模板、工作流和治理内容只有一套通用资源；
- Codex 适配器只定义 `.agents/`、`AGENTS.md` 及其相对路径；
- Claude Code 适配器只定义 `.claude/`、`CLAUDE.md` 及其相对路径；
- 两种安装都直接物化完整 Skill，不安装包装文件，不创建 `continue` 或 `evo` 别名；所有 Skill 的名称和父目录统一使用 `autogo-` 前缀；
- Skill 命名遵循 [Agent Skills 规范](https://agentskills.io/specification)：只使用小写字母、数字和连字符，frontmatter `name` 必须等于直接父目录名，因此不采用 `autogo/<group>/<name>`；
- Skill 由 Agent 根据 `name` 和 `description` 自动发现与触发，frontmatter 只保留这两个必需字段；不保存 Harness 版本、类型、风险上限、分组或 Native-Agent 标记等不参与触发的自定义 `metadata`；
- 资源内容中的治理文件名、Skill 根和辅助路径由适配器渲染，不能硬编码为另一种 Agent 的路径。
- Harness 资源不包含版本 token；内容身份由当前 catalog digest 和文件哈希确定。

### 8.4 同项目共存

同一项目可以同时安装 Codex 与 Claude Code。每个 Agent 有独立 Manifest：

```text
.autogo/manifests/codex.json
.autogo/manifests/claude-code.json
```

安装或更新一个 Agent 时，不得认领或覆盖另一个 Agent 的专属管理文件。共享的 `docs/README.md` 使用可独立更新的托管区块，两个治理文件可以同时存在。

locale 是项目级安装属性。已有另一个 Agent Manifest 时，新安装必须使用相同 locale；不一致时在任何写入前拒绝，并要求未来通过覆盖全部已安装 Agent 的项目级语言切换完成变更。中文 MVP 只有 `zh-CN`，暂不提供语言切换动作。

Manifest 是安装生命周期元数据，不是项目工作状态，也不参与 Skill 路由。

首次安装会创建全部标准 docs 工作区及各自的 `README.md`、`INDEX.md`。这些文件使用 create-if-missing 语义：已有内容和权限保持不变，创建后归项目与 Agent 维护，不写入 Agent 管理文件清单。

首次安装不创建：

```text
harness / harness.cmd
.harness/
PROGRESS.md
WORKGRAPH.yaml
任何业务组件治理文件
具体 Spec、Plan、Bug、Review 等任务制品
```

---

## 9. Agent 治理树

Codex 的治理文件名是 `AGENTS.md`，Claude Code 的治理文件名是 `CLAUDE.md`。二者使用相同的层级规则：

```text
个人全局治理
→ 项目根治理文件
→ 父组件治理文件
→ 当前组件治理文件
```

安装后的 `autogo-harness-init` 可以参考所选 Agent 模板目录中的 project context 模板，在根治理文件的 Harness 托管区块之外维护项目自有事实。AutoGo 不推断或填写这些内容。

局部治理文件只在语义组件存在真实特殊约束时创建。判断条件：

- 独立职责或领域不变量；
- 独立构建、测试或部署边界；
- 不同语言或运行时；
- 独立数据、安全或权限约束；
- 明确输入输出契约；
- 特殊验证和运维方式。

局部规则只写增量，可以加强父规则，不能削弱真实性、风险、Human Gate、Evidence、不可逆操作和 Harness 演进审批。

跨组件任务由 Agent 加载所有受影响路径的规则链。可选 `resolve_agents.py` 根据已安装的 Agent 类型解析对应治理文件名，只帮助机械查找，不决定影响范围。

---

## 10. docs 孪生工作域

Skill 与持久知识工作域按领域映射，而不是按动作机械一对一：

| Skill 家族 | 默认工作域 |
|---|---|
| Spec | `docs/specs/` |
| Solution Design | `docs/architecture/` |
| ADR | `docs/decisions/` |
| Plan | `docs/plans/` |
| Review | `docs/reviews/` |
| Bug | `docs/bugs/` |
| E2E | `docs/scenarios/` + 项目现有制品目录 |
| Operations | `docs/operations/` |
| Close / Journal | `docs/journal/` |
| Session Review / Evolution | `docs/harness/evolution/` |

标准工作区由 `autogo -i` 一次性初始化，并同时生成：

```text
README.md  = 稳定使用说明
INDEX.md   = 动态制品索引
```

这些目录不是空占位：每个工作区都有领域说明和初始索引。初始化文件仅在缺失时创建，现有内容与权限不被重复安装或 `--force` 覆盖。Agent 可以直接维护索引，也可调用所选 Agent `internal/` 目录中的 `build_index.py`；用户不执行文档命令。具体任务制品仍由 Skill 按真实工作创建。

---

## 11. Progress 驱动的项目状态

### 11.1 唯一工作循环入口

AutoGo 安装器不预建任务。Agent 在首次真实项目工作开始时读取或创建根 `PROGRESS.md`，此后每轮固定执行：

```text
Read / Reconcile Progress
→ Select one ready Spec from its parent Plan
→ Execute the minimum Skill path
→ Verify and record Evidence
→ Update Spec AC + Plan Checklist
→ Write back Progress
→ Promote dependency-satisfied Specs to ready
→ Select the next ready Spec
```

只有所有工作完成、明确阻塞、Human Gate、风险升级或用户要求停止时才退出循环。Progress 是 Agent 维护的恢复视图；Git、代码、测试和运行状态仍是实际事实，发现漂移时必须先修正 Progress。

### 11.2 Objective → Plan → Spec

Progress 使用以下父子关系：

```text
Objective
└── Plan
    ├── Spec
    └── Spec
```

Plan 是父工作单元，管理子 Spec 清单、依赖、执行顺序、Checklist 和汇总完成；Spec 是最小可独立验收的行为子单元。正式 Plan 使用 `managed_specs`，正式 Spec 使用 `parent_plan`，二者必须与 Progress 一致。一个 Spec 只属于一个父 Plan；跨 Spec 执行依赖可以组成 DAG。

### 11.3 Checklist、Evidence 与状态汇总

Spec 验收项使用稳定 AC ID；Plan Checklist 每项引用 Child Spec / Acceptance ID，非行为性步骤标记为 Plan-level。Implement、TDD、集成、E2E 或 Deploy 只有在验证成功并留下当前 Evidence 后才能打勾。

交付状态严格向上汇总：

- Spec：全部验收项有 Evidence 才能 `verified`；
- Plan：全部未取消子 Spec `verified` 且 Plan Checklist 完成才能 `closed`；
- Objective：全部未取消 Plan `closed` 才能 `closed`。

文档的 `draft/review/approved/superseded` 是制品生命周期，Progress 的 `queued/ready/in_progress/blocked/verified/closed` 是交付状态，不得混用。

### 11.4 R0-R3 与 Workgraph

R0/R1 可以只在 Progress 中保存轻量 Plan/Spec 状态，不创建独立长篇文档；R2/R3 按需创建正式 Spec、Design、Plan、Review、E2E 等制品。只有多 Agent、多 Worktree、复杂依赖、生产变更或确定性协调确有需要时，才创建可选 `WORKGRAPH.yaml`。

即使使用 Workgraph，也仍由原生 Agent 维护，不要求用户 CRUD，不取代 Progress 入口和 Git/测试/运行事实，并可在复杂度下降后简化或归档。

---

## 12. R0-R3 风险工作流

风险取最高维度：影响范围、可逆性、数据与状态、外部副作用、公共契约、安全权限、持续成本、不确定性、验证能力。

| 等级 | 工作流 | 典型验证 | 用户介入 |
|---|---|---|---|
| R0 | Progress → Fast → Write Back / Next | 基础检查 | 通常无 |
| R1 | Progress → Standard → Write Back / Next | 定向测试、自审查 | 产品语义明确时无 |
| R2 | Progress → Strict → Write Back / Next | Spec/Plan、按需 Design、独立 Review、集成/E2E | 关键语义、契约或外部操作 |
| R3 | Progress → Controlled → Write Back / Next | R2 + 预检、备份、回滚、部署后验证和审计 | 副作用前必须 |

无法判断时上调风险；无法验证时不能降级；紧急只能缩小范围，不能绕过安全流程。

---

## 13. Skill 体系

v0.3.0 延续以下 20 个 Skill：

```text
入口与恢复：autogo-change-intake, autogo-work-continue, autogo-investigate
规范：autogo-spec-write, autogo-spec-review
设计：autogo-solution-design, autogo-design-review
计划：autogo-plan-write, autogo-plan-review
实现：autogo-change-implement, autogo-tdd
验证：autogo-change-review, autogo-e2e-run
环境与部署：autogo-env-manage, autogo-deploy
闭环与知识：autogo-change-close, autogo-bug-report, autogo-session-review
Harness：autogo-harness-init, autogo-harness-evolve
```

统一契约包含：

```text
目标
触发条件
输入与发现
输出与持久制品
副作用与 Human Gate
执行步骤
验证与完成
失败、重试与幂等
```

Skill 不重复维护“后续路由”章节。跨 Skill 的主路径、失败回流和旁路能力统一由项目根 `AGENTS.md` 或 `CLAUDE.md` 的“标准运行循环与 Skill 路由”章节承载，避免路由事实散落在 20 份定义中产生漂移。

所有 Skill 都明确自动状态维护原则；进入项目工作循环的 Lifecycle Skill 还必须：

- 从 Progress 读取当前父 Plan、子 Spec 和 Next Action；
- 退出前回写实际状态、Evidence 和下一动作；
- 关闭当前 Spec 后继续领取下一 ready Spec；
- 不要求用户执行 Harness CRUD；
- Review 默认只读；
- 同一失败重复时停止机械重试；
- 范围或风险变化时返回 `autogo-change-intake`。

每个 Agent 都直接获得这 20 个完整 Skill。Go 源码中的通用 Skill 是唯一正文事实源，根治理区块中的 Skill Graph 是跨 Skill 路由的唯一图谱事实源；Agent 适配器只改变安装路径和需要渲染的治理文件名。

---

## 14. 恢复工作

恢复现场时使用自然语言或显式调用 `autogo-work-continue`。AutoGo 不安装 `continue` 别名 Skill，也不依赖客户端私有的斜杠命令映射。

恢复优先级：

```text
当前 Git / 代码 / 测试 / 运行状态
> 已批准 Spec / Design / Plan
> PROGRESS / 可选 WORKGRAPH
> Journal / 会话总结 / 模型记忆
```

流程：

1. 确认项目、分支、Worktree 和 Diff；
2. 加载所选 Agent 的受影响治理链；
3. 读取 Progress、可选 Workgraph 和相关制品；Progress 不存在或损坏时从当前用户目标、Plan/Spec、Git 和 Evidence 重建最小 Objective → Plan → Spec；
4. 用当前代码、测试和环境对账历史记录并修正陈旧状态；
5. 从当前父 Plan 领取最高优先级、依赖已满足的一个 ready Spec；
6. 执行该 Spec 的最小 Skill 路径，只有 Evidence 成立时更新 Checklist；
7. 关闭当前 Spec 后回写 Progress 并汇总父 Plan，将依赖已满足的 queued Spec 转为 ready；存在下一 ready Spec 时继续；
8. 直到全部完成、阻塞、风险升级、Human Gate 或用户要求停止才写入最终恢复点并退出。

---

## 15. Harness 演进

演进 Harness 时使用自然语言或显式调用 `autogo-harness-evolve`。AutoGo 不安装 `evo` 别名 Skill。`autogo-harness-evolve` 默认使用 Proposal 模式：

```text
Observation
→ Candidate
→ Evolution Proposal
→ Review / Human Gate
→ Apply
→ Historical Replay
→ Promote / Rollback
```

只有重复问题、高严重度问题、明确规则冲突或可确定性自动化的问题，才提升为 Proposal。

不可自动削弱的自我保护内核：

- 真实性与证据；
- R0-R3 风险模型；
- Human Gate；
- 不可逆操作规则；
- Harness 演进审批本身；
- Native-Agent-First / No User-Facing Runtime。

每次 Proposal 报告复杂度 Delta，优先删除、合并和自动化，不以增加规则作为默认答案。

---

## 16. 可选内部辅助

AutoGo 将以下三个 Python 脚本作为资源包的 `common` 材料，安装到所选 Agent 的 `internal/` 目录：

### 16.1 `build_index.py`

扫描已初始化 docs 工作区的 Markdown Front Matter，更新 `INDEX.md` 托管区块。它不创建工作区或具体任务文档。

### 16.2 `resolve_agents.py`

根据一个或多个受影响路径和当前 Agent 适配器，列出应加载的治理文件。影响范围仍由 Agent 判断。

### 16.3 `validate_harness.py`

检查：

- 根托管区块；
- 20 个 Skill 和必需章节；
- 根 Progress 生命周期标记、Plan/Spec 模板父子关系和 Lifecycle Skill 的 Progress 接入点；
- 10 个标准 docs 工作区及其 README/INDEX；
- 组件治理文件的父引用；
- 遗留项目根 Runtime。

它不创建任务、不修改业务状态、不判定风险和完成。

这些脚本只使用 Python 标准库。安装和更新 Harness 不依赖 Python；只有实际调用辅助脚本时才需要 Python 3。内部脚本是优化项，不是正常工作的强依赖。

### 16.4 外置资源包组织

Harness 发行材料不得作为 Go raw string 或生成代码维护。仓库源码结构为：

```text
harness/
├── pack.json
├── common/
│   └── internal/*.py
└── locales/
    └── zh-CN/
        ├── blocks/
        ├── skills/
        ├── templates/
        ├── workspaces/
        ├── workflows/
        ├── internal/README.md
        ├── README.md
        └── INDEX.md
```

`pack.json` 是资源 catalog 的唯一 owner，必须声明 schema、pack 名称、默认/支持 locale，以及每项资源的稳定 ID、file/seed/block 类型、common/locale 作用域、源路径、目标路径、文件模式、托管区块名和 `digests`。它不声明 Harness 版本或最低兼容 AutoGo 版本。common 资源使用 `common` digest，语言资源为每个 supported locale 保存独立 SHA-256；因此后续增加英文只需补完整目录和对应 digest，不改变 schema。

- `locales/<locale>/` 是语言一级路由维度；MVP 只包含 `zh-CN`；
- 不随语言变化的三项 Python 脚本位于 `common/`，不能为每种语言复制；
- 所有 locale 必须满足同一 catalog 结构；新增 `en-US` 时只能增加完整翻译目录并扩展 `supported_locales`，不能产生中英混合 fallback；
- `internal/resources/` 只实现 pack 发现、Manifest 解析、locale 规范化、哈希/路径/symlink 校验和内存 Catalog；
- Agent Adapter、事务安装、备份、冲突、本地修改保护和历史布局迁移继续由 Go 负责；
- 未显式指定 `--resource-root` 时，运行路径不得读取仓库 `harness/` 或其他源码文件；不得保留编译期资源 fallback。

`make install` 必须把 binary 发布到 Go binary 路径或显式 `BINDIR`，并把 pack 整体替换到 `AUTOGO_HOME/harness`。从 `temp/` 运行的验收只能通过隔离安装根读取 pack；显式 `--resource-root` 只用于单独的开发调试用例。

---

## 17. 安装、更新与冲突策略

### 17.1 托管区块

根治理文件、docs 治理文件和 `docs/README.md` 使用明确标记。Codex 与 Claude Code 的标记必须能够共存。AutoGo 只更新所选 Agent 的托管区块，保留外部项目内容和另一种 Agent 的区块。

### 17.2 管理文件

所选 Agent 目录中的管理文件使用 SHA-256 Manifest：

- 当前文件等于上次安装内容：安全更新；
- 当前文件与候选相同：不变；
- 当前文件有本地修改：默认保留；
- 同时存在上游变化：候选写入 `.autogo/conflicts/`；
- `--force` 时先备份再替换。

备份写入 `.autogo/backups/`。备份和冲突路径按 Agent 与安装批次隔离，不能因同一秒内安装两种 Agent 而相互覆盖。

docs 工作区 README/INDEX 属于 project seed，不属于上述 Agent 管理文件：路径缺失时事务性创建，路径已存在时无条件保留内容和权限；`--force` 也不能取得其覆盖或删除权。seed 不写入 Agent Manifest，具体任务制品同样归项目所有。

### 17.3 Manifest 边界

Manifest 位于 `.autogo/manifests/<agent>.json`，其中 `<agent>` 是 `codex` 或 `claude-code`。schema 2 至少记录 `autogo_version`、`harness_pack`、`locale`、`catalog_digest`、Agent 类型、管理文件哈希和托管区块哈希，不记录 Harness 版本。只改变 `autogo_version` 不能重写未变化的 Harness 内容。Manifest 只用于安装、更新、迁移和冲突保护，不是 Workgraph、Progress、Agent Memory 或项目控制状态。

读取 Manifest 时必须按所选 Agent 的当前资源目录和显式历史 tombstone 校验路径、区块名与 SHA-256 格式，不能仅凭“位于项目根内”就取得删除权。schema 1 Manifest 视为历史中文安装并在成功重装后升级为 schema 2。资源改名或移除时，历史路径至少保留一个兼容窗口，安装器先备份再清理旧文件或区块。

---

## 18. 历史布局迁移

AutoGo 安装时默认尝试迁移可安全识别的旧 Harness 管理文件和控制面：

- 项目根 `harness`、`harness.cmd`；
- `.harness/runtime/`；
- `.harness/config.yaml` 和旧安装 Manifest；
- 不再使用的 YAML Workflow 与 Runtime Schema。

修改或删除前必须备份。只有旧 Manifest 哈希匹配、托管区块标记匹配，或文件具有明确的旧 Runtime 签名时才自动处理。`--no-migrate-legacy` 完全跳过该步骤。

旧版 `.agents/HARNESS-MANIFEST.json` 按 Agent 分步迁移：Codex 只接管 `.agents/` 投影，Claude Code 只接管 `.claude/` 包装投影。删除旧共享 Manifest 前，安装器必须逐项证明其中不再存在哈希仍等于旧值的文件或托管区块；当前候选已落盘、旧项已删除，或内容已变为项目本地修改，才算该项不再待迁移。仅由 `--no-migrate-legacy` 生成新的 Agent Manifest 不代表旧投影已经迁移。旧 Claude 包装文件只有在归属明确且未被本地修改时，才可以被完整 Claude Skill 替换。

v0.2.0 将 20 个 Skill 改为 `autogo-` 前缀。旧无前缀目录属于显式 tombstone：哈希匹配时先备份再清理，同时创建新前缀目录；有本地修改时保留旧文件但不把它写入新的管理清单。

对于旧 `.harness/manifest.json`，Claude Code 先安装时只能迁移公共的项目根 Runtime，必须保留 `.agents/` 投影和旧 Manifest，直到后续 Codex 安装完成其归属迁移。任何 Agent 的迁移都不能消费另一 Agent 尚未接管的路径。

必须保留：

- 业务代码和项目自有文件；
- `PROGRESS.md` 与 `WORKGRAPH.yaml`；
- 已有 docs 制品；
- 本地修改文件；
- `.harness/` 下无法确认归属的 Evidence 和用户数据。

升级后，`autogo-work-continue` 应在下一次使用时对账旧 Progress/Workgraph，并按当前复杂度选择继续使用、简化或归档。

---

## 19. 完成定义

Agent 宣称任务完成前必须：

1. 当前范围内验收标准满足；
2. 受影响测试、静态检查或运行验证通过；
3. Spec、Design、Plan、代码、文档和运行状态完成对账；
4. R3 具备回滚/恢复 Evidence；
5. Spec 验收项和 Plan Checklist 逐项由当前 Evidence 支持；
6. Progress、Journal 或可选 Workgraph 与实际状态一致，Spec → Plan → Objective 已正确汇总；
7. 已选择下一 ready Spec 继续，或明确记录全部完成、阻塞、Human Gate、风险升级或停止原因；
8. 剩余问题、范围外发现和未验证项明确；
9. 没有通过 Harness 状态替代当前代码和测试事实。

---

## 20. 验收标准

### 20.1 CLI 与平台

- `make install` 默认把 binary 写入 `go env GOBIN` 或首个 `GOPATH/bin`，把 Harness pack 写入 `~/.autogo/harness/`，`AUTOGO_HOME` 和 `BINDIR` 可以覆盖；
- `make install` 成功时只输出安装成功、binary 路径和 Harness 路径，不回显资源检查、目录检查、构建或整体替换过程；失败时保留实际错误输出；
- 每次安装完整暂存并整体替换 Harness 目录，不保留多版本或激活指针，不修改 `PATH` 或 Shell 配置；
- 从旧布局升级时清理 `AUTOGO_HOME/bin/autogo` 和 `AUTOGO_HOME/packs/`，显式指向 `AUTOGO_HOME/bin` 的 `BINDIR` 除外；
- `autogo -i|--install [target]` 可用，`target` 默认当前目录；
- `-a|--agent` 默认 `codex`，显式 `claude-code` 可用，未知 Agent 拒绝执行；
- `--lang` 默认 `zh-CN`，`zh` 可规范化，中文 MVP 对 `en-US` 明确拒绝；
- `--resource-root` 可用于调试；正常运行从 `AUTOGO_HOME/harness` 加载，资源缺失或损坏时在目标写入前 fail closed；
- Linux 与 macOS 的 amd64/arm64 构建通过；运行验收以当前宿主为准，发行物和现行文档不包含 Windows 支持入口。

### 20.2 首次安装与共存

- Codex 安装保留已有 `AGENTS.md` 内容，只创建 Codex 路径和 `.autogo/manifests/codex.json`；
- Claude Code 安装保留已有 `CLAUDE.md` 内容，只创建 Claude Code 路径和 `.autogo/manifests/claude-code.json`；
- 两种安装都一次性安装完整 catalog：43 个 Agent 文件资源、20 个 docs 初始化 seed 和 3 个托管区块，其中包含 20 个完整 Skill、工作流、模板、可选辅助及 10 个标准 docs 工作域；所有 Skill 的目录名、frontmatter 名称和 Graph 引用均使用 `autogo-` 前缀；
- 每个 Skill 的 frontmatter 只包含 `name` 和 `description`，不存在自定义 `metadata`；
- Claude Code Skill 不引用缺失的 `.agents/skills/`，也不生成别名；
- 同项目安装两种 Agent 后可以分别更新；
- 同项目两种 Agent 的 locale 必须一致；
- 首次安装创建全部标准 docs 工作区及其 README/INDEX，但不创建项目根 Runtime、`.harness/`、Progress、Workgraph、具体任务制品或业务组件规则；
- docs 初始化 seed 只在文件缺失时创建；已有内容、权限以及后续项目修改在重复安装和 `--force` 下均保持不变；
- 安装后结构校验通过。

### 20.3 更新与冲突

- 重复安装不重复插入区块；
- 未修改管理文件保持不变；
- 本地修改不被静默覆盖；
- 上游冲突写入 `.autogo/conflicts/`；
- force 替换和迁移前的备份写入 `.autogo/backups/`；
- dry-run 对已有目标和缺失目标都不产生写入。

### 20.4 历史布局迁移

- 可识别的项目根 CLI 和 Runtime 被备份后移除；
- 旧 Codex Manifest 可以迁移到 agent-neutral 状态目录；
- 可识别且未修改的 Claude 包装文件可以替换为完整 Skill；
- `PROGRESS.md`、`WORKGRAPH.yaml`、docs 制品和本地修改文件保留；
- 无法识别归属的 `.harness/manifest.json` 不被认领；
- `--no-migrate-legacy` 不执行迁移。

### 20.5 外置资源与独立运行

- Go 源码不包含 Skill、模板、治理区块、工作流或辅助脚本正文；
- `harness/pack.json` 可枚举 43 个 Agent 文件资源、20 个 docs 初始化 seed 和 3 个托管区块，不缺项、不重复，并校验模式和 SHA-256；
- `harness/locales/zh-CN/` 完整存在，`common/` 只保存不需要翻译的资源，当前不发布 `en-US`；
- 安装后的二进制只读取 `AUTOGO_HOME/harness`，不读取仓库 `harness/` 或其他源码文件；
- pack Manifest、资源哈希、路径、symlink 或 locale 无效时拒绝执行，且不创建目标项目；
- 项目 Manifest schema 2 记录 pack、locale 和 catalog digest，不包含 Harness 版本；旧 schema 1 可安全升级；
- 在项目根目录构建并安装待验收 binary/pack 后，从 `temp/` 作为当前工作目录、仅通过 `PATH` 调用 `autogo`，仍可完成安装和重复更新；重复 `make install` 必须清除旧 Harness 目录中的陈旧资源；
- 安装和更新在没有 Python 的环境中可运行；三项辅助脚本的 Python 依赖只在脚本被调用时出现。

### 20.6 temp 验收边界

`temp/` 承载隔离的 `autogo-home/`、`go-bin/` 和端到端验收目标项目。验收必须以 `AUTOGO_HOME=temp/autogo-home BINDIR=temp/go-bin` 执行真实 `make install`，再进入 `temp/` 通过 `PATH` 调用该 binary，检查固定 Harness 目录的整体替换、生成目录、文件内容、Manifest、幂等更新、中文 locale 和两种 Agent 共存结果。除显式 `--resource-root` 调试用例外，不得读取仓库资源；不得在 `temp/` 中复制项目源码、执行 Go 编译或放置模块/构建缓存。

Go 单元测试、竞态检查、静态检查、Linux/macOS 交叉构建和文件清单检查在项目根目录正常执行。跨平台运行结果只按实际执行的宿主声明；任何未执行项必须明确标记，不能记录为 PASS。端到端验收结束后保留 `temp/autogo-home/`、`temp/codex-project/`、`temp/claude-project/` 与 `temp/coexist-project/`，作为可直接检查的安装与生成结果。

### 20.7 Agent 原生行为

- `autogo-change-intake` 自动选择制品和状态强度；
- `autogo-harness-init` 在首次真实工作时创建最小 Objective → Plan → Spec，再按项目事实创建组件规则，并复用已初始化工作区创建具体制品；
- `autogo-change-intake`、`autogo-work-continue` 和 Close 流程以 Progress 为入口/出口，自动循环领取 ready Spec；
- Plan 的 `managed_specs`、Spec 的 `parent_plan`、Plan Checklist 与 Spec AC 可以完整追溯；
- Implement/TDD/E2E/Deploy 只有 Evidence 成立后才勾选，Close 严格汇总 Spec → Plan → Objective；
- `autogo-harness-evolve` 默认 Proposal，不能自动削弱治理内核；
- 用户可以只通过自然语言完成正常项目工作。

---

## 21. 后续演进边界

未来可以增加更多 Agent 适配器、更丰富的历史场景回放、可选 CI 校验和更强的多 Agent 协议。新增适配器只能增加路径和文件名映射，不能复制一套 Harness 工作流正文。

但任何演进都必须继续满足：

```text
Native Agent 是控制面
用户不做 Harness CRUD
形式化按风险渐进
内部工具不拥有策略
证据和 Human Gate 不被削弱
```

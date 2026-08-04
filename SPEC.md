---
id: SPEC-HARNESS-001
kind: spec
title: Personal Agent Harness v0.1.1
status: approved
version: 0.1.1
created_at: 2026-08-04
updated_at: 2026-08-04
---

# Personal Agent Harness v0.1.1 Specification

## 1. 文档目的

本文定义 Personal Agent Harness v0.1.1 的目标、边界、运行模型、安装结构、治理树、风险工作流、Skill 契约、渐进式项目状态、docs 孪生工作域、`/continue`、`/evo`、内部辅助、升级迁移和验收标准。

v0.1.1 是 v0.1 系列的纠偏版本。它保留 v0.1.0 中有价值的工程原则、风险模型、Skill 和文档思想，同时移除项目内 CLI、强制 Workgraph 和人工 CRUD 运行方式。

核心定位：

> **Native Agent First，Human Control；Intent-Driven，Skill-Guided；Progressive Formalization，Evidence-Closed。**

中文表达：

> **原生 Agent 是唯一控制面；用户表达意图，Agent 自主决策，Skill 约束流程，工具只做机械辅助；按风险渐进形式化，以证据完成闭环。**

---

## 2. 背景与 v0.1.0 问题

v0.1.0 建立了根与组件 `AGENTS.md`、R0–R3 风险模型、20 个 Skill、Spec/Design/Plan 分层、docs 工作域、项目进度和确定性校验，方向总体正确。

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

v0.1.1 的首要任务是移除该第二控制面。

---

## 3. 设计目标

### 3.1 核心目标

1. Codex、Claude Code 等原生 Agent 是唯一运行控制面；
2. 用户只通过自然语言和必要的 `/continue`、`/evo` 表达意图；
3. Agent 根据上下文和 R0–R3 风险自主选择 Skill、制品和验证强度；
4. Work、Doc、Progress、Component AGENTS 由 Agent 自动创建和更新；
5. 安装器只负责一次性安装、更新、迁移和卸载；
6. 目标项目不安装用户可见 Harness Runtime 或 CRUD CLI；
7. 低风险工作保持轻量，复杂工作才逐渐引入 Spec、Design、Plan、Progress 和可选 Workgraph；
8. 保留 AGENTS 树、Skill Graph、风险工作流、Evidence 和受控演进；
9. 确定性工具只处理机械问题，不能拥有策略和编排权；
10. 体系可安全安装到已有项目，保留用户内容和本地修改。

### 3.2 质量目标

- **AI-Native**：日常入口是自然语言目标，而不是项目管理命令；
- **一致性**：不建立与原生 Agent 重复的控制状态；
- **完备性**：复杂任务能从目标追溯到实现和 Evidence；
- **简洁性**：不因模板存在而创建无价值制品；
- **可验证性**：完成结论可复核；
- **可逆性**：安装、升级和高风险工作都有恢复路径；
- **可移植性**：发行安装器只依赖 Python 标准库；
- **可演进性**：Harness 可受控优化，但不能削弱自我保护内核。

---

## 4. 非目标

v0.1.1 不负责：

1. 替代 Codex、Claude Code 或其他 Agent 的推理、计划、工具调用和上下文管理；
2. 提供项目根 `./harness` Runtime；
3. 提供用户 Work、Doc、Component、Progress CRUD；
4. 强制所有任务使用 `WORKGRAPH.yaml`；
5. 替代 Git、CI、测试框架、Issue Tracker 或项目管理平台；
6. 为每个目录创建 `AGENTS.md`；
7. 在安装阶段理解业务架构或生成项目任务；
8. 自动执行生产、数据删除、Secret、权限等高风险副作用；
9. 绑定特定语言、框架、数据库或部署平台；
10. 假定所有 Agent 客户端都支持相同的 Slash Command 注册协议。

---

## 5. 核心运行架构

```text
┌────────────────────────────────────────────┐
│ Human                                      │
│ 自然语言目标、反馈、关键决策              │
└───────────────────┬────────────────────────┘
                    ▼
┌────────────────────────────────────────────┐
│ Native Agent: Codex / Claude Code / ...    │
│ 理解、风险评估、拆解、编排、工具调用       │
└───────────────────┬────────────────────────┘
                    ▼
┌────────────────────────────────────────────┐
│ AGENTS.md + Skills                         │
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
AGENTS / Skills    = Governance + Workflow Contract
Project Tools      = Execution Plane
Internal Helpers   = Optional Mechanical Assistance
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

只在风险、复杂度和跨会话需求需要时增加持久结构。形式化程度随任务升级，不是安装时一次性强加。

### 6.5 自顶向下分解、自底向上验证、逐层收敛

从目标、价值、边界和不变量逐层细化到能力、组件、契约、状态和实施；下层证据反向验证上层假设。小任务从最近稳定层开始，避免 Big Design Up Front。

### 6.6 真实性、最小充分、系统论、生态优先、可验证/可逆/可审计

详细可执行规则由根 `AGENTS.md` 托管区块定义。

---

## 7. 安装模型

### 7.1 唯一人类工具

发行包包含一个项目外部安装器：

```bash
./install.sh /path/to/project
```

Windows 使用：

```powershell
.\install.ps1 -Target C:\path\to\project
```

该工具只负责：

1. 安全插入根和 docs 治理区块；
2. 安装 Skills、工作流说明、模板和可选辅助；
3. 写入安装版本和 Manifest；
4. 在升级时保护本地修改并输出冲突候选；
5. 迁移可安全识别的 v0.1.0 控制面；
6. 通过发行包中的 `uninstall.sh` / `uninstall.ps1` 卸载未修改的 Harness 管理文件。

### 7.2 安装器禁止承担

- 项目分析和架构判断；
- 风险评估；
- 创建任务、Spec、Plan 或 Progress；
- 扫描目录并机械创建组件 `AGENTS.md`；
- 安装长期 Runtime；
- 管理 Git、部署或环境；
- 要求用户在日常工作中继续调用安装器。

---

## 8. 安装后的最小目录

```text
project/
├── AGENTS.md
├── .agents/
│   ├── VERSION
│   ├── HARNESS-MANIFEST.json
│   ├── README.md
│   ├── INDEX.md
│   ├── skills/
│   ├── workflows/
│   ├── templates/
│   └── internal/
├── CLAUDE.md
├── .claude/skills/<name>/SKILL.md   # 20 个适配包装 + continue/evo 别名
└── docs/
    ├── AGENTS.md
    └── README.md
```

Manifest 是安装生命周期元数据，不是项目工作状态，也不参与 Skill 路由。

### 8.1 Agent 客户端兼容层

- `.agents/skills/<name>/SKILL.md` 是唯一规范 Skill 源；每个 Skill Front Matter 包含简洁的 `name` 和 `description`。
- `.claude/skills/<name>/SKILL.md` 是轻量适配包装，通过 `${CLAUDE_PROJECT_DIR}` 读取对应规范 Skill，不复制工作流正文；`continue` 与 `evo` 仅是指向规范 Skill 的手动命令别名。
- `CLAUDE.md` 只包含读取根与局部 `AGENTS.md` 的兼容桥。
- 适配层不包含任务状态、编排逻辑或 Runtime，因此不形成第二控制面。

Fresh Install 不创建：

```text
harness / harness.cmd
.harness/
PROGRESS.md
WORKGRAPH.yaml
docs/specs/、docs/plans/ 等工作区
任何组件 AGENTS.md
```

---

## 9. AGENTS 治理树

规则链：

```text
个人全局 AGENTS
→ 项目根 AGENTS.md
→ 父组件 AGENTS.md
→ 当前组件 AGENTS.md
```

安装后的 `harness-init` 可以参考 `.agents/templates/project/AGENTS.project-context.md.tmpl`，在根 `AGENTS.md` 的 Harness 托管区块之外维护项目自有事实；安装器不推断或填写这些内容。

局部 `AGENTS.md` 只在语义组件存在真实特殊约束时创建。判断条件：

- 独立职责或领域不变量；
- 独立构建、测试或部署边界；
- 不同语言或运行时；
- 独立数据、安全或权限约束；
- 明确输入输出契约；
- 特殊验证和运维方式。

局部规则只写增量，可以加强父规则，不能削弱真实性、风险、Human Gate、Evidence、不可逆操作和 Harness 演进审批。

跨组件任务由 Agent 加载所有受影响路径的规则链。可选 `resolve_agents.py` 只帮助机械解析，不决定影响范围。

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

工作区由对应 Skill 在首次需要时创建，并同时生成：

```text
README.md  = 稳定使用说明
INDEX.md   = 动态制品索引
```

安装器不创建上述空目录。Agent 可以直接维护索引，也可调用 `build_index.py`。用户不执行文档命令。

---

## 11. 渐进式项目状态

### 11.1 R0

不创建持久任务对象。完成操作和基础验证后直接返回。

### 11.2 R1

优先使用 Agent 原生 Todo、简短 Plan 或必要 Journal。通常在一次会话内闭环，不创建全局进度文件。

### 11.3 R2

当任务需要跨阶段、跨会话或全局协调时，由 Agent 自动创建/更新根 `PROGRESS.md`；单次会话可闭环的 R2 任务不强制创建。推荐表达：

```text
Objective
└── Workstream
    └── Change
```

分解关系是树；跨 Change 的执行依赖可以是 DAG。低层文件修改 Checklist 位于 Plan，不塞入全局进度。

### 11.4 R3 / 多 Agent

只有多 Agent、多 Worktree、复杂依赖、生产变更或确定性协调确有需要时，Agent 才从模板创建可选 `WORKGRAPH.yaml`。

即使使用 Workgraph：

- 仍由原生 Agent维护；
- 不要求用户 CRUD；
- 不取代 Git、测试和运行事实；
- 可在复杂度下降后简化或归档；
- `PROGRESS.md` 可作为人类视图，但不强制由 CLI 生成。

---

## 12. R0–R3 风险工作流

风险取最高维度：影响范围、可逆性、数据与状态、外部副作用、公共契约、安全权限、持续成本、不确定性、验证能力。

| 等级 | 工作流 | 典型验证 | 用户介入 |
|---|---|---|---|
| R0 | Fast | 基础检查 | 通常无 |
| R1 | Standard | 定向测试、自审查 | 产品语义明确时无 |
| R2 | Strict | Spec/Plan、按需 Design、独立 Review、集成/E2E | 关键语义、契约或外部操作 |
| R3 | Controlled | R2 + 预检、备份、回滚、部署后验证和审计 | 副作用前必须 |

无法判断时上调风险；无法验证时不能降级；紧急只能缩小范围，不能绕过安全流程。

---

## 13. Skill 体系

v0.1.1 提供 20 个 Skill：

```text
入口与恢复：change-intake, work-continue, investigate
规范：spec-write, spec-review
设计：solution-design, design-review
计划：plan-write, plan-review
实现：change-implement, tdd
验证：change-review, e2e-run
环境与部署：env-manage, deploy
闭环与知识：change-close, bug-report, session-review
Harness：harness-init, harness-evolve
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
后续路由
```

所有 Skill 都明确：

- 状态与文档由 Agent 自动维护；
- 不要求用户执行 Harness CRUD；
- Review 默认只读；
- 同一失败重复时停止机械重试；
- 范围或风险变化时返回 `change-intake`。

---

## 14. `/continue`

`/continue` 是 `work-continue` 的自然语言别名，不是 Shell 命令。

恢复优先级：

```text
当前 Git / 代码 / 测试 / 运行状态
> 已批准 Spec / Design / Plan
> PROGRESS / 可选 WORKGRAPH
> Journal / 会话总结 / 模型记忆
```

流程：

1. 确认项目、分支、Worktree 和 Diff；
2. 加载受影响 AGENTS 链；
3. 读取存在的 Progress/Workgraph 和相关制品，不存在则不强制创建；
4. 用当前代码、测试和环境对账历史记录；
5. 修正陈旧状态；
6. 选择最高优先级未阻塞动作；
7. 直接继续到完成、阻塞、风险升级或 Human Gate；
8. 写入最小恢复点。

---

## 15. `/evo`

`/evo` 是 `harness-evolve` 的自然语言别名。默认 Proposal 模式：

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
- R0–R3 风险模型；
- Human Gate；
- 不可逆操作规则；
- Harness 演进审批本身；
- Native-Agent-First / No User-Facing Runtime。

每次 Proposal 报告复杂度 Delta，优先删除、合并和自动化，不以增加规则作为默认答案。

---

## 16. 可选内部辅助

安装以下标准库脚本：

### 16.1 `build_index.py`

扫描已有 docs 工作区 Markdown Front Matter，更新 `INDEX.md` 托管区块。它不决定是否创建文档或工作区。

### 16.2 `resolve_agents.py`

根据一个或多个受影响路径列出应加载的 AGENTS 文件。影响范围仍由 Agent 判断。

### 16.3 `validate_harness.py`

检查：

- 根托管区块；
- 20 个 Skill 和必需章节；
- docs 活跃工作区 README/INDEX；
- 组件 AGENTS 父引用；
- 遗留项目根 Runtime。

它不创建任务、不修改业务状态、不判定风险和完成。

内部脚本均是优化项，而非正常工作的强依赖。

---

## 17. 安装、更新与冲突策略

### 17.1 托管区块

根 `AGENTS.md`、`docs/AGENTS.md` 和 `docs/README.md` 使用明确标记。安装器只更新标记内部内容，保留外部项目内容。

### 17.2 管理文件

`.agents/` 管理文件使用 SHA-256 Manifest：

- 当前文件等于上次安装版本：安全升级；
- 当前文件与候选相同：不变；
- 当前文件有本地修改：默认保留；
- 同时存在上游变化：候选写入 `.agents/.install-conflicts/`；
- `--force` 时先备份再替换。

### 17.3 Manifest 边界

`HARNESS-MANIFEST.json` 只用于：安装、更新、冲突保护和卸载。它不是 Workgraph、Progress、Agent Memory 或项目控制状态。

---

## 18. v0.1.0 迁移

新版安装器默认尝试移除可安全识别的旧控制面：

- 项目根 `harness`、`harness.cmd`；
- `.harness/runtime/`；
- `.harness/config.yaml` 和旧安装 Manifest；
- 不再使用的 YAML Workflow 与 Runtime Schema。

删除前备份，只有旧 Manifest 哈希匹配或文件具有明确 v0.1 Runtime 签名时才自动处理。

必须保留：

- 业务代码和项目自有文件；
- `PROGRESS.md` 与 `WORKGRAPH.yaml`；
- 已有 docs 制品；
- 本地修改文件；
- `.harness/` 下无法确认归属的 Evidence 和用户数据。

升级后，`work-continue` 应在下一次使用时对账旧 Progress/Workgraph，并按当前复杂度选择继续使用、简化或归档。

---

## 19. 卸载模型

卸载器：

1. 删除未被本地修改的 `.agents` 管理文件；
2. 移除 Harness 托管区块；
3. 保留本地修改的 Harness 文件；
4. 保留项目代码、业务文档、Progress、Workgraph 和已产生的实际制品；
5. 不删除无法确认归属的数据。

---

## 20. 完成定义

Agent 宣称任务完成前必须：

1. 当前范围内验收标准满足；
2. 受影响测试、静态检查或运行验证通过；
3. Spec、Design、Plan、代码、文档和运行状态完成对账；
4. R3 具备回滚/恢复 Evidence；
5. 必要 Progress、Journal 或可选 Workgraph 与实际状态一致；
6. 剩余问题、范围外发现和未验证项明确；
7. 没有通过 Harness 状态替代当前代码和测试事实。

---

## 21. 验收标准

### 21.1 Fresh Install

- 保留已有 `AGENTS.md` 内容；
- 安装 20 个 Skill、工作流、模板和可选辅助；
- 只创建 docs 根入口；
- 不创建项目根 Runtime、`.harness/`、Progress、Workgraph、docs 子工作区或组件规则；
- 安装后结构校验通过。

### 21.2 Idempotent Update

- 重复安装不重复插入区块；
- 未修改管理文件保持不变；
- 本地修改不被静默覆盖；
- 上游冲突生成候选和备份。

### 21.3 v0.1.0 Migration

- 可识别的项目根 CLI 和 Runtime 被备份后移除；
- `PROGRESS.md`、`WORKGRAPH.yaml` 和 docs 制品保留；
- 本地修改的旧文件保留；
- 新 Skills 不引用用户 CRUD 命令。

### 21.4 Agent-Native Behavior

- `change-intake` 自动选择制品和状态强度；
- `harness-init` 按项目事实懒创建组件规则与工作区；
- `/continue` 不依赖 CLI 状态切换；
- `/evo` 默认 Proposal，不能自动削弱治理内核；
- 用户可以只通过自然语言完成正常项目工作。

---

## 22. 后续演进边界

未来可以增加：更丰富的历史场景回放、不同 Agent 客户端适配、可选 CI 校验和更强的多 Agent 协议。

但任何演进都必须继续满足：

```text
Native Agent 是控制面
用户不做 Harness CRUD
形式化按风险渐进
内部工具不拥有策略
证据和 Human Gate 不被削弱
```

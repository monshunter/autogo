# 项目变更交付 workflow

Boundary ID：`project-change-delivery`

Owner boundary：项目状态变更的 Trigger、Fast / Standard 路由、执行、验证、恢复与关闭合同

Status：active

## 1. 目标

当用户明确授权修改项目状态时，由主 Agent 接收一次变更请求，选择 Fast 或 Standard 路由，并持续执行到整个 Objective 完成、用户明确取消，或进入具有精确恢复条件的 Waiting 状态。

本 workflow 是该循环的行为规格源。实现时，`AGENTS.md` 承载全局运行合同，Skills 承载局部能力；二者必须服从本规格，不得各自维护冲突的端到端流程。

## 2. 范围与非目标

本 workflow 覆盖代码、文档、配置、测试、项目环境和部署等已授权变更，包括成功、失败修复、恢复、取消、验证、进度对账和 Git 收口。

以下请求不触发本 workflow：

- 纯回答、解释或状态查询；
- Review-only；
- Diagnose-only；
- 未授权写入的调查或建议。

只读请求即使发现可修复问题，也只能交付发现；获得新的修改授权后才启动一次变更 workflow。

本规格不规定 Investigation、TDD、E2E、Deploy 等具体能力的细分触发条件，也不规定是否使用并行 Agent。这些判断由当前 Skills 体系和执行 Agent 根据事实作出，但不得绕过本规格的全局底线。Spec 与 Design 的长期身份、创建/更新/引用决策和关闭校验由 [Spec 与 Design 生命周期 workflow](spec-design-lifecycle.md) 单一拥有。

## 3. 术语与 owner

- **Objective**：一次用户变更请求要实现的完整结果，也是一次 workflow run 的完成边界。
- **Plan**：Objective 下一个可独立恢复、验证和提交的交付增量。Standard 的每个 Plan 都对应一份正式 `PLAN-<编号>.md`。
- **Phase Item**：正式 Plan 中可一次领取、执行、验证和勾选的原子任务。
- **Fast**：四项准入条件全部由当前 Evidence 证明成立时使用的压缩路由。
- **Standard**：Fast 任一条件为否或未知时使用的持久化路由。
- **Evidence**：支撑当前结论的 Diff、命令结果、测试、运行观测、部署记录或其他可复核事实。
- **Reconcile**：发现目标、制品、实现、验证、环境或 Git 不一致后，修订实际 owner、完成修复并重新验证的闭环。
- **Human Gate**：只有用户能够授权或决定的边界。
- **Brief**：在 Human Gate 或最终交付时给用户的短摘要，包含推荐或结果、依据、影响和资产链接，不把原始草稿或日志直接抛给用户。

owner 边界如下：

- 本 workflow：完整行为与验收规格；
- `workflows/spec-design-lifecycle.md`：Spec/Design 的长期 Boundary、决策矩阵、迁移与关闭合同；
- `AGENTS.md`：Trigger、Fast / Standard、Standard 主循环、Plan 底线、Evidence、Human Gate、Reconcile 和 Close 的 Agent 运行合同；
- Skills：各能力的输入、输出、副作用、完成条件、失败返回及是否需要调用该能力的局部判断；
- `PROGRESS.md`：Objective、三态状态和正式 Plan 链接；
- 正式 Plan：Phase 与 Phase Item 的任务结构和完成状态；
- Spec、Review、Operation、Deployment record、Decision、Journal：各自拥有的行为结论、Evidence、等待原因、决策或交付事实；
- Git：当前分支、Diff、Commit 和可恢复工作状态。

## 4. Trigger 与 run 身份

### 4.1 Trigger

Trigger 是事件：用户明确授权修改代码、文档、配置、测试、项目环境或外部部署状态。

触发时必须能够从用户原话和当前上下文确定授权目标及边界。事实可从仓库、工具和运行环境发现时，由 Agent 自行查证；只有不同答案会改变产品语义、授权范围或重大真实副作用时才询问用户。

### 4.2 同一次 run

用户说“继续”“恢复”或“重试”时，若目标、授权范围和未完成工作未变，则恢复同一次 run。恢复前必须以 Git、`PROGRESS.md`、正式 Plan、测试和环境事实重新对账，历史摘要不能覆盖当前事实。

以下情况创建新的 Objective 和新的 run：

- 最终用户结果发生变化；
- 新要求具有独立交付价值；
- 新要求可以独立延期而不影响原成功标准。

为达到当前成功标准不可缺少的兼容、测试、恢复和文档工作仍属于当前 Objective。范围外普通问题只记录为候选，不顺手扩张；安全、数据完整性或生产稳定性风险先止损并升级，但永久修复仍需对应授权。

## 5. 状态模型

```text
Running   仍有安全、在范围内且能推进目标的下一步
Waiting   正在等待 Human Gate、凭证、权限、外部事件或真实 Blocker
Completed 整个 Objective 满足完成条件
Cancelled 用户明确取消 Objective
```

只有 `Completed` 与 `Cancelled` 是终态。Review、测试、实现或部署 `FAIL` 不是终态，必须进入 Reconcile、止损或恢复。

`PROGRESS.md` 继续只使用 `还没开始`、`正在处理`、`已完成`：

- `Waiting` 时 Objective 保持 `正在处理`，当前 Plan 保持未勾选；等待原因、已完成准备和精确恢复条件写入产生等待的唯一事实 owner。
- `Cancelled` 时，先在 Journal 记录用户取消、已有资产、未完成事实及是否需要清理；若取消产生长期产品或架构决策，再关联 Decision。随后从活动 `PROGRESS.md` 移除该 Objective，但不删除 Plan、Commit 或其他事实制品。
- `Completed` 只由全部 Plan 的实际完成状态汇总得出。

## 6. 路由判定

### 6.1 Fast 准入

```text
Fast = 明确 AND 局部 AND 可逆 AND 可验
```

- **明确**：目标、范围、成功标准和修改路径清楚，不存在会改变方案或产品语义的关键未知。
- **局部**：影响位于单一已知边界内，不改变公共契约、持久数据语义、安全权限或授权之外的系统边界；在已授权目标环境内更新运行状态不单独构成边界扩大。
- **可逆**：改动可以直接撤销，不包含不可逆操作或复杂恢复。
- **可验**：当前环境存在直接、快速且可信的验证方式。

四项必须分别有当前事实支持。任一项为否或未知即进入 Standard。Agent 自主路由，并在开工前用一句简短说明告知结论和依据，不为路由本身设置 Human Gate。

部署、重部署、滚动更新、重启，或通过已有部署入口应用已批准的镜像和配置，不因操作类型、目标环境或运行状态变化自动进入 Standard。只要不改变产品定义行为，且目标、作用域、恢复与验证满足上述四项，就一律使用 Fast；本地、测试、预发或生产只影响实际预检、验证和 Human Gate，不改变路由公式。若部署同时改变产品契约、持久数据语义、跨边界拓扑、外部依赖、Secret、权限，包含破坏性或不可逆动作，或存在其他 Fast 准入失败，则按该独立事实进入 Standard，而不是因为“这是部署”。

### 6.2 Standard 风险信号

Standard 不使用风险分数或等级。实际信号直接选择控制措施：

| 风险信号 | 必要控制方向 |
| --- | --- |
| 目标或事实不清 | 调查、复现、建立成功标准 |
| 跨组件、公共契约或数据语义 | 系统关系分析、兼容、迁移和契约验证 |
| 并发、容量或稳定性 | 阈值、故障、观测、止损和恢复验证 |
| 新增或切换外部依赖、跨边界拓扑或未知环境变化 | 超时、幂等、降级、依赖预检和恢复 |
| Secret、权限或安全边界 | 安全审查与必要 Human Gate |
| 未获授权的生产动作、破坏性、计费或公开影响 | Diff / Dry-run、备份、止损、回滚与 Human Gate |
| 普通局部风险 | 与实际故障模式对应的定向测试 |

一个信号可以选择多个控制。没有显著信号也不自动变成 Fast；只有 Fast 四项全部成立才能使用 Fast。

### 6.3 路由转换

Fast 过程中出现范围扩大、关键未知、契约变化、跨组件影响、超出预期或难以恢复的副作用，或任何 Fast 条件失效时，必须保留已有 Evidence 并立即升级为 Standard。已在准入时确认的受控运行状态更新不是升级理由。

进入 Standard 后不降回 Fast。后续可以根据新事实省去已经没有必要的局部能力，但不得删除已建立的 Objective、Plan 或跳过 Standard 门禁。新的独立请求重新判断路由。

## 7. Fast 执行合同

Fast 按以下顺序执行：

1. 加载根目录和受影响路径上的指令规则链。
2. 检查当前分支、工作树、修改 owner 和直接验证入口。
3. 确认 Fast 四项条件，并向用户简短说明路由依据。
4. 实施最小改动或行为不变部署，不创建 Objective、正式 Plan 或正式 Review。
5. 执行与变更直接相关的最小充分验证。
6. 对账授权范围、Diff、验证结果和未验证部分。
7. 能够安全隔离本次文件时创建一个原子 Commit。
8. 交付简短结果 brief。

Fast 可以在当前已授权分支完成，不为机械小改动强制创建分支。若 Fast 被意外中断，恢复时重新检查四项条件；仍全部成立时可继续，否则升级为 Standard。属于已有 Standard Objective 的工作不能单独降格成 Fast。

## 8. Standard 执行合同

### 8.1 固定主干

```mermaid
flowchart TD
  T["获授权的变更事件"] --> O["读取规则与当前事实"]
  O --> R{"Fast 四项全部成立?"}
  R -->|是| F["Fast: 最小变更或行为不变部署与定向验证"]
  R -->|否或未知| B["Standard: 建立语义分支"]
  F --> U{"Fast 条件仍成立?"}
  U -->|否| B
  U -->|是| FC["Reconcile、Commit、Brief"]
  B --> I["Intake: Objective 与最小正式 Plan"]
  I --> PR["Plan Review"]
  PR -->|FAIL| RF["Reconcile Plan"]
  RF --> PR
  PR -->|PASS| A["按 Plan 调用所需 Skills 并执行"]
  A --> V["验证与 Change Review"]
  V -->|FAIL| C["Reconcile 修复"]
  C --> V
  V -->|PASS| PC["关闭 Plan、更新 Progress、Commit"]
  PC --> N{"Objective 仍有 Plan?"}
  N -->|是| PR
  N -->|否| OC["Completed brief"]
```

Human Gate 或真实 Blocker 可以使任一安全边界进入 `Waiting`；用户明确取消则进入 `Cancelled`。

### 8.2 建立分支

Standard 在第一次写入前建立或确认独立语义分支：

- 已位于当前 Objective 的已知任务分支时继续使用。
- 位于 `main` 且工作区干净时，按项目策略对父分支执行 fast-forward-only 对账，再创建 `feat/`、`fix/`、`opt/`、`docs/`、`design/` 等语义分支。
- 无远端、unborn 仓库或无法更新父分支时，报告实际状态并在可用的语义分支继续，不伪造远端成功。
- 位于 `main` 且存在来源不明的 dirty 内容时停止写入，先查明 owner。
- 已知属于当前 Objective 的 dirty 内容可以带入对应任务分支。
- 分支名不得使用 Agent 或工具名作为前缀。

### 8.3 Intake 与正式 Plan

Intake 必须：

1. 读取规则链、Git、`PROGRESS.md`、代码、测试、环境和相关正式制品。
2. 明确 Objective、授权范围、非目标、成功标准和必要系统不变量。
3. 按 [Spec 与 Design 生命周期 workflow](spec-design-lifecycle.md) 搜索长期制品 owner 候选。
4. 在 `PROGRESS.md` 创建或关联一个 Objective。
5. 立即创建至少一份正式 `PLAN-<编号>.md`，并在 Progress 中使用名称和路径链接该 Plan。
6. 正式 Plan 只包含简短目标、范围和按 Phase 组织的原子 Checklist；未知实现不预填为事实。
7. 对正式 Plan 执行 Plan Review，分别锁定 Spec/Design 决策矩阵，通过后才执行第一条 Phase Item。

Plan 新建后必须 Review。只有目标、范围、Phase、执行顺序或验收覆盖发生实质调整时才重新 Review；措辞、链接和完成勾选变化不触发重新 Review。

### 8.4 能力调用与执行

Plan 通过 Review 后，执行 Agent 根据当前事实调用所需 Skills。Investigation、TDD、E2E、Deploy 等能力是否需要，由 Skills 体系负责；Spec/Design 按 [Spec 与 Design 生命周期 workflow](spec-design-lifecycle.md) 的长期制品决策矩阵执行。`AGENTS.md` 不复制局部细分条件，单个 Skill 也不复制整个端到端路由。

用户可以明确排除非必需的 Spec、Design、Bug Report、Retrospective、E2E 或 Deploy 等能力，但不能跳过 Standard 的 Objective、正式 Plan、Plan Review、Change Review、Evidence、Reconcile 和必要 Human Gate。

如果新的事实改变 Plan 的目标、范围、Phase、顺序或验收覆盖，应先修改正式 Plan并重新 Plan Review，再继续执行。并行与委派由执行 Agent 判断；无论如何，主 Agent 对集成、当前验证、Progress、Review、Commit 和最终结果负责。

### 8.5 Review 与 Reconcile

每个 Standard Plan 至少经过：

- 实施前的 Plan Review；
- 实现与定向验证后的 Change Review。

Review 使用 `PASS`、`PASS_WITH_NOTES`、`FAIL`、`BLOCKED`：

- `PASS`：进入下一阶段。
- `PASS_WITH_NOTES`：notes 不影响目标、安全、验收或恢复时可以继续；否则按 `FAIL` 处理。
- `FAIL`：定位不一致，修订对应 owner，完成修复，重新验证并重新 Review。`FAIL` 不自动触发回滚。
- `BLOCKED`：进入 Investigation，或在缺少授权、凭证、权限、外部条件时进入 `Waiting`。

Change Review 还必须按 [Spec 与 Design 生命周期 workflow](spec-design-lifecycle.md) 对账决策矩阵、长期 owner 与实际 Diff。涉及跨组件、公共契约、数据、安全或生产风险时，优先使用独立 Reviewer；普通 Standard 可以由同一 Agent 在新鲜上下文中 Review。Review 是 Agent 质量门禁，不是 Human Gate。

部署属于 Objective 时，Change Review 在部署前通过；部署后仍须完成健康、核心场景和必要观察验证。部署失败回到 Reconcile、止损或对应恢复能力，不能仅凭命令退出码关闭 Plan。

### 8.6 Plan 与 Objective 收口

Phase Item 只有在任务实际完成并获得当前、相关、强度匹配的 Evidence 后才勾选。Review PASS 本身不代替任务 Evidence，也不自动勾选 Plan 或 Progress。

一个 Plan 关闭前必须：

1. 对账所有 Phase Item、相关正式制品、实现、测试、环境和 Git 事实。
2. 完成该 Plan 要求的 Change Review、E2E 或部署后验证。
3. 只勾选实际完成的 Phase Item。
4. 所有 Phase Item 完成后，才在 `PROGRESS.md` 勾选对应 Plan。
5. 重新按 Plans Checklist 汇总 Objective 三态。
6. 对当前 Plan 执行 Spec/Design 决策与 Diff 的 strict close 检查。
7. 能安全隔离本 Plan 变更时，创建一个单一工程意图的原子 Commit。

Plan 完成后自动选择同一 Objective 的下一未完成 Plan，重复 Plan Review、执行、验证、Reconcile 和 Close，直到整个 Objective 完成。只有 Human Gate、真实 Blocker、用户明确停止、尚未发生的外部事件或继续将超出授权范围时才暂停。

## 9. Evidence 合同

Evidence 随结论 owner 保存，不建立全局 Evidence 台账：

- Spec 引用行为、接口或验收 Evidence；
- Change Review 保存 Diff、测试、兼容与范围 Evidence；
- Operation / Deployment record 保存环境、健康、恢复和运行 Evidence；
- Journal 只在项目需要交付记录时汇总，不复制原始日志；
- Fast 在最终 brief 中列出实际执行的验证，不强制创建持久文档；
- Plan 和 `PROGRESS.md` 只更新任务与上层完成状态，不写 Evidence、Blocker、Human Gate 或执行日志。

Evidence 必须是当前、相关、可复核且强度匹配的事实。未执行的命令不能描述为通过；文档不能单独证明系统运行；历史 PASS 不能覆盖当前失败；敏感信息不得进入日志、证据、文档或 Commit。

## 10. Human Gate 与 brief

只有以下事项尚未被原请求明确决定时，才进入 Human Gate：

- 多种合理解释会改变产品语义；
- 扩大目标，或改变公共 API、持久化数据语义；
- 生产变更、不可逆数据操作或破坏性清理；
- Secret、权限或安全边界变化；
- 新增明显持续成本或计费行为；
- 对外发布、发送消息或其他外部不可撤回影响；
- 修改用户个人全局 Harness 治理。

Human Gate 必须 push right：Agent 在 Gate 前完成所有安全的只读分析、Diff、Dry-run、备份、回滚方案和验证准备，然后一次提交 decision-ready brief。Brief 必须包含推荐方案、依据、影响范围、主要权衡、风险与可逆性、待批准的精确动作，以及相关资产链接。

已在授权范围内的可逆测试或预发操作不重复设 Gate。Human Gate 不能被 Rally、重试或模糊的“请确认”替代。

## 11. 失败、重试、止损与恢复

不设置固定重试次数。只有新操作改变了失败条件，或能够产生新 Evidence 时，才允许重试。

- 原命令、原条件、原输入下的重复执行不会产生新信息时，禁止机械重试，转 Investigation 或 Rally。
- Rally 只能帮助 Agent 重新锚定目标并执行一个最小可验证行动，不能掩盖 Human Gate、权限、凭证、外部故障或已完成范围。
- Review、测试或实现失败优先进入 Reconcile 修复循环。
- 真实环境已受损，或继续操作会扩大影响时，先按对应能力合同止损、隔离、补偿或回滚。
- 缺少授权、凭证、权限或外部条件时进入 `Waiting`，写明精确恢复条件。
- 只要仍有安全、在范围内且能减少不确定性的行动，Agent 就继续推进。

恢复必须幂等：先读取当前文件、Git 和运行状态，不重复创建 Objective、Plan、Commit 或已生效的外部副作用。历史记录无效时，从当前事实重建最小真实状态，并明确说明修正。

## 12. Git 与工作树合同

- 修改前确认项目根、分支、Worktree、Diff、未跟踪文件和修改 owner。
- 保留无关用户改动；不得擅自 stash、reset、覆盖或删除。
- 每个 Commit 只表达一个工程意图，只纳入本 workflow 拥有的文件。
- 无法安全分离 dirty 内容时不提交，并在 brief 中说明。
- 用户明确要求不提交、仓库策略禁止或当前 Plan 尚未完成时不创建 Commit。
- Commit 成功不是功能完成 Evidence，验证与 Reconcile 必须先成立。
- 不自动 merge、rebase、push、创建 PR 或改写共享历史；这些动作需要额外明确授权。

## 13. 完成条件与最终输出

Fast 完成必须同时满足：

- 最小变更或行为不变部署已实施；
- 定向验证通过；
- Diff、授权范围和未验证部分已对账；
- 能安全隔离时已创建原子 Commit。

Standard 的单个 Plan 完成必须同时满足：

- 所有 Phase Item 均有实际结果与当前 Evidence；
- 必需能力及其验证结果成立；
- Plan Review 与最终 Change Review 通过；
- 正式制品、实现、测试、环境和 Git 已 Reconcile；
- Progress 对应 Plan 已勾选并重新汇总 Objective；
- 能安全隔离时已创建原子 Commit。

整个 Objective 的所有 Plan 完成后，run 才进入 `Completed`。最终只交付一份简短 brief：

- 完成了什么及其用户结果；
- 最关键的当前 Evidence；
- Commit；
- Spec、Review、Operation 或交付资产链接；
- 未验证项或剩余风险；
- 下一 Objective，或明确说明本次已完成。

存在无关 dirty 内容不阻止完成，但必须保持未触碰，并在可能影响接手判断时说明。

## 14. 实施对齐要求

后续实现本规格时，`AGENTS-draft.md` 表达的新合同应在消除内部矛盾后进入 AutoGo 的规范资源 owner，再投影到 Codex 的 `AGENTS.md` 和 Claude Code 的 `CLAUDE.md`。不得只修改一个安装结果或手工维护两份不同正文。

相关 Skills 至少要完成以下对齐：

- Intake 不再处理无写入授权的纯 Review、诊断或调研请求。
- Standard 必须创建正式 Plan；`autogo-plan-write` 不再把正式 Plan 描述为可选制品。
- Plan Review 在第一条 Phase Item 前执行，并在实质调整后重做。
- Change Review `FAIL` 返回 Reconcile 修复，不把普通失败描述为回滚。
- Work Continue 按当前路由恢复：Fast 使用轻量目标、Git、测试和环境，Standard 才使用 Objective、正式 Plan 和事实 owner；历史 Plan 不决定新请求路由。
- Change Close 按 Plan 原子提交并自动推进到同一 Objective 的下一 Plan。
- Deploy、Review、Investigate、Implement、TDD 等 Skill 使用风险信号和局部触发，不再引用历史风险等级。
- 单个 Skill 不复制全局端到端路由；全局循环返回 `AGENTS.md` owner。
- `PROGRESS.md` 保持 Objective 三态和正式 Plan 链接，不增加 Evidence、Blocker、Human Gate 或运行日志字段。

实现验收必须证明：

- AC-PCD-001：规范资源、Codex / Claude Code 安装结果、Skills、校验器、测试和用户文档使用同一套当前语义。
- AC-PCD-002：全仓不再存在会影响路由的 R0–R3 历史合同，也不存在“Standard 可无正式 Plan”的旧语义。
- AC-PCD-003：Fast 不创建 Objective、Plan 或 Review，并能在条件失效时升级 Standard。
- AC-PCD-004：Standard 在第一条 Phase Item 前已经有 Objective、正式 Plan 和通过的 Plan Review。
- AC-PCD-005：Review `FAIL` 能回到 Reconcile 修复并重新 Review；只有真实损害触发止损或恢复。
- AC-PCD-006：Waiting、Cancelled、Plan 完成和 Objective 完成与 `PROGRESS.md` 三态规则一致。
- AC-PCD-007：同一 Objective 的多个 Plan 能逐个验证、提交并连续推进。
- AC-PCD-008：Human Gate brief 能指向已准备资产和待批准的精确动作。
- AC-PCD-009：当前安装、迁移、幂等、双 Agent、一致性与完整验证均有真实 Evidence；未运行部分不报告为通过。
- AC-PCD-010：Spec/Design 的创建、更新、引用、旧文档收编与关闭校验符合 [Spec 与 Design 生命周期 workflow](spec-design-lifecycle.md)，不存在 Plan 独占长期 owner 或同类型重复 active Boundary。
- AC-PCD-011：不改变产品定义行为且满足 Fast 四项的部署不会因操作类型、目标环境、运行状态变化或历史 Standard Plan 被升级；独立的契约、数据、拓扑、依赖、安全、破坏性与不可逆风险仍能失败关闭。

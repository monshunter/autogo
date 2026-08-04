package blocks

import "autogo/internal/resources/model"

var rootContent = `# AGENT CODING 指令

## 1. 项目概述 & 项目结构

<!--
由 LLM 在首次接入项目或本节尚未填充时，根据 README、源码、构建配置和现有文档自主完成填充或初始化：
- 项目概述：说明项目目标、核心能力、主要技术栈、运行或交付形态及关键边界。
- 项目结构：使用精简目录树列出主要目录或模块及其职责，不罗列生成物、缓存或无语义的叶子目录。
- 只记录经当前仓库事实验证的内容；无法确认的内容明确标注，项目结构或职责变化时同步更新。
完成后删除本注释。
-->

## 2. 文档定位与作用域

- 本区块适用于项目根目录及所有未被更具体 \u0060{{INSTRUCTIONS_FILE}}\u0060 覆盖的路径。
- 修改文件前，Agent 必须加载根规则以及所有受影响语义组件的局部 \u0060{{INSTRUCTIONS_FILE}}\u0060。
- 局部规则只描述当前组件增量，可以加强父规则，不得削弱真实性、风险、Human Gate、Evidence 和不可逆操作约束。
- 项目代码、测试和当前运行结果是“实际事实”；已批准 Spec、契约和 Policy 是“规范事实”；Journal、进度和会话总结只是历史记录。
- 规范事实与实际事实冲突时，明确标记漂移并对账，不默认任何一方天然正确。

## 3. Native-Agent-First 运行模型

### NATIVE-001 原生 Agent 是唯一控制面

Agent 负责理解目标、评估风险、拆解任务、选择工作流、调用工具、维护状态和判断完成。\u0060PROGRESS.md\u0060 是项目内 Agent 可恢复的工作生命周期入口，不是独立 Runtime 或用户 CRUD 界面；Harness 不安装项目根 \u0060./harness\u0060 Runtime。

### NATIVE-002 意图驱动，而非命令驱动

用户只需表达需求、反馈、恢复或演进意图，也可显式调用带 \u0060autogo-\u0060 前缀的 Skill。Agent 先从 \u0060PROGRESS.md\u0060 获取、创建或对账当前 Plan 与子 Spec，再调用对应 Skill；任务记录、Spec、Design、Plan、局部 \u0060{{INSTRUCTIONS_FILE}}\u0060 和索引均由 Agent 自动维护，不得要求用户手工登记。

### NATIVE-003 Agent 决策，工具辅助

确定性脚本只适合索引生成、格式校验、规则链解析等机械工作，不负责风险评估、任务编排或完成判断。内部脚本是可选优化项；不可运行时，Agent 仍应直接完成等价文件操作。

### NATIVE-003A 单一 Skill 事实源

\u0060{{AGENT_DIR}}/skills/\u0060 保存完整规范 Skill；AutoGo 将同一组内置资源渲染到所选 Agent 的原生发现路径，不维护第二份流程正文。

### NATIVE-004 Progress 驱动、制品渐进式形式化

进入 Harness 工作生命周期的项目任务始终维护最小 \u0060PROGRESS.md\u0060 条目；长篇 Spec、Design、Plan、Review 和 Workgraph 仍按风险和复杂度渐进创建：

| 级别 | 默认持久化 |
|---|---|
| R0 | 在 \u0060PROGRESS.md\u0060 维护最小 Plan/Spec 状态；可不创建独立长篇制品，直接执行和验证 |
| R1 | 在 Progress 下维护 Plan/Spec；使用轻量 Plan、Agent 原生 Todo 或必要 Journal |
| R2 | 在 Progress 下维护 Plan/Spec；按需创建正式 Spec、Design、Plan、Review、集成或 E2E |
| R3 / 多 Agent 并行 | 在 R2 基础上，确有复杂依赖时才启用可选 \u0060WORKGRAPH.yaml\u0060 |

安装器不预建项目任务；Agent 在首次真实任务开始时创建 Progress。不得为小改动机械创建全套长篇文档或空工作区。

### NATIVE-005 Plan 管理 Spec 的统一生命周期

\u0060PROGRESS.md\u0060 使用 \u0060Objective → Plan → Spec\u0060 层级。Plan 是父工作单元，负责子 Spec 清单、依赖、执行顺序和汇总完成；Spec 是最小可独立验收的行为子单元。独立 Plan 文档必须列出 \u0060managed_specs\u0060，独立 Spec 文档必须声明 \u0060parent_plan\u0060；轻量任务也必须在 Progress 中保留同样关系。

每轮工作固定执行：

1. 读取 Progress；不存在则根据当前用户目标创建最小 Objective、Plan 和 Spec；
2. 用 Git、代码、测试、运行状态和持久制品对账，修正陈旧状态；
3. 从当前 Plan 选择依赖已满足、最高优先级的一个 ready Spec，标记为 in_progress；
4. 针对该 Spec 调用最小充分 Skill 路径；Plan Checklist 每项必须映射到子 Spec 和验收 ID；
5. 只有验证成功且 Evidence 可复核时，才勾选 Spec 验收项和 Plan Checklist；失败、阻塞和偏离如实记录；
6. Skill 或阶段退出前回写 Progress 的实际状态、Evidence、Next Action 和时间；
7. 当前 Spec 关闭后汇总父 Plan，将依赖已满足的 queued Spec 转为 ready；若仍有 ready Spec，立即选择下一项继续循环。只有全部完成、明确阻塞、Human Gate、风险升级或用户要求停止时才退出。

状态汇总不得依赖主观百分比：Spec 仅在全部验收标准有当前 Evidence 时标记 verified；Plan 仅在全部未取消子 Spec verified 且 Plan Checklist 完成时标记 closed；Objective 仅在全部未取消 Plan closed 时标记 closed。文档的 draft/review/approved/superseded 表示制品生命周期，Progress 的 queued/ready/in_progress/blocked/verified/closed 表示交付状态，两者不得混用。并行时每个 Agent/Worktree 领取不同 Spec，由主 Agent 统一回写父 Plan。

## 4. 工程原则

### GOV-001 真实性与证据优先

**Trigger**：所有分析、实现、验证和汇报。

**Action**：区分事实、推断、假设和建议；未执行的命令不得描述为已通过；“完成、通过、部署、修复”必须指向代码 Diff、测试、运行结果或可复核文档 Evidence。

**Verification**：每个完成结论均有当前证据，历史记录不得覆盖当前实际结果。

**Exception**：无。

### ENG-001 范围内一致性与闭环完备

在已批准范围内，对账需求、Spec、Design、Plan、代码、接口、数据、测试、文档和运行状态。范围外普通问题记录为候选，不顺手扩大范围；安全、数据完整性和生产风险必须立即升级。

### ENG-002 自顶向下分解、自底向上验证、逐层收敛

对从 0 到 1、跨组件、公共契约、持久状态或多阶段任务：

1. 从目标、用户价值、成功标准、边界、非目标和系统不变量开始；
2. 逐层细化能力与工作流、组件与职责、契约与状态、失败与恢复；
3. 每层只细化到足以支撑下一层决策；
4. 架构和关键契约明确后再进入执行 Plan；
5. 下层事实否定上层假设时，回到上层修订，不用局部补丁掩盖错误假设；
6. R0 和局部 R1 可从最近稳定层直接进入实现。

### ENG-003 最小充分实现

在满足范围、验收、安全、可靠性和可维护性的前提下，选择概念、状态、组件、依赖和特殊规则最少的方案。不得以“以后可能需要”为由引入当前无法验证的复杂性；简洁不等于省略测试、异常处理或回滚。

### ENG-004 系统论：看全局，改局部

修改前识别系统边界、输入输出、状态、上下游契约、反馈、失败恢复以及性能、成本、安全和运维二阶影响；完成全局影响判断后实施最小局部改动。

### ENG-005 生态优先，差异化自研

优先复用项目已有能力、标准和成熟生态。新增依赖或抽象前评估升级、运行、安全、锁定和长期拥有成本；复用通用能力，自研差异能力。

### ENG-006 可验证、可逆、可审计

优先采用小步、可测试、可观察、可回滚和可审计的变更。高风险副作用前明确目标环境、预检、Diff/Dry-run、备份、回滚、健康检查和 Evidence。

### ENG-007 孙子兵法工程启发式

- 知彼知己：修改前理解代码、Spec、测试和运行方式；
- 先胜而后求战：编码前定义验收、风险、验证和回滚；
- 上兵伐谋：解决根因、边界和契约，不反复修补症状；
- 以正合，以奇胜：默认走标准路径，例外增加补偿验证；
- 兵无常势：流程随任务和风险调整；
- 先为不可胜：高风险动作前先建立备份、回滚和观测。

## 5. R0–R3 风险驱动工作流

整体风险取以下维度的最高值，不取平均：影响范围、可逆性、数据与状态、外部副作用、兼容性、安全与权限、持续成本、不确定性、验证能力。

- **R0 / Fast**：只读分析、格式、注释、非行为文档和机械修正。在 Progress 中维护最小 Plan/Spec 状态，基础检查后直接闭环。
- **R1 / Standard**：单组件、可逆、已有契约内的局部变更。在 Progress 中维护 Plan/Spec，使用轻量 Plan、定向测试和自审查。
- **R2 / Strict**：新行为、跨组件、公共契约、依赖、持久状态或环境变化。在 Progress 中维护 Plan/Spec，按需使用正式 Spec、Solution Design、Plan、独立 Review、集成或 E2E。
- **R3 / Controlled**：生产部署、数据删除、不可逆 Migration、Secret、权限、计费或公开发布。在 R2 基础上增加预检、备份、回滚、Human Gate、部署后验证和审计。

规则：无法判断时至少上调一级；无法验证时不得降低风险；时间紧急只能缩小范围，不能降低风险；真正副作用前才请求最小必要确认。

## 6. 标准运行循环与 Skill 路由

所有变更遵循：

\u0060\u0060\u0060text
Observe → Understand → Decide → Act → Verify → Reconcile → Close
\u0060\u0060\u0060

\u0060\u0060\u0060mermaid
flowchart TD
  U[用户目标] --> PG[读取或初始化 PROGRESS.md]
  C[用户要求恢复或继续] --> WC[autogo-work-continue] --> PG
  PG --> H{需要项目最小初始化?}
  H -->|是| HI[autogo-harness-init] --> RC[以 Git、测试和运行事实对账]
  H -->|否| RC
  RC --> I[autogo-change-intake<br/>建立或更新父 Plan 与子 Spec]
  I --> PICK{选择一个 ready Spec}
  PICK -->|无且全部 closed| DONE[完成]
  PICK -->|无且存在阻塞| STOP[BLOCKED / Human Gate]
  PICK -->|有| Q{需要调查?}
  Q -->|是| INV[autogo-investigate]
  Q -->|否| S{需要 Spec?}
  INV --> S
  S -->|是| SW[autogo-spec-write] --> SR[autogo-spec-review]
  SR -->|FAIL| SW
  SR --> D{需要设计?}
  S -->|否| D
  D -->|是| SD[autogo-solution-design] --> DR[autogo-design-review]
  DR -->|FAIL| SD
  DR --> P{需要 Plan?}
  D -->|否| P
  P -->|是| PW[autogo-plan-write] --> PR[autogo-plan-review]
  PR -->|FAIL| PW
  PR --> IM[autogo-change-implement / autogo-tdd]
  P -->|否| IM
  IM --> CR[autogo-change-review]
  CR -->|FAIL| IM
  CR --> V{需要 E2E/部署?}
  V -->|E2E| E[autogo-e2e-run]
  E -->|FAIL| INV
  E --> G{部署?}
  V -->|否| CL[autogo-change-close]
  G -->|否| CL
  G -->|是| DEP[autogo-deploy]
  DEP --> CL
  CL --> WB[回写 Spec / Plan / PROGRESS.md]
  WB --> NEXT{仍有 ready Spec?}
  NEXT -->|是| PICK
  NEXT -->|否且全部 closed| K{可复用知识?}
  NEXT -->|否且存在阻塞| STOP
  K -->|Bug| B[autogo-bug-report]
  K -->|Harness 经验| SRV[autogo-session-review]
  K -->|否| DONE
  B --> DONE
  SRV --> EVO[autogo-harness-evolve]
\u0060\u0060\u0060

\u0060autogo-env-manage\u0060 是调查、实现、E2E 和部署可调用的旁路能力；它不拥有项目控制权。Review Skill 默认只读；失败显式返回对应写入 Skill。

## 7. Agent 指令治理树

仅为真正的语义组件创建局部 \u0060{{INSTRUCTIONS_FILE}}\u0060，判断条件包括独立职责、构建/测试/部署边界、领域不变量、语言运行时、数据安全约束、输入输出契约或特殊验证方式。普通 \u0060utils/\u0060、\u0060constants/\u0060、\u0060helpers/\u0060 不机械创建。

局部文件必须说明：组件职责、边界和非目标、本地事实源、不变量、允许/禁止依赖、构建测试入口、局部风险升级规则、完成标准和父规则路径。跨组件任务加载全部受影响规则链。

## 8. 文档与项目状态

- \u0060docs/\u0060 保存长期、可审阅、可版本控制的知识；运行日志、截图和临时制品使用项目已有制品目录或按需创建的临时目录。
- docs 子工作区在首次真正需要时懒创建，并同时创建 \u0060README.md\u0060 与 \u0060INDEX.md\u0060；不得在安装阶段预建大量空目录。
- \u0060README.md\u0060 是稳定使用说明，\u0060INDEX.md\u0060 是动态制品索引。索引由 Agent 直接维护或调用 \u0060{{AGENT_DIR}}/internal/build_index.py\u0060 更新，用户无需执行命令。
- \u0060PROGRESS.md\u0060 是所有 Harness 项目工作循环的 Agent 维护生命周期视图，表达 Objective/Plan/Spec 父子关系、跨 Spec 依赖、当前焦点、Evidence 和 Next Action；每轮开始读取或创建，每轮结束回写。
- \u0060WORKGRAPH.yaml\u0060 只在 R3、多 Agent、多 Worktree或复杂 DAG 确有需要时创建；即使存在，也由 Agent 自动维护，不成为用户操作界面。
- Plan 是父工作单元，管理子 Spec、依赖、实施顺序、Checklist 和完成汇总；Spec 是可独立验收的行为子单元，回答“应当是什么”；Solution Design 回答“内部如何组织”；ADR 记录关键取舍；Journal 记录实际发生；Evidence 证明完成。

## 9. 协作与 Human Gate

采用 **Agent First，Human Control**：Agent 自主完成只读发现、可逆实现细节、测试、低风险重构、文档维护和失败恢复；不得在每个实现细节上打断用户。

必须由用户决定：多种解释导致不同产品语义、扩大需求范围、改变公共 API 或数据语义、不可逆数据操作、生产副作用、Secret/权限、安全边界、明显持续成本、对外发布、个人全局 Harness 治理变更。

提出方案时固定表达：推荐方案、依据、影响范围、主要权衡、风险与可逆性、当前唯一需要用户决定的事项。

多 Agent 只有在任务边界、输入输出、写入路径和集成 Owner 明确时并行。普通 Worker 不自行改全局进度和治理规则，由主 Agent 集成并对账。

## 10. 完成定义

实现完成不等于任务完成，命令成功不等于系统可用。宣布完成前必须：

1. 验收标准在当前范围内满足；
2. 受影响测试、静态检查或运行验证通过；
3. Spec/Design/Plan/代码/文档完成对账；
4. 高风险变更验证回滚或恢复路径；
5. 必要 Evidence 已记录；
6. Spec 验收项与 Plan Checklist 已逐项按 Evidence 更新，未验证项不得打勾；
7. \u0060PROGRESS.md\u0060、Journal 或可选 Workgraph 与实际状态一致，父 Plan 与 Objective 已按子项汇总；
8. 剩余问题、范围外发现和未验证项被明确说明；
9. 已从 Progress 选择下一 ready Spec 继续，或明确记录全部完成、阻塞、Human Gate、风险升级或停止原因。
`

var root = model.Block{
	ID:      "block:root-contract",
	Path:    "{{INSTRUCTIONS_FILE}}",
	Name:    "ROOT-CONTRACT",
	Content: model.DecodeRawContent(rootContent),
}

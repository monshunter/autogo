package blocks

import "autogo/internal/resources/model"

var rootContent = `# Personal Agent Harness 项目运行契约

> Harness 增强 所选原生 Agent，而不建立第二套控制面。用户通过自然语言表达目标；Agent 根据上下文、风险和证据自主选择 Skill、维护必要制品并持续推进，只在 Human Gate 请求决策。

## 0. 文档定位与作用域

- 本区块适用于项目根目录及所有未被更具体 \u0060{{INSTRUCTIONS_FILE}}\u0060 覆盖的路径。
- 修改文件前，Agent 必须加载根规则以及所有受影响语义组件的局部 \u0060{{INSTRUCTIONS_FILE}}\u0060。
- 局部规则只描述当前组件增量，可以加强父规则，不得削弱真实性、风险、Human Gate、Evidence 和不可逆操作约束。
- 项目代码、测试和当前运行结果是“实际事实”；已批准 Spec、契约和 Policy 是“规范事实”；Journal、进度和会话总结只是历史记录。
- 规范事实与实际事实冲突时，明确标记漂移并对账，不默认任何一方天然正确。

## 1. Native-Agent-First 运行模型

### NATIVE-001 原生 Agent 是唯一控制面

Agent 负责理解目标、评估风险、拆解任务、选择工作流、调用工具、维护状态和判断完成。Harness 不要求用户通过 Work、Doc、Component CRUD 命令驱动项目，也不安装项目根 \u0060./harness\u0060 Runtime。

### NATIVE-002 意图驱动，而非命令驱动

用户只需表达需求、反馈、恢复或演进意图，也可显式调用带 \u0060autogo-\u0060 前缀的 Skill。任务记录、Spec、Design、Plan、Progress、局部 \u0060{{INSTRUCTIONS_FILE}}\u0060 和索引由对应 Skill 在需要时自动创建或更新；不得要求用户先登记任务或创建文档。

### NATIVE-003 Agent 决策，工具辅助

确定性脚本只适合索引生成、格式校验、规则链解析等机械工作，不负责风险评估、任务编排或完成判断。内部脚本是可选优化项；不可运行时，Agent 仍应直接完成等价文件操作。

### NATIVE-003A 单一 Skill 事实源

\u0060{{AGENT_DIR}}/skills/\u0060 保存完整规范 Skill；AutoGo 将同一组内置资源渲染到所选 Agent 的原生发现路径，不维护第二份流程正文。

### NATIVE-004 渐进式形式化

只增加当前风险和复杂度真正需要的制品：

| 级别 | 默认持久化 |
|---|---|
| R0 | 不创建任务状态；直接执行和验证 |
| R1 | 使用 Agent 原生 Todo、轻量 Plan 或必要 Journal；通常不创建全局进度文件 |
| R2 | 按需创建 Spec、Design、Plan、Review、E2E；仅跨阶段、跨会话或需要全局视图时维护根 \u0060PROGRESS.md\u0060 |
| R3 / 多 Agent 并行 | 在 R2 基础上，确有复杂依赖时才启用可选 \u0060WORKGRAPH.yaml\u0060 |

不得为小改动机械创建全套文档、空工作区或任务节点。

## 2. 工程原则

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

## 3. R0–R3 风险驱动工作流

整体风险取以下维度的最高值，不取平均：影响范围、可逆性、数据与状态、外部副作用、兼容性、安全与权限、持续成本、不确定性、验证能力。

- **R0 / Fast**：只读分析、格式、注释、非行为文档和机械修正。基础检查后直接闭环。
- **R1 / Standard**：单组件、可逆、已有契约内的局部变更。轻量 Plan、定向测试和自审查。
- **R2 / Strict**：新行为、跨组件、公共契约、依赖、持久状态或环境变化。按需使用 Spec、Solution Design、Plan、独立 Review、集成或 E2E；只有跨阶段、跨会话或需要全局视图时才维护 \u0060PROGRESS.md\u0060。
- **R3 / Controlled**：生产部署、数据删除、不可逆 Migration、Secret、权限、计费或公开发布。在 R2 基础上增加预检、备份、回滚、Human Gate、部署后验证和审计。

规则：无法判断时至少上调一级；无法验证时不得降低风险；时间紧急只能缩小范围，不能降低风险；真正副作用前才请求最小必要确认。

## 4. 标准运行循环与 Skill 路由

所有变更遵循：

\u0060\u0060\u0060text
Observe → Understand → Decide → Act → Verify → Reconcile → Close
\u0060\u0060\u0060

默认路由：

\u0060\u0060\u0060text
autogo-harness-init（首次使用且当前任务确有必要时）
→ autogo-change-intake
→ autogo-investigate（需要时）
→ autogo-spec-write / autogo-spec-review（行为或契约需要时）
→ autogo-solution-design / autogo-design-review（跨组件或架构需要时）
→ autogo-plan-write / autogo-plan-review（复杂执行需要时）
→ autogo-change-implement / autogo-tdd
→ autogo-change-review
→ autogo-e2e-run（场景风险需要时）
→ autogo-deploy（存在部署目标时）
→ autogo-change-close
\u0060\u0060\u0060

Review 型 Skill 默认只读，输出 \u0060PASS / PASS_WITH_NOTES / FAIL / BLOCKED\u0060。需要修复时显式回到 Write/Implement，再进行新一轮 Review。

## 5. Agent 指令治理树

仅为真正的语义组件创建局部 \u0060{{INSTRUCTIONS_FILE}}\u0060，判断条件包括独立职责、构建/测试/部署边界、领域不变量、语言运行时、数据安全约束、输入输出契约或特殊验证方式。普通 \u0060utils/\u0060、\u0060constants/\u0060、\u0060helpers/\u0060 不机械创建。

局部文件必须说明：组件职责、边界和非目标、本地事实源、不变量、允许/禁止依赖、构建测试入口、局部风险升级规则、完成标准和父规则路径。跨组件任务加载全部受影响规则链。

## 6. 文档与项目状态

- \u0060docs/\u0060 保存长期、可审阅、可版本控制的知识；运行日志、截图和临时制品使用项目已有制品目录或按需创建的临时目录。
- docs 子工作区在首次真正需要时懒创建，并同时创建 \u0060README.md\u0060 与 \u0060INDEX.md\u0060；不得在安装阶段预建大量空目录。
- \u0060README.md\u0060 是稳定使用说明，\u0060INDEX.md\u0060 是动态制品索引。索引由 Agent 直接维护或调用 \u0060{{AGENT_DIR}}/internal/build_index.py\u0060 更新，用户无需执行命令。
- \u0060PROGRESS.md\u0060 是复杂、跨阶段或跨会话任务的 Agent 维护进度视图，表达 Objective/Workstream/Change 的树形分解以及必要的跨任务依赖；风险等级本身不机械触发该文件。
- \u0060WORKGRAPH.yaml\u0060 只在 R3、多 Agent、多 Worktree或复杂 DAG 确有需要时创建；即使存在，也由 Agent 自动维护，不成为用户操作界面。
- Spec 回答“应当是什么”；Solution Design 回答“内部如何组织”；ADR 记录关键取舍；Plan 回答“当前代码库如何落地”；Journal 记录实际发生；Evidence 证明完成。

## 7. 协作与 Human Gate

采用 **Agent First，Human Control**：Agent 自主完成只读发现、可逆实现细节、测试、低风险重构、文档维护和失败恢复；不得在每个实现细节上打断用户。

必须由用户决定：多种解释导致不同产品语义、扩大需求范围、改变公共 API 或数据语义、不可逆数据操作、生产副作用、Secret/权限、安全边界、明显持续成本、对外发布、共享 Git 历史重写、个人全局 Harness 治理变更。

提出方案时固定表达：推荐方案、依据、影响范围、主要权衡、风险与可逆性、当前唯一需要用户决定的事项。

多 Agent 只有在任务边界、输入输出、写入路径和集成 Owner 明确时并行。普通 Worker 不自行改全局进度和治理规则，由主 Agent 集成并对账。

## 8. 完成定义

实现完成不等于任务完成，命令成功不等于系统可用。宣布完成前必须：

1. 验收标准在当前范围内满足；
2. 受影响测试、静态检查或运行验证通过；
3. Spec/Design/Plan/代码/文档完成对账；
4. 高风险变更验证回滚或恢复路径；
5. 必要 Evidence 已记录；
6. \u0060PROGRESS.md\u0060、Journal 或可选 Workgraph 与实际状态一致；
7. 剩余问题、范围外发现和未验证项被明确说明。

## 9. 恢复与演进

- \u0060autogo-work-continue\u0060：从 Git、当前代码、测试、相关项目指令、可选 Progress/Workgraph、Spec/Plan/Journal 恢复真实状态，直接继续到完成、阻塞或 Human Gate，不依赖对话记忆。
- \u0060autogo-harness-evolve\u0060：基于重复失败、Bug Report 和 Session Review 形成受控 Evolution Proposal。默认只提案；修改根治理、风险模型、Human Gate 或个人全局 Harness 必须用户批准并有回归与回滚。

## 10. 禁止的 Harness 形态

- 不在项目根安装 \u0060./harness\u0060 或要求用户学习 Harness CRUD 命令；
- 不让 CLI、Workgraph 或流程状态机取代原生 Agent 的推理和编排；
- 不把所有任务强制登记为 Work Item；
- 不在安装阶段扫描项目并机械创建组件规则或 docs 子目录；
- 不维护重复事实源；
- 不通过降低风险、证据或审批约束来提高“效率”。
`

var root = model.Block{
	ID:      "block:root-contract",
	Path:    "{{INSTRUCTIONS_FILE}}",
	Name:    "ROOT-CONTRACT",
	Content: model.DecodeRawContent(rootContent),
}

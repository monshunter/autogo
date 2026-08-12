# Spec 与 Design 生命周期 workflow

Boundary ID：`spec-design-lifecycle`

Owner boundary：Standard 变更中 Spec/Design 长期身份、四态决策、渐进迁移和关闭校验

Status：active

Created by Plan：[PLAN-008：定义 Spec 与 Design 生命周期 workflow](../docs/plans/PLAN-008.md)

## 1. 目标

在每个 Standard 项目变更中，先识别长期行为与架构事实的唯一 owner，再分别决定 Spec 和 Design 应当创建、更新、只引用或不需要，避免把新边界错误写进旧文档，也避免为同一边界重复创建文档。

本 workflow 是 Spec/Design 身份、影响决策、渐进迁移和关闭校验的行为规格源。`workflows/project-change-delivery.md` 只负责在 Standard 主循环中路由本 workflow；Harness Skills、Review 与 validator 的后续实现必须服从本文，不得维护另一套判断。

## 2. 范围与非目标

本 workflow 覆盖：

- Standard Intake 对现有 Spec、Design、ADR、代码和测试事实的候选发现；
- Plan Review 对每个受影响边界的决策和目标锁定；
- Spec/Design 的创建、更新、引用、替代与渐进迁移；
- Change Review 的语义对账和 strict close 的机械校验；
- 执行中影响范围变化后的重新判断。

本 workflow 不规定 Spec 或 Design 的具体正文模板，不替代 Spec Review、Design Review、Change Review，不建立新的项目状态机，也不批量重写历史文档。Fast 不创建决策矩阵；若 Fast 中发现需要 `CREATE` 或 `UPDATE` Spec/Design，必须升级 Standard。

## 3. Trigger 与循环边界

以下事件触发一次决策循环：

- Standard Intake 新建或实质调整正式 Plan；
- 执行中发现新的外部行为、长期架构或 owner 影响；
- Spec Review、Design Review 或 Change Review 发现决策与实际 Diff 不一致；
- 旧 Spec/Design 首次被当前 Plan 使用且尚无稳定身份字段。

循环从候选发现开始，以 Plan Review 锁定决策；创建或更新经过对应 Review，Change Review 对账实际 Diff，strict close 机械校验。发现不一致时 Reconcile 到候选发现、Plan Review 或对应制品 owner，不以补写理由掩盖错误选择。

## 4. 长期身份与 owner

每份 active Spec/Design 必须声明：

```text
Boundary ID：<stable-kebab-case-id>
Owner boundary：<稳定的产品能力、用户行为或系统职责>
Status：active | superseded
```

- `Boundary ID` 表示长期语义边界，不随 Objective、Plan、文件编号、文件名或普通重构变化。
- 同一个 `Boundary ID` 最多有一份 active Spec 和一份 active Design；二者可以共享 ID，表示行为合同与技术方案属于同一边界。
- `Owner boundary` 用一句话说明该文档唯一拥有的长期事实范围，不描述本次 Plan。
- Plan 只拥有本次变更和决策，不拥有长期 Spec/Design。创建来源与修改历史由 Plan Review、Change Review、Journal 和 Git 保存。
- `superseded` 文档必须链接替代它的 active owner；被替代文档继续保存历史，不再接受新的行为或架构更新。
- 文件仍可使用 `SPEC-<编号>.md`、`DESIGN-<编号>.md` 或项目已有稳定领域文件名；文件名不参与 owner 身份判断。

## 5. 决策词汇

Spec 与 Design 正交判断，并对每个受影响的 `Boundary ID × artifact type` 分别记录四态决策：

| Decision | 语义 |
|---|---|
| `CREATE` | 建立新的长期边界和新文档 |
| `UPDATE` | 现有 owner 仍正确，本次必须修改其内容或完成旧文档身份收编 |
| `REFERENCE` | 现有 active owner 已完整覆盖，本次只依赖且不修改它 |
| `NOT_NEEDED` | 本次不需要该类型的长期制品 |

`REUSE` 不再使用，因为它混淆“修改现有 owner”和“只引用现有 owner”。整体替代不是第五种决策：矩阵对新边界记录 `CREATE`，对旧边界记录 `UPDATE`；执行时把旧 owner 改为 `superseded` 并写入新 Target 链接。

## 6. Spec 与 Design 的正交触发

### 6.1 Spec

外部可观察的用户结果、公共接口、数据语义、权限、兼容性、失败语义或长期质量约束发生变化时，需要 `CREATE` 或 `UPDATE` Spec。现有行为合同已经完整且无需改动时使用 `REFERENCE`；纯实现工作没有长期行为合同需要引用时使用 `NOT_NEEDED`。

### 6.2 Design

组件职责、依赖方向、状态模型、一致性、基础设施、部署拓扑、迁移、恢复或长期运维方案发生变化时，需要 `CREATE` 或 `UPDATE` Design。现有设计已完整支撑本次实现时使用 `REFERENCE`；局部实现不改变长期架构且无需设计输入时使用 `NOT_NEEDED`。

可能的组合包括：

- 行为变化但现有架构可直接承载：Spec `CREATE/UPDATE`，Design `REFERENCE/NOT_NEEDED`；
- 已批准行为内的架构重构：Spec `REFERENCE`，Design `CREATE/UPDATE`；
- 行为与架构同时变化：两类分别 `CREATE/UPDATE`；
- 纯局部实现：两类均 `NOT_NEEDED`。

## 7. 候选发现

Plan Review 前，Agent 必须按以下顺序检查候选 owner：

1. 精确匹配的 `Boundary ID`；
2. Specs/Architecture Index 与全部 active 文档的 `Owner boundary`；
3. 当前 Plan、上游 Spec、现有 Design/ADR 的链接关系；
4. 代码中的公共接口、领域模块、状态 owner 与测试契约；
5. `superseded` 文档及其替代指向；
6. 尚无 `Boundary ID`、但标题、范围或合同内容可能覆盖当前边界的旧文档。

结果处理：

- 只有一个明确候选：对它选择 `UPDATE` 或 `REFERENCE`；
- 没有候选：只有通过新边界举证后才能 `CREATE`；
- 多个候选：不得创建第三份，先 Investigation，确定唯一 active owner，并合并或 supersede 其余文档；
- 文件名、编号、篇幅、新 Objective 或新 Plan 不能单独证明 owner 身份。

## 8. 默认 UPDATE 与 CREATE 门槛

`UPDATE` 是默认选择。只有至少满足以下一项，且 Review 能指向当前事实时，才允许 `CREATE`：

- 新内容具有可独立验收和演进的用户结果或系统职责；
- 新旧内容具有不同的 owner、生命周期或明确替代关系；
- 放入现有文档会形成两个无关主题或两个事实源；
- 新制品需要在旧制品退役后继续独立有效，或旧制品需要独立于新制品继续有效。

新 Objective、新 Plan、改动规模、新增 AC、文档已经由其他 Plan 创建或希望缩短文件，都不能单独成为 `CREATE` 理由。事实不足时先 Investigation；只有 owner 边界存在多种合理解释且选择会改变产品或架构语义时才进入 Human Gate。

## 9. 多目标决策矩阵与 Plan 粒度

Plan Review 使用一张决策矩阵，每行绑定一个 `artifact type × Boundary ID`：

| Type | Boundary ID | Decision | Target | Reason |
|---|---|---|---|---|
| Spec | account-preferences | UPDATE | `docs/specs/SPEC-014.md` | 同一账户偏好行为边界 |
| Spec | audit-events | REFERENCE | `docs/specs/SPEC-006.md` | 现有事件合同已完整覆盖 |
| Design | account-preferences | UPDATE | `docs/architecture/DESIGN-008.md` | 状态 owner 随行为调整 |

- 每个受影响边界和制品类型只能有一行。
- 某类完全不需要长期制品时，记录一行类型级 `NOT_NEEDED`，`Boundary ID` 和 `Target` 使用 `—`。
- 多个边界服务于一个不可拆分的用户结果时可以留在同一 Plan。
- 各边界能够独立验证、提交或延期时必须拆成多个 Plan，不能用矩阵掩盖过大的交付单元。

## 10. 执行顺序与 owner

### 10.1 Intake

Intake 读取当前事实并完成候选清单，但不创建或修改 Spec/Design。候选清单是 Plan Review 的输入，不建立新的持久状态台账。

### 10.2 Plan Review

Plan Review 是决策矩阵的唯一 owner，必须在第一条执行 Item 前记录：

- Type、`Boundary ID`、Decision 和精确 Target；
- `CREATE` 的边界分离证据；
- `UPDATE/REFERENCE` 与现有 owner 的匹配依据；
- `NOT_NEEDED` 的具体理由。

事实不足时返回 Investigation；不得先创建文档再反向补理由。目标、边界、矩阵行、Decision 或 Target 实质变化时，必须更新 Plan 并重新 Plan Review。

### 10.3 Spec/Design 执行

- `CREATE`：创建目标文档，写入新的稳定身份；对应 Spec/Design Review 通过后才能成为 active owner。
- `UPDATE`：修改既有 active owner；旧文档身份收编也使用 `UPDATE`，即使行为或架构正文无需变化。
- `REFERENCE`：只建立 Plan/Review 引用，不修改目标文件。
- `NOT_NEEDED`：不创建、不修改也不引用该类型的正式制品。

同时影响行为与架构时，先使 Spec 稳定并通过 Spec Review，再更新或创建 Design；Design 必须满足已批准 Spec。执行中发现新的边界影响时停止当前动作，保留 Evidence，重新候选发现和 Plan Review。

### 10.4 Change Review

Change Review 负责语义判断：边界是否真的独立、目标是否为正确 owner、是否存在重复 active owner、决策与实际 Diff 是否一致，以及 Spec/Design 是否错误承载对方职责。语义不成立时 `FAIL` 并 Reconcile，不允许只改决策标签绕过。

### 10.5 Strict close

Strict close 在 Commit 前机械检查决策矩阵、目标链接、身份字段、文件新旧状态、当前 Diff、active 唯一性和 superseded 替代关系。机械 PASS 不替代 Change Review 的语义结论。

## 11. 决策与 Diff 的机械合同

| Decision | Strict 条件 |
|---|---|
| `CREATE` | Target 是相对当前 Git 基线的新增文件；身份字段完整；同类型不存在相同 `Boundary ID` 的其他 active owner |
| `UPDATE` | Target 在基线中已存在，并出现在当前 staged、unstaged 或本 Plan 可复核的等价 Diff 中 |
| `REFERENCE` | Target 存在、为 active owner，且本次 Diff 没有修改它 |
| `NOT_NEEDED` | 本次 Diff 没有新增或修改该类型的正式制品 |

此外：

- Spec 与 Design 共享 `Boundary ID` 不构成冲突；同类型重复 active 才失败。
- 新 owner 替代旧 owner 时，旧文档必须在同一可复核 Diff 中变为 `superseded` 并链接新 Target。
- 当前 Plan 缺少决策、Target、理由、身份字段或可验证 Git 基线时 fail closed，返回相应 owner Reconcile。
- Git 不可用或 unborn 时，Agent 可以执行等价的只读基线清单和 Diff 检查；无法证明时不得报告 PASS。
- 新活动 Plan 使用 strict error；历史已完成 Plan 仅 audit warning，不回填或伪造历史制品。

## 12. 旧文档的触碰即迁移

不执行批量迁移，也不由 AutoGo 安装或重装改写用户项目文档。

- 候选发现必须包含没有 `Boundary ID` 的旧文档。
- 旧文档首次被当前 Plan 使用时，必须用 `UPDATE` 补充 `Boundary ID`、`Owner boundary` 和 `Status`；完成身份收编前不得使用 `REFERENCE`。
- 原“父 Plan”只能改为创建来源，例如 `Created by Plan`，不再表达长期所有权或阻止后续 Plan 更新。
- 迁移时发现多个旧文档覆盖同一边界，先 Investigation，选择唯一 active owner；其他文档合并、supersede 或保留为历史引用。
- 未被触碰的历史文档保持原状；strict 只检查当前 Plan 目标，历史 audit 不要求回填。

## 13. Human Gate

本 workflow 默认由 Agent 自主执行，不为普通四态判断询问用户。多个候选都合理且选择会改变产品或架构语义时，Agent 必须先完成候选搜索、边界对比、引用关系和代码事实，再 push right 提交一次 decision-ready brief：

- 候选 owner 及边界差异；
- 推荐保留、更新、合并或 supersede 的对象；
- 对 Plan、实现和历史链接的影响；
- 待用户决定的唯一问题。

缺少事实但可以继续只读调查时不得提前设置 Gate。

## 14. 失败、Reconcile 与恢复

- Plan Review 决策失败：返回候选发现、Investigation 或 Plan 修订后重新 Review。
- Spec/Design Review 失败：修改对应长期 owner，不创建平行文档规避发现。
- Change Review 发现错误 Target 或重复边界：回到决策矩阵，修订真实 owner 并重审。
- Strict close 失败：修复矩阵字段、链接、身份、Diff 或替代关系；不得降低为 note 后继续 Commit。
- 恢复时先读取当前 Plan Review、目标文档、Git 和 Index，避免重复创建 Boundary 或重复迁移。

## 15. 完成条件与实施验收

一次决策循环完成必须同时满足：

- 每个受影响的 Spec/Design 边界都有唯一决策行；
- `CREATE` 有独立边界 Evidence，`UPDATE/REFERENCE` 指向正确 active owner；
- 对应 Spec/Design Review 和 Change Review 已通过；
- 当前 Diff 与四态机械合同一致；
- 没有同类型重复 active `Boundary ID`；
- strict close 对当前 Plan 返回零错误。

后续 Harness 实施至少必须证明：

1. Plan Review、Spec Write、Solution Design、Spec/Design Review、Change Review 和 Change Close 使用同一四态与 owner 语义。
2. 参考 Spec/Design、workspace 规则和产品文档声明稳定身份与渐进迁移边界。
3. validator 对四态正反例、多目标矩阵、重复 active owner、旧文档收编和 superseded 关系有机械测试。
4. Codex 与 Claude Code 隔离安装投影一致，且没有把 Plan 恢复为长期 Spec/Design owner。
5. 历史 audit 只报告 warning，安装更新不改写用户已有文档。

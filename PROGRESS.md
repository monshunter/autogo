# Project Progress

> 项目根目录全局唯一的上层进度视图。由主 Agent 维护，AutoGo 重装不得覆盖。

## 使用规则

- 每个 Objective 使用一个由 `---` 分隔的区块，包含 `ID`、`Objective`、`Status` 和内嵌的 `Plans` Checklist。
- Objective 状态只允许使用：`还没开始`、`正在处理`、`已完成`。
- 每个 Plan 包含名称和路径；`[ ]` 表示未完成，`[x]` 表示已完成。
- Plan 达到自身完成条件并通过当前验证后，才勾选为 `[x]`。
- Plans 全部未开始时，Objective 使用 `还没开始`；开始处理后且仍有未勾选 Plan 时，使用 `正在处理`；全部 Plans 勾选后，使用 `已完成`。
- 本文件不记录 Evidence、Blocker、Human Gate 或 Plan 内部执行内容。

## 格式样例

> 以下内容只演示格式，不表示项目真实进度。

---
ID: OBJ-001
Objective: 完成示例功能
Status: 正在处理
Plans:
- [x] [PLAN-001：完成基础实现](docs/plans/PLAN-001.md)
- [ ] [PLAN-002：完成验证与收口](docs/plans/PLAN-002.md)
---

## Objectives

---
ID: OBJ-001
Objective: 根据 project-change-delivery workflow 与 NOTES 更新 AutoGo 的共同规范、Agent 投影、Skills、校验器和测试
Status: 已完成
Plans:
- [x] [PLAN-001：统一项目变更交付合同](docs/plans/PLAN-001.md)
---

---
ID: OBJ-002
Objective: 使 AutoGo Skills 的使用条件在加载前可发现，并清理正文中的无效触发条件章节
Status: 已完成
Plans:
- [x] [PLAN-002：收敛 Skill 发现与正文职责](docs/plans/PLAN-002.md)
---

---
ID: OBJ-003
Objective: 为 AutoGo 根运行合同补充符合当前 Fast / Standard 语义的精简 Skill graph
Status: 已完成
Plans:
- [x] [PLAN-003：补充 Standard 主循环与 Skill 路由图](docs/plans/PLAN-003.md)
---

---
ID: OBJ-004
Objective: 移除 make verify 聚合入口与 Harness 资源内容 checksum 合同
Status: 已完成
Plans:
- [x] [PLAN-004：移除无效资源 checksum 与综合校验入口](docs/plans/PLAN-004.md)
---

---
ID: OBJ-005
Objective: 根据 Askme 真实交付复盘修订 AutoGo Harness 的渐进式契约与交付闭环
Status: 已完成
Plans:
- [x] [PLAN-005：建立可验证的 Standard 交付闭环](docs/plans/PLAN-005.md)
---

---
ID: OBJ-006
Objective: 修正 Journal 为 Fast 与 Standard 共用的交付摘要能力，并保持两种路由的制品边界
Status: 已完成
Plans:
- [x] [PLAN-006：统一 Fast 与 Standard 的 Journal 合同](docs/plans/PLAN-006.md)
---

---
ID: OBJ-007
Objective: 让 Harness 在前端验收时自主识别真实 UI E2E 需求并按场景选择浏览器或桌面交互能力完成闭环
Status: 已完成
Plans:
- [x] [PLAN-007：建立真实 UI E2E 能力路由与验收闭环](docs/plans/PLAN-007.md)
---

---
ID: OBJ-008
Objective: 规格化 Spec 与 Design 长期 owner 的创建、更新、引用、迁移和关闭决策循环
Status: 已完成
Plans:
- [x] [PLAN-008：定义 Spec 与 Design 生命周期 workflow](docs/plans/PLAN-008.md)
---

---
ID: OBJ-009
Objective: 将 Spec 与 Design 长期 owner 生命周期落实到发行 Harness、关闭校验和双 Agent 安装验收
Status: 已完成
Plans:
- [x] [PLAN-009：实现 Spec 与 Design 生命周期 Harness](docs/plans/PLAN-009.md)
---

---
ID: OBJ-010
Objective: 让不改变产品行为且风险受控的部署按 Fast 执行，并保持独立高风险边界不变
Status: 已完成
Plans:
- [x] [PLAN-010：修正行为不变部署的 Fast 路由](docs/plans/PLAN-010.md)
---

---
ID: OBJ-011
Objective: 让 autogo -i 独立保证覆盖安装正确性，并移除 Skills 对 Harness 自身和固定交付流程的检测
Status: 已完成
Plans:
- [x] [PLAN-011：简化 Harness 安装与任务能力边界](docs/plans/PLAN-011.md)
---

---
ID: OBJ-012
Objective: 使 autogo -i 将所选 Agent 的根治理文件作为 AutoGo 管理的完整文件直接替换
Status: 已完成
Plans:
- [x] [PLAN-012：修正根治理文件覆盖安装语义](docs/plans/PLAN-012.md)
---

---
ID: OBJ-013
Objective: 参考 harness/locales/zh-CN 添加对等的 en-US locale，达到 AutoGo 中英双语 Harness 支持
Status: 已完成
Plans:
- [x] [PLAN-013：发行英文 Harness locale](docs/plans/PLAN-013.md)
---

---
ID: OBJ-014
Objective: 让裸 autogo 默认安装并保留 -i 兼容别名，降低用户心智负担
Status: 已完成
Plans:
- [x] [PLAN-014：让裸 autogo 默认安装并保留 -i 兼容别名](docs/plans/PLAN-014.md)
---

---
ID: OBJ-015
Objective: 彻底移除 -i/--install 旗标，裸 autogo 为唯一命令形式
Status: 已完成
Plans:
- [x] [PLAN-015：彻底移除 -i/--install 旗标](docs/plans/PLAN-015.md)
---

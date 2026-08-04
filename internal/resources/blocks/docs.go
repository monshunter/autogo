package blocks

import "autogo/internal/resources/model"

var docsContent = `# docs 作用域 Agent 契约

本目录保存持久、可审阅、可版本控制的项目知识。Agent 应按实际需要创建工作区，不在安装阶段预建空目录。

## 规则

1. 每个首次启用的 docs 子工作区必须同时创建 \u0060README.md\u0060 和 \u0060INDEX.md\u0060；可从 \u0060{{AGENT_DIR}}/templates/workspace/\u0060 复制并按领域改写。
2. \u0060README.md\u0060 说明目的、允许制品、命名、生命周期、负责 Skill 和归档规则；\u0060INDEX.md\u0060 只做动态索引，不重复正文。
3. 文档应使用稳定 ID 和最小 Front Matter；未启用正式 ID 体系的小项目可采用清晰文件名，不为形式化而形式化。
4. Spec、Design、ADR、Plan、Review、Bug、Scenario、Operation、Journal、Evolution 各自保持职责边界。
5. Review 文档默认只记录发现和结论，不在审查过程中隐式修改被审对象。
6. 过期文档优先标记 \u0060superseded\u0060 或移入 \u0060archive/\u0060，不无痕删除历史决策。
7. 索引由 Agent 自动更新；可以直接编辑，也可调用 \u0060{{AGENT_DIR}}/internal/build_index.py\u0060。不得要求用户手工维护。
8. 大体积日志、截图、录像和二进制制品不直接放入 docs；文档只保存引用和摘要。
9. 文档结论必须区分事实、假设、建议和 Evidence。
10. 当前组件存在更具体 \u0060{{INSTRUCTIONS_FILE}}\u0060 时，相关文档同时遵守其领域规则。
11. Plan 是父工作单元：Plan Front Matter 使用 \u0060managed_specs\u0060，子 Spec 使用 \u0060parent_plan\u0060；两者必须与根 \u0060PROGRESS.md\u0060 的 Objective → Plan → Spec 关系一致。
12. Spec 验收项使用稳定 AC ID，Plan Checklist 项引用 Child Spec / Acceptance ID；只有当前 Evidence 成立时才可打勾。
13. Review 必须绑定被审制品 ID 和 revision；Review PASS 只表示制品可进入下一阶段，不替代交付验收或 Progress 的 verified/closed。
`

var docs = model.Block{
	ID:      "block:docs-contract",
	Path:    "docs/{{INSTRUCTIONS_FILE}}",
	Name:    "DOCS-CONTRACT",
	Content: model.DecodeRawContent(docsContent),
}

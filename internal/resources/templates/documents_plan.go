package templates

import "autogo/internal/resources/model"

var documentsPlanContent = `---
id: PLAN-{{ID}}
kind: plan
title: "{{TITLE}}"
status: draft
objective: OBJ-{{OBJECTIVE_ID}}
managed_specs:
  - SPEC-{{SPEC_ID}}
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## 目标与范围

## 子 Spec 与依赖

| Spec | 目标 | Delivery Status | Depends On |
|---|---|---|---|
| SPEC-{{SPEC_ID}} | ... | queued | - |

## 前置条件

## 受影响组件与文件

## 执行步骤

| Item | Child Spec / Acceptance | 修改范围 | 预期结果 | 验证 | 失败处理 / 回滚 |
|---|---|---|---|---|---|

## 验证

## 风险、Human Gate 与回滚

## Checklist

- [ ] PLAN-ITEM-001 / SPEC-{{SPEC_ID}} / AC-001 ...

## 完成汇总

- [ ] 所有子 Spec 已逐项满足验收标准并具有当前 Evidence
- [ ] 所有 Plan Checklist 已完成，或取消项已有明确理由
- [ ] Plan、Spec、实现、测试、文档和运行状态已完成对账
`

var documentsPlan = model.Asset{
	ID:      "templates/documents/plan.md.tmpl",
	Path:    "templates/documents/plan.md.tmpl",
	Content: model.DecodeRawContent(documentsPlanContent),
	Mode:    model.ModeFile,
}

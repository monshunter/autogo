package templates

import "autogo/internal/resources/model"

var documentsDesignContent = `---
id: DESIGN-{{ID}}
kind: design
title: "{{TITLE}}"
status: draft
related_work: null
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## 上下文与目标

## 已知事实与假设

## 方案与权衡

## 组件和职责

## 契约、数据与状态

## 失败与恢复

## 安全、观测与成本

## 迁移、部署与回滚

## 验证计划
`

var documentsDesign = model.Asset{
	ID:      "templates/documents/design.md.tmpl",
	Path:    "templates/documents/design.md.tmpl",
	Content: model.DecodeRawContent(documentsDesignContent),
	Mode:    model.ModeFile,
}

package templates

import "autogo/internal/resources/model"

var projectInstructionsContextContent = `## 项目上下文（由 autogo-harness-init 基于真实项目填写）

> 本节属于项目，而不是发行安装器。只记录稳定、影响 Agent 决策且可从项目事实验证的信息；不要复制 Harness 通用原则。

### 1. 项目使命与当前阶段

- 项目使命：
- 当前阶段：
- 当前最高优先级：

### 2. 核心用户、场景与非目标

- 核心用户：
- 核心场景：
- 当前非目标：

### 3. 目录与语义组件地图

| 路径 | 组件职责 | 本地事实源 | 构建/测试入口 | 局部项目指令 |
|---|---|---|---|---|

### 4. 构建、测试、运行与部署入口

- 安装依赖：
- 本地运行：
- 单元测试：
- 集成/E2E：
- 部署入口：

### 5. 不得破坏的项目不变量

### 6. 外部依赖、环境与敏感边界

### 7. 项目特有完成标准
`

var projectInstructionsContext = model.Asset{
	ID:      "templates/project/{{INSTRUCTIONS_FILE}}.project-context.md.tmpl",
	Path:    "templates/project/{{INSTRUCTIONS_FILE}}.project-context.md.tmpl",
	Content: model.DecodeRawContent(projectInstructionsContextContent),
	Mode:    model.ModeFile,
}

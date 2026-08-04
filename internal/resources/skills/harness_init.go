package skills

import "autogo/internal/resources/model"

var harnessInitContent = `---
name: autogo-harness-init
description: "理解已安装 Harness 的真实项目并按需创建组件规则和 docs 工作区；在项目首次使用或结构变化时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "bootstrap"
  risk-ceiling: "R2"
  group: "harness"
  native-agent-first: "true"
---
# autogo-harness-init
## 目标
在外部安装器已放入最小 Harness 后，由原生 Agent理解真实项目并按需初始化项目特有事实入口、语义组件规则和 docs 工作区。
## 触发条件
- 首次在项目中使用已安装 Harness
- 项目结构、组件或工作方式发生重大变化
- 缺少完成当前任务所必需的局部规则/模板

## 输入与发现
- 项目 README、目录、构建文件、测试、部署和当前用户目标
- 已安装根项目指令、Skills 和模板
- 已有项目文档与本地约束

## 输出与持久制品
- 按需更新根 \u0060{{INSTRUCTIONS_FILE}}\u0060 中项目自有的事实上下文（可参考 \u0060{{AGENT_DIR}}/templates/project/{{INSTRUCTIONS_FILE}}.project-context.md.tmpl\u0060）
- 项目事实地图和实际命令入口
- 仅必要的组件 \u0060{{INSTRUCTIONS_FILE}}\u0060
- 当前阶段真正需要的 docs 工作区 README/INDEX
- 可选初始 PROGRESS（仅当前工作跨阶段、跨会话或需要全局视图时）

## 副作用与 Human Gate
可创建项目治理和 docs 文件；不得改业务代码、部署或数据。

## 执行步骤
1. 先读项目事实，不扫描后机械生成文件
2. 从模板提取必要结构，更新根项目指令的项目自有上下文；不要改写安装器托管治理区块
3. 识别独立语义组件及其特殊约束
4. 只有存在真实增量规则时才创建局部项目指令
5. 只有当前任务需要时才创建 docs 工作区
6. 不创建根 ./harness、Runtime、Work CRUD 或强制 Workgraph
7. 运行可选 \u0060{{AGENT_DIR}}/internal/validate_harness.py\u0060 检查结构
8. 记录初始化假设和仍需用户确认的项目语义

## 验证与完成
- 重复执行幂等且不复制父规则
- 没有大量空目录和占位任务
- 新建组件规则与真实边界对应
- 用户无需学习任何 Harness 命令

## 失败、重试与幂等
无法确定组件边界时保持继承根规则，不臆造局部约束。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var harnessInit = model.Asset{
	ID:      "skills/autogo-harness-init/SKILL.md",
	Path:    "skills/autogo-harness-init/SKILL.md",
	Content: model.DecodeRawContent(harnessInitContent),
	Mode:    model.ModeFile,
}

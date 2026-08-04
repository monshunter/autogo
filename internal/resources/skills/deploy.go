package skills

import "autogo/internal/resources/model"

var deployContent = `---
name: autogo-deploy
description: "按预检、Human Gate、健康验证和回滚流程部署组件；在发布到测试、预发或生产环境时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "executor"
  risk-ceiling: "R3"
  group: "operations"
  native-agent-first: "true"
---
# autogo-deploy
## 目标
在明确目标、审批、验证和回滚的前提下部署组件，并以服务健康和场景验证而非命令退出码判断成功。
## 触发条件
- 变更需要发布到测试、预发或生产
- 部署失败后的恢复或重部署

## 输入与发现
- 批准的版本/Diff、目标环境、部署入口
- 预检、备份、回滚、健康检查和 Smoke/E2E 方案

## 输出与持久制品
- 部署记录、版本和环境
- 健康检查、Smoke/E2E 与观察 Evidence
- 失败回滚结果和剩余风险

## 副作用与 Human Gate
部署和外部副作用；生产、数据、权限、Secret 和公开发布必须 Human Gate。

## 执行步骤
1. 确认目标环境、版本、配置和变更范围
2. 执行预检、Diff/Dry-run、容量和依赖检查
3. 为不可逆部分建立备份和回滚点
4. 在 Human Gate 之前完成所有可安全准备
5. 获得必要批准后执行部署
6. 验证健康、指标、日志和核心场景
7. 失败立即停止扩散并回滚/调查
8. 记录 Evidence 和最终状态

## 验证与完成
- 实际运行版本与目标一致
- 健康检查和核心场景通过
- 无新增严重告警或数据异常
- 回滚路径可用且审计完整

## 失败、重试与幂等
部署命令成功但健康失败仍视为失败；回滚失败时立即升级并保留现场。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var deploy = model.Asset{
	ID:      "skills/autogo-deploy/SKILL.md",
	Path:    "skills/autogo-deploy/SKILL.md",
	Content: model.DecodeRawContent(deployContent),
	Mode:    model.ModeFile,
}
